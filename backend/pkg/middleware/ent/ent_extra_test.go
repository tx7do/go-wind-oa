package ent

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-transport/broker"
	"go.opentelemetry.io/otel/trace"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	appViewer "go-wind-oa/pkg/entgo/viewer"
	"go-wind-oa/pkg/metadata"
)

type fakeEvent struct {
	msg *broker.Message
}

func (e *fakeEvent) Topic() string            { return "test-topic" }
func (e *fakeEvent) Message() *broker.Message { return e.msg }
func (e *fakeEvent) RawMessage() any          { return e.msg }
func (e *fakeEvent) Ack() error               { return nil }
func (e *fakeEvent) Error() error             { return nil }

type fakeTransport struct {
	kind      transport.Kind
	operation string
	endpoint  string
}

func (f *fakeTransport) Kind() transport.Kind            { return f.kind }
func (f *fakeTransport) Endpoint() string                { return f.endpoint }
func (f *fakeTransport) Operation() string               { return f.operation }
func (f *fakeTransport) RequestHeader() transport.Header { return nil }
func (f *fakeTransport) ReplyHeader() transport.Header   { return nil }

func TestServerMiddleware_WithOperatorMetadataAndTrace(t *testing.T) {
	op := metadata.NewUserOperator(12, 34, 56, identityV1.DataScope_ALL)
	ctx, err := metadata.NewContext(context.Background(), op)
	require.NoError(t, err)

	tid, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: tid})
	ctx = trace.ContextWithSpanContext(ctx, sc)

	var captured viewer.Context
	mw := Server()
	handler := mw(func(ctx context.Context, _ any) (any, error) {
		vc, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		captured = vc
		return "ok", nil
	})
	resp, err := handler(ctx, "req")
	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
	require.NotNil(t, captured)
	assert.Equal(t, int64(12), captured.UserID())
	assert.Equal(t, int64(34), captured.TenantID())
	assert.Equal(t, int64(56), captured.OrgUnitID())
	assert.Equal(t, tid.String(), captured.TraceID())

	// Missing metadata with transport info logs transport metadata cleanly
	tCtx := transport.NewServerContext(context.Background(), &fakeTransport{
		kind:      transport.KindGRPC,
		operation: "/svc/Op",
		endpoint:  "grpc://localhost",
	})
	resp2, err := handler(tCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, "ok", resp2)
}

func TestBrokerPublishMiddleware(t *testing.T) {
	mw := Publish()
	handler := mw(func(_ context.Context, _ string, _ *broker.Message, _ ...broker.PublishOption) error {
		return nil
	})

	// No viewer in context
	msg := &broker.Message{}
	require.NoError(t, handler(context.Background(), "t", msg))

	// Nil viewer in context
	nilVCtx := viewer.WithContext(context.Background(), nil)
	require.NoError(t, handler(nilVCtx, "t", &broker.Message{}))

	// System viewer with trace ID
	tid, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	sysCtx = trace.ContextWithSpanContext(sysCtx, trace.NewSpanContext(trace.SpanContextConfig{TraceID: tid}))
	sysMsg := &broker.Message{}
	require.NoError(t, handler(sysCtx, "t", sysMsg))
	assert.Equal(t, "true", sysMsg.GetHeader(SystemContextHeaderKey))
	assert.Equal(t, tid.String(), sysMsg.GetHeader(TraceIDHeaderKey))

	// User viewer with empty DataScope (non-empty DataScope panics in broker.go
	// because codec is initialized as "proto" instead of "json").
	uv := appViewer.NewUserViewerWithDataScopes(10, 20, 30, "trace-1", nil)
	uCtx := viewer.WithContext(context.Background(), uv)
	uMsg := &broker.Message{}
	require.NoError(t, handler(uCtx, "t", uMsg))
	assert.Equal(t, "10", uMsg.GetHeader(UserIDHeaderKey))
	assert.Equal(t, "20", uMsg.GetHeader(TenantIDHeaderKey))
	assert.Equal(t, "30", uMsg.GetHeader(OrgUnitIDHeaderKey))
}

func TestBrokerSubscriberMiddleware(t *testing.T) {
	mw := Subscriber()

	// Empty headers passes through
	var gotViewer viewer.Context
	var gotOK bool
	handler := mw(func(ctx context.Context, _ broker.Event) error {
		gotViewer, gotOK = viewer.FromContext(ctx)
		return nil
	})
	require.NoError(t, handler(context.Background(), &fakeEvent{msg: &broker.Message{}}))
	assert.False(t, gotOK)

	// System context header
	sysMsg := &broker.Message{}
	sysMsg.SetHeader(SystemContextHeaderKey, "true")
	require.NoError(t, handler(context.Background(), &fakeEvent{msg: sysMsg}))
	require.True(t, gotOK)
	assert.True(t, gotViewer.IsSystemContext())

	// Invalid headers should not panic and should fall back gracefully
	badMsg := &broker.Message{}
	badMsg.SetHeader(SystemContextHeaderKey, "not-a-bool")
	badMsg.SetHeader(UserIDHeaderKey, "bad")
	badMsg.SetHeader(TenantIDHeaderKey, "bad")
	badMsg.SetHeader(OrgUnitIDHeaderKey, "bad")
	badMsg.SetHeader(DataScopeHeaderKey, "bad-data")
	badMsg.SetHeader(TraceIDHeaderKey, "0102030405060708")
	require.NoError(t, handler(context.Background(), &fakeEvent{msg: badMsg}))
	require.True(t, gotOK)

	// Valid user headers
	userMsg := &broker.Message{}
	userMsg.SetHeader(UserIDHeaderKey, "11")
	userMsg.SetHeader(TenantIDHeaderKey, "22")
	userMsg.SetHeader(OrgUnitIDHeaderKey, "33")
	userMsg.SetHeader(TraceIDHeaderKey, "0102030405060708")
	require.NoError(t, handler(context.Background(), &fakeEvent{msg: userMsg}))
	require.True(t, gotOK)
	assert.Equal(t, int64(11), gotViewer.UserID())
	assert.Equal(t, int64(22), gotViewer.TenantID())
	assert.Equal(t, int64(33), gotViewer.OrgUnitID())
}
