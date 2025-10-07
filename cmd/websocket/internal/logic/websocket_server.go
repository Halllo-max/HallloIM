package logic

import (
	"HallloIM/cmd/websocket/internal/svc"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/zeromicro/go-zero/core/logx"
)

type WebSocketServer struct {
	svcCtx     *svc.ServiceContext
	upgrader   websocket.Upgrader
	clients    map[int64]*Client // userID -> client
	clientsMux sync.RWMutex
	logx.Logger
}

type Client struct {
	UserID int64
	Conn   *websocket.Conn
	Send   chan []byte
}

func NewWebSocketServer(svcCtx *svc.ServiceContext) *WebSocketServer {
	return &WebSocketServer{
		svcCtx: svcCtx,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有origin，生产环境应该更严格
			},
		},
		clients: make(map[int64]*Client),
		Logger:  logx.WithContext(context.Background()),
	}
}

func (ws *WebSocketServer) Start() {
	r := gin.Default()

	// WebSocket连接路由
	r.GET("/ws", ws.handleWebSocket)

	// 启动Redis订阅协程
	go ws.subscribeRedis()

	log.Printf("WebSocket server starting on port %d", ws.svcCtx.Config.ListenOn)
	r.Run(":" + strconv.Itoa(ws.svcCtx.Config.ListenOn))
}

func (ws *WebSocketServer) handleWebSocket(c *gin.Context) {
	// 获取用户ID (从JWT token或参数中获取)
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := ws.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	// 创建客户端
	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	// 注册客户端
	ws.registerClient(client)

	// 启动读写协程
	go ws.readPump(client)
	go ws.writePump(client)

	log.Printf("User %d connected", userID)
}

func (ws *WebSocketServer) registerClient(client *Client) {
	ws.clientsMux.Lock()
	defer ws.clientsMux.Unlock()

	// 如果用户已经连接，先断开旧连接
	if oldClient, exists := ws.clients[client.UserID]; exists {
		close(oldClient.Send)
		oldClient.Conn.Close()
	}

	ws.clients[client.UserID] = client

	// 将用户上线状态存储到Redis
	ws.svcCtx.Redis.Set(ws.svcCtx.Redis.Context(), "user:online:"+strconv.FormatInt(client.UserID, 10), "1", 24*time.Hour)
}

func (ws *WebSocketServer) unregisterClient(userID int64) {
	ws.clientsMux.Lock()
	defer ws.clientsMux.Unlock()

	if client, exists := ws.clients[userID]; exists {
		close(client.Send)
		delete(ws.clients, userID)

		// 从Redis中移除用户上线状态
		ws.svcCtx.Redis.Del(ws.svcCtx.Redis.Context(), "user:online:"+strconv.FormatInt(userID, 10))
	}
}

func (ws *WebSocketServer) readPump(client *Client) {
	defer func() {
		ws.unregisterClient(client.UserID)
		client.Conn.Close()
	}()

	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		// 这里可以处理客户端发送的消息
	}
}

func (ws *WebSocketServer) writePump(client *Client) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Write message error: %v", err)
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// PushMessage 推送消息给指定用户
func (ws *WebSocketServer) PushMessage(userID int64, message interface{}) {
	ws.clientsMux.RLock()
	client, exists := ws.clients[userID]
	ws.clientsMux.RUnlock()

	if !exists {
		// 用户不在线，消息会通过其他方式处理（如离线消息）
		return
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	select {
	case client.Send <- messageBytes:
	default:
		// 发送通道已满，断开连接
		close(client.Send)
	}
}

// BroadcastMessage 广播消息给所有在线用户
func (ws *WebSocketServer) BroadcastMessage(message interface{}) {
	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal broadcast message: %v", err)
		return
	}

	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()

	for _, client := range ws.clients {
		select {
		case client.Send <- messageBytes:
		default:
			close(client.Send)
		}
	}
}

// subscribeRedis 订阅Redis消息
func (ws *WebSocketServer) subscribeRedis() {
	pubsub := ws.svcCtx.Redis.Subscribe(ws.svcCtx.Redis.Context(), "websocket:push")
	defer pubsub.Close()

	ch := pubsub.Channel()

	for msg := range ch {
		// 解析消息
		var pushMsg struct {
			UserID  int64       `json:"user_id"`
			Message interface{} `json:"message"`
		}

		if err := json.Unmarshal([]byte(msg.Payload), &pushMsg); err != nil {
			log.Printf("Failed to unmarshal push message: %v", err)
			continue
		}

		// 推送消息给指定用户
		ws.PushMessage(pushMsg.UserID, pushMsg.Message)
	}
}
