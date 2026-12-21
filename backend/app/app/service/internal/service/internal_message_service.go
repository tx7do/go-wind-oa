package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-transport/transport/sse"

	appV1 "go-wind-oa/api/gen/go/app/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
)

// InternalMessageService 是 app 边端的站内信只读转发层（移动端收件箱）。
// 收件人过滤由 core 侧按 viewer 上下文强制。
type InternalMessageService struct {
	appV1.InternalMessageServiceHTTPServer

	log *log.Helper

	internalMessageServiceClient internalMessageV1.InternalMessageServiceClient

	publisher InternalMessagePublisher
}

func NewInternalMessageService(
	ctx *bootstrap.Context,
	internalMessageServiceClient internalMessageV1.InternalMessageServiceClient,
) *InternalMessageService {
	l := log.NewHelper(log.With(ctx.GetLogger(), "module", "internal-message/service/app-service"))
	return &InternalMessageService{
		log:                          l,
		internalMessageServiceClient: internalMessageServiceClient,
	}
}

// InternalMessagePublisher 与 admin 边端同形的 SSE 推送接口（kratos sse server 实现）。
type InternalMessagePublisher interface {
	Publish(ctx context.Context, streamId sse.StreamID, event *sse.Event)
}

// RegisterInternalMessagePublisher 由 SSE server 装配时注入发布器。
func (s *InternalMessageService) RegisterInternalMessagePublisher(p InternalMessagePublisher) {
	s.publisher = p
}

// PublishSSE 向指定 SSE 流投递通知事件（notifybus 订阅者回调：core 落库后
// 经 Redis 总线广播，这里转发给在线 App 会话）。
func (s *InternalMessageService) PublishSSE(ctx context.Context, streamId string, data []byte) {
	if s.publisher == nil {
		return
	}
	s.publisher.Publish(ctx, sse.StreamID(streamId), &sse.Event{
		ID:    []byte(id.NewGUIDv7(false)),
		Data:  data,
		Event: []byte("notification"),
	})
}

func (s *InternalMessageService) ListMyMessages(ctx context.Context, req *internalMessageV1.ListMyMessagesRequest) (*internalMessageV1.ListInternalMessageResponse, error) {
	resp, err := s.internalMessageServiceClient.ListMyMessages(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
