package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"context"

	"google.golang.org/grpc"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
)

type fakeAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	resp *authenticationV1.ValidateTokenResponse
	err  error
}

func (f *fakeAuthClient) ValidateToken(_ context.Context, _ *authenticationV1.ValidateTokenRequest, _ ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return f.resp, f.err
}

func TestInternalMessageService_HandleAuthorize(t *testing.T) {
	svc := &InternalMessageService{
		log: log.NewHelper(log.DefaultLogger),
		authenticationServiceClient: &fakeAuthClient{
			resp: &authenticationV1.ValidateTokenResponse{
				IsValid:   true,
				IsBlocked: false,
				Payload:   &authenticationV1.UserTokenPayload{UserId: 1},
			},
		},
	}

	// stream 与 token 一致 -> 放行
	reqOK := httptest.NewRequest(http.MethodGet, "/sse?stream=tok-abc", nil)
	assert.NoError(t, svc.HandleAuthorize(reqOK, "tok-abc"))

	// stream 与 token 不一致 -> 403 拒绝（防止订阅他人通知流）
	reqMismatch := httptest.NewRequest(http.MethodGet, "/sse?stream=tok-other", nil)
	err := svc.HandleAuthorize(reqMismatch, "tok-abc")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stream does not match token")

	// 缺少 stream -> 403 拒绝
	reqEmpty := httptest.NewRequest(http.MethodGet, "/sse", nil)
	require.Error(t, svc.HandleAuthorize(reqEmpty, "tok-abc"))

	// nil request -> 拒绝不 panic
	require.Error(t, svc.HandleAuthorize(nil, "tok-abc"))

	// hashToken 确定性且固定 16 字符
	h1 := hashToken("tok-abc")
	assert.Len(t, h1, 16)
	assert.Equal(t, h1, hashToken("tok-abc"))
	assert.NotEqual(t, h1, hashToken("tok-xyz"))
}
