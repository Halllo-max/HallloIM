package svc

import (
	"HallloIM/cmd/message/api/internal/config"
	"HallloIM/cmd/message/rpc/message_client"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config     config.Config
	MessageRpc message_client.Message
	UserRpc    zrpc.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		MessageRpc: message_client.NewMessage(zrpc.MustNewClient(c.MessageRpc)),
		UserRpc:    zrpc.MustNewClient(c.UserRpc),
	}
}
