package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

func TestRequirePlatformAdmin(t *testing.T) {
	l := log.NewHelper(log.DefaultLogger)

	// 无认证信息 -> 拒绝
	err := requirePlatformAdmin(context.Background(), l, "tenant")
	require.Error(t, err)

	// 普通租户管理员 -> 403 Forbidden
	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          10,
		TenantId:        trans.Ptr(int64(1)),
		IsPlatformAdmin: trans.Ptr(false),
	})
	err = requirePlatformAdmin(tenantCtx, l, "tenant")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "platform")

	// 平台管理员 -> 放行
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
	})
	assert.NoError(t, requirePlatformAdmin(platCtx, l, "tenant"))
}
