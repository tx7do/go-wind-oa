package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	kmeta "github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	authz "github.com/tx7do/kratos-authz/middleware"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/pkg/metadata"
)

type fakeAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	validateFn func(ctx context.Context, in *authenticationV1.ValidateTokenRequest, opts ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error)
}

func (f *fakeAuthClient) ValidateToken(ctx context.Context, in *authenticationV1.ValidateTokenRequest, opts ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return f.validateFn(ctx, in, opts...)
}

type mapHeader map[string]string

func (m mapHeader) Get(key string) string      { return m[key] }
func (m mapHeader) Set(key, value string)      { m[key] = value }
func (m mapHeader) Add(key, value string)      { m[key] = value }
func (m mapHeader) Keys() []string             { return nil }
func (m mapHeader) Values(key string) []string { return nil }

type fakeGRPCTransport struct {
	op  string
	hdr mapHeader
}

func (f *fakeGRPCTransport) Kind() transport.Kind  { return transport.KindGRPC }
func (f *fakeGRPCTransport) Endpoint() string      { return "" }
func (f *fakeGRPCTransport) Operation() string     { return f.op }
func (f *fakeGRPCTransport) ReplyHeader() transport.Header { return mapHeader{} }
func (f *fakeGRPCTransport) RequestHeader() transport.Header {
	if f.hdr == nil {
		return mapHeader{}
	}
	return f.hdr
}

func bearerCtx(base context.Context, tr transport.Transporter, token string) context.Context {
	if gtr, ok := tr.(*fakeGRPCTransport); ok && gtr.hdr == nil {
		tr = &fakeGRPCTransport{op: gtr.op, hdr: mapHeader{"Authorization": "Bearer " + token}}
	}
	ctx := transport.NewServerContext(base, tr)
	return kmeta.NewServerContext(ctx, kmeta.Metadata{
		"x-md-global-authorization": []string{"Bearer " + token},
	})
}

func TestTokenChecker(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	payload := &authenticationV1.UserTokenPayload{UserId: 7, TenantId: trans.Ptr(int64(2))}

	// Valid token
	tc := NewTokenChecker(bctx, &fakeAuthClient{
		validateFn: func(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
			return &authenticationV1.ValidateTokenResponse{IsValid: true, Payload: payload}, nil
		},
	}, authenticationV1.ClientType_admin)

	ok, got := tc.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, ok)
	assert.Equal(t, int64(7), got.GetUserId())
	assert.False(t, tc.IsBlockedAccessToken(context.Background(), "tok"))

	// Invalid token
	tcInvalid := NewTokenChecker(bctx, &fakeAuthClient{
		validateFn: func(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
			return &authenticationV1.ValidateTokenResponse{IsValid: false}, nil
		},
	}, authenticationV1.ClientType_admin)
	ok, got = tcInvalid.IsValidAccessToken(context.Background(), "tok", true)
	assert.False(t, ok)
	assert.Nil(t, got)
	assert.True(t, tcInvalid.IsBlockedAccessToken(context.Background(), "tok"))

	// RPC error
	tcErr := NewTokenChecker(bctx, &fakeAuthClient{
		validateFn: func(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
			return nil, errors.New("rpc down")
		},
	}, authenticationV1.ClientType_admin)
	ok, got = tcErr.IsValidAccessToken(context.Background(), "tok", false)
	assert.False(t, ok)
	assert.Nil(t, got)
	assert.True(t, tcErr.IsBlockedAccessToken(context.Background(), "tok"))
}

func TestComposedCheckerAndOptions(t *testing.T) {
	cNil := NewAccessTokenCheckerFromFuncs(nil, nil)
	ok, payload := cNil.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, ok)
	assert.Nil(t, payload)
	assert.False(t, cNil.IsBlockedAccessToken(context.Background(), "tok"))

	want := &authenticationV1.UserTokenPayload{UserId: 99}
	cCustom := NewAccessTokenCheckerFromFuncs(
		func(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) { return true, want },
		func(context.Context, string) bool { return true },
	)
	ok, payload = cCustom.IsValidAccessToken(context.Background(), "tok", false)
	assert.True(t, ok)
	assert.Equal(t, want, payload)
	assert.True(t, cCustom.IsBlockedAccessToken(context.Background(), "tok"))

	var op options
	WithAccessTokenChecker(cCustom)(&op)
	assert.Equal(t, cCustom, op.accessTokenChecker)
	WithEnableCheckRefreshTokenExpiration(true)(&op)
	assert.True(t, op.enableCheckRefreshTokenExpiration)
	WithEnableCheckScopes(true)(&op)
	assert.True(t, op.enableCheckScopes)
	WithInjectOperatorId(true)(&op)
	assert.True(t, op.injectOperatorId)
	WithInjectTenantId(true)(&op)
	assert.True(t, op.injectTenantId)
	WithInjectEnt(true)(&op)
	assert.True(t, op.injectEnt)
	WithInjectMetadata(true)(&op)
	assert.True(t, op.injectMetadata)
	WithEnableAuthority(true)(&op)
	assert.True(t, op.enableAuthz)
	WithLogger(log.DefaultLogger)(&op)
	assert.NotNil(t, op.log)
}

func TestServerMiddleware_ErrorsAndSuccess(t *testing.T) {
	noopHandler := func(ctx context.Context, req any) (any, error) {
		return ctx, nil
	}

	// Missing transport
	mw := Server()
	_, err := mw(noopHandler)(context.Background(), nil)
	assert.Equal(t, ErrWrongContext, err)

	// Missing bearer token
	tr := &fakeGRPCTransport{op: "/svc/Test"}
	_, err = mw(noopHandler)(transport.NewServerContext(context.Background(), tr), nil)
	assert.Equal(t, ErrMissingBearerToken, err)

	// Missing accessTokenChecker
	_, err = mw(noopHandler)(bearerCtx(context.Background(), tr, "tok"), nil)
	assert.Equal(t, ErrAccessTokenCheckerNotConfigured, err)

	// Invalid access token
	mwInvalid := Server(WithAccessTokenCheckerFromFuncs(
		func(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) { return false, nil },
		nil,
	))
	_, err = mwInvalid(noopHandler)(bearerCtx(context.Background(), tr, "tok"), nil)
	assert.Equal(t, ErrAccessTokenExpired, err)

	// Success with all injections enabled on HTTP transport
	type testReq struct {
		OperatorId *int64
	}
	payload := &authenticationV1.UserTokenPayload{
		UserId:    42,
		TenantId:  trans.Ptr(int64(7)),
		OrgUnitId: trans.Ptr(int64(3)),
		DataScope: trans.Ptr(identityV1.DataScope_ALL),
		Roles:     []string{"admin"},
	}
	mwOK := Server(
		WithAccessTokenCheckerFromFuncs(
			func(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) { return true, payload },
			nil,
		),
		WithInjectOperatorId(true),
		WithInjectTenantId(true),
		WithInjectEnt(true),
		WithInjectMetadata(true),
		WithEnableAuthority(true),
		WithLogger(log.DefaultLogger),
	)

	// Use nil req error path for injectOperatorId
	_, err = mwOK(noopHandler)(bearerCtx(context.Background(), tr, "tok"), nil)
	assert.Equal(t, ErrInvalidRequest, err)

	// Use khttp.Transport
	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	htr := &khttp.Transport{}
	// Fall back to fakeGRPCTransport when khttp.Transport fields are unexported
	_ = httpReq
	_ = htr

	// Run happy path with gRPC transport + trace ID
	tid, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	baseCtx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{TraceID: tid}))
	req := &testReq{}
	res, err := mwOK(noopHandler)(bearerCtx(baseCtx, tr, "tok"), req)
	require.NoError(t, err)
	outCtx := res.(context.Context)

	// Verify injected values
	gotPayload, err := FromContext(outCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(42), gotPayload.GetUserId())

	require.NotNil(t, req.OperatorId)
	assert.Equal(t, int64(42), *req.OperatorId)

	vc, ok := viewer.FromContext(outCtx)
	require.True(t, ok)
	assert.Equal(t, int64(42), vc.UserID())
	assert.Equal(t, tid.String(), vc.TraceID())

	opMD, err := metadata.FromServerContext(outCtx)
	require.NoError(t, err)
	assert.Equal(t, int64(42), opMD.GetUserId())

	azClaims, ok := authz.FromContext(outCtx)
	require.True(t, ok)
	require.NotNil(t, azClaims.Action)
	assert.Equal(t, defaultAction, *azClaims.Action)

	// Also verify setRequestTenantId(nil, ...) error branch
	assert.Equal(t, ErrInvalidRequest, setRequestTenantId(nil, payload))
}
