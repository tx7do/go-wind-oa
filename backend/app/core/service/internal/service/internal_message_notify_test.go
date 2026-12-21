package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/tx7do/go-utils/trans"
	"github.com/go-kratos/kratos/v2/log"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	"github.com/tx7do/go-utils/pubsub"
	"go-wind-oa/pkg/notifybus"
)

// fakeTokenLookup 固定映射的在线会话令牌查询（替代 data.Authenticator）。
type fakeTokenLookup struct {
	tokens map[authenticationV1.ClientType]map[int64][]string
}

func (f *fakeTokenLookup) GetAccessTokens(
	_ context.Context, clientType authenticationV1.ClientType, userId int64,
) []string {
	return f.tokens[clientType][userId]
}

// captureBus 订阅总线两个频道并按频道捕获事件。
type captureBus struct {
	admin []pubsub.Event
	app   []pubsub.Event
}

func newCaptureBus(t *testing.T) (*captureBus, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx := context.Background()
	bus := &captureBus{}
	stopAdmin := pubsub.Subscribe(ctx, rdb, notifybus.ChannelAdmin, func(ev *pubsub.Event) {
		bus.admin = append(bus.admin, *ev)
	})
	stopApp := pubsub.Subscribe(ctx, rdb, notifybus.ChannelApp, func(ev *pubsub.Event) {
		bus.app = append(bus.app, *ev)
	})
	t.Cleanup(func() { stopAdmin(); stopApp() })
	return bus, rdb
}

// waitUntil 轮询等待异步 Pub/Sub 送达（上限 2s）。
func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for bus events")
}

func testLogHelper() *log.Helper {
	return log.NewHelper(log.DefaultLogger)
}

func newNotifyTestService(lookup accessTokenLookup, rdb redis.UniversalClient) *InternalMessageService {
	return &InternalMessageService{
		log:           testLogHelper(),
		authenticator: lookup,
		notifyRdb:     rdb,
	}
}

func miniredisClient(t *testing.T) *redis.Client {
	mr := miniredis.RunT(t)
	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}

func TestPublishNotifyEventFansOutByClientType(t *testing.T) {
	bus, rdb := newCaptureBus(t)
	svc := newNotifyTestService(&fakeTokenLookup{tokens: map[authenticationV1.ClientType]map[int64][]string{
		authenticationV1.ClientType_admin: {42: {"admin-tok-1", "admin-tok-2"}},
		authenticationV1.ClientType_app:   {42: {"app-tok-1"}},
	}}, rdb)

	recipient := &internalMessageV1.InternalMessageRecipient{
		Id:              trans.Ptr(int64(9)),
		RecipientUserId: trans.Ptr(int64(42)),
		Title:           trans.Ptr("您有一条催办提醒"),
	}
	svc.publishNotifyEvent(context.Background(), 42, recipient)

	waitUntil(t, func() bool { return len(bus.admin) >= 2 && len(bus.app) >= 1 })

	// admin 会话：每个在线令牌一条，流名=令牌本体。
	adminStreams := map[string]bool{}
	for _, ev := range bus.admin {
		if ev.Type != "notification" {
			t.Fatalf("type = %s, want notification", ev.Type)
		}
		adminStreams[ev.Key] = true
		var payload map[string]any
		if err := json.Unmarshal([]byte(ev.Payload), &payload); err != nil {
			t.Fatalf("payload not json: %v (%s)", err, ev.Payload)
		}
		if payload["title"] != "您有一条催办提醒" || payload["recipient_user_id"].(float64) != 42 {
			t.Fatalf("payload mismatch: %s", ev.Payload)
		}
	}
	if !adminStreams["admin-tok-1"] || !adminStreams["admin-tok-2"] {
		t.Fatalf("admin events missing tokens: %v", adminStreams)
	}
	// app 会话同样送达。
	if len(bus.app) != 1 || bus.app[0].Key != "app-tok-1" {
		t.Fatalf("app events = %+v", bus.app)
	}
}

func TestPublishNotifyEventSkipsOfflineClientType(t *testing.T) {
	bus, rdb := newCaptureBus(t)
	// 该用户只有 admin 会话在线：app 频道不应有任何事件。
	svc := newNotifyTestService(&fakeTokenLookup{tokens: map[authenticationV1.ClientType]map[int64][]string{
		authenticationV1.ClientType_admin: {7: {"only-admin"}},
	}}, rdb)

	svc.publishNotifyEvent(context.Background(), 7, &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(1))})
	svc.publishNotifyEvent(context.Background(), 7, &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(2))})

	waitUntil(t, func() bool { return len(bus.admin) >= 2 })
	if len(bus.app) != 0 {
		t.Fatalf("offline client type got events: %+v", bus.app)
	}
	if len(bus.admin) != 2 {
		t.Fatalf("admin events = %d, want 2", len(bus.admin))
	}
}

func TestPublishNotifyEventNilDepsTolerant(t *testing.T) {
	// 总线/令牌查询任一未装配：静默跳过，不 panic（落库已完成，投递失败有轮询兜底）。
	svc := newNotifyTestService(nil, nil)
	svc.publishNotifyEvent(context.Background(), 1, &internalMessageV1.InternalMessageRecipient{})
	svc.notifyRdb = miniredisClient(t)
	svc.authenticator = nil
	svc.publishNotifyEvent(context.Background(), 1, &internalMessageV1.InternalMessageRecipient{})
}

func TestPublishNotifyEventRecipientJSONContract(t *testing.T) {
	// 载荷是 encoding/json 序列化的 recipient 结构——与 admin 网页端既有
	// 解析契约一致（键为 proto json_name 驼峰）。
	bus, rdb := newCaptureBus(t)
	svc := newNotifyTestService(&fakeTokenLookup{tokens: map[authenticationV1.ClientType]map[int64][]string{
		authenticationV1.ClientType_admin: {1: {"tok"}},
	}}, rdb)
	svc.publishNotifyEvent(context.Background(), 1, &internalMessageV1.InternalMessageRecipient{
		Id:    trans.Ptr(int64(5)),
		Title: trans.Ptr("t"),
	})

	waitUntil(t, func() bool { return len(bus.admin) >= 1 })
	if !strings.Contains(bus.admin[0].Payload, `"id":5`) || !strings.Contains(bus.admin[0].Payload, `"title":"t"`) {
		t.Fatalf("recipient json contract broken: %s", bus.admin[0].Payload)
	}
}
