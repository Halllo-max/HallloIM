package test

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "HallloIM/pkg/proto/pb_user/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 连接到 gRPC 服务器
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := pb.NewUserClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	fmt.Println("=== 测试用户 RPC 服务 ===")

	// 1. 测试用户注册
	fmt.Println("\n1. 测试用户注册...")
	registerResp, err := client.Register(ctx, &pb.RegisterReq{
		Username: "testuser",
		Password: "123456",
		Email:    "test@example.com",
	})
	if err != nil {
		fmt.Printf("注册失败: %v\n", err)
	} else {
		fmt.Printf("注册成功: %+v\n", registerResp)
	}

	// 2. 测试用户登录
	fmt.Println("\n2. 测试用户登录...")
	loginResp, err := client.Login(ctx, &pb.LoginReq{
		Username: "testuser",
		Password: "123456",
	})
	if err != nil {
		fmt.Printf("登录失败: %v\n", err)
	} else {
		fmt.Printf("登录成功: %+v\n", loginResp)
	}

	// 3. 测试获取用户信息
	fmt.Println("\n3. 测试获取用户信息...")
	getUserResp, err := client.GetUser(ctx, &pb.GetUserReq{
		UserId: 1,
	})
	if err != nil {
		fmt.Printf("获取用户信息失败: %v\n", err)
	} else {
		fmt.Printf("用户信息: %+v\n", getUserResp)
	}

	fmt.Println("\n=== 测试完成 ===")
}