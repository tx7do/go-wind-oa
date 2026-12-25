package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

func TestEnsureOwner(t *testing.T) {
	// 无认证信息 -> 拒绝
	require.Error(t, ensureOwner(context.Background(), 10))

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 10})

	// 本人访问 -> 放行
	assert.NoError(t, ensureOwner(ctx, 10))

	// 他人单据 -> 403 Forbidden（防 IDOR）
	err := ensureOwner(ctx, 20)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "other user")
}
