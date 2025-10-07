package logic

import (
	"context"

	"HallloIM/cmd/message/rpc/internal/model"
	"HallloIM/cmd/message/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_message/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMessageHistoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMessageHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMessageHistoryLogic {
	return &GetMessageHistoryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取消息历史
func (l *GetMessageHistoryLogic) GetMessageHistory(in *message.GetMessageHistoryReq) (*message.GetMessageHistoryResp, error) {
	// 参数验证
	if in.UserId <= 0 || in.TargetId <= 0 {
		return &message.GetMessageHistoryResp{
			Code:    1001,
			Message: "用户ID或目标ID无效",
		}, nil
	}

	if in.ChatType != 1 && in.ChatType != 2 {
		return &message.GetMessageHistoryResp{
			Code:    1002,
			Message: "聊天类型无效",
		}, nil
	}

	if in.Limit <= 0 || in.Limit > 100 {
		in.Limit = 20 // 默认20条
	}

	// 构建查询条件
	query := l.svcCtx.DB.Model(&model.Message{}).Where("status = ?", 1) // 只查询正常消息

	if in.ChatType == 1 { // 私聊
		query = query.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
			in.UserId, in.TargetId, in.TargetId, in.UserId)
	} else { // 群聊
		query = query.Where("group_id = ?", in.TargetId)
	}

	// 分页查询
	if in.LastMessageId > 0 {
		query = query.Where("id < ?", in.LastMessageId)
	}

	var messages []model.Message
	err := query.Order("id DESC").Limit(int(in.Limit)).Find(&messages).Error
	if err != nil {
		l.Logger.Error("查询消息历史失败:", err)
		return &message.GetMessageHistoryResp{
			Code:    1003,
			Message: "获取消息历史失败",
		}, nil
	}

	// 检查是否还有更多消息
	var hasMore bool
	if len(messages) == int(in.Limit) {
		var count int64
		countQuery := l.svcCtx.DB.Model(&model.Message{}).Where("status = ?", 1)
		if in.ChatType == 1 {
			countQuery = countQuery.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
				in.UserId, in.TargetId, in.TargetId, in.UserId)
		} else {
			countQuery = countQuery.Where("group_id = ?", in.TargetId)
		}
		if in.LastMessageId > 0 {
			countQuery = countQuery.Where("id < ?", in.LastMessageId)
		}
		countQuery.Count(&count)
		hasMore = count > int64(len(messages))
	}

	// 转换消息格式
	var messageInfos []*message.MessageInfo
	for _, msg := range messages {
		messageInfos = append(messageInfos, &message.MessageInfo{
			Id:          msg.ID,
			SenderId:    msg.SenderID,
			ReceiverId:  msg.ReceiverID,
			GroupId:     msg.GroupID,
			MessageType: msg.MessageType,
			Content:     msg.Content,
			Extra:       msg.Extra,
			Status:      msg.Status,
			CreatedAt:   msg.CreatedAt.Unix(),
			UpdatedAt:   msg.UpdatedAt.Unix(),
		})
	}

	// 反转消息顺序（因为查询时是倒序的）
	for i, j := 0, len(messageInfos)-1; i < j; i, j = i+1, j-1 {
		messageInfos[i], messageInfos[j] = messageInfos[j], messageInfos[i]
	}

	return &message.GetMessageHistoryResp{
		Code:     0,
		Message:  "获取成功",
		Messages: messageInfos,
		HasMore:  hasMore,
	}, nil
}
