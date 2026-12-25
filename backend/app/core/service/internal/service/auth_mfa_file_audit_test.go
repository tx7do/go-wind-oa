package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	"go-wind-oa/app/core/service/internal/data/ent/usermfafactor"
)

func TestAuthenticationService_RateLimitBlocksLockedUser(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bCtx := newServiceTestBootstrapCtx()
	rl := data.NewLoginRateLimiter(bCtx, rdb)
	ctx := context.Background()

	// 连续失败 5 次触发锁定
	for i := 0; i < 5; i++ {
		_, _, _, err := rl.CheckAndIncr(ctx, "", "victim")
		require.NoError(t, err)
	}

	svc := &AuthenticationService{
		log:         log.NewHelper(log.DefaultLogger),
		rateLimiter: rl,
	}
	_, err := svc.doGrantTypePassword(ctx, &authenticationV1.LoginRequest{
		Identifier: &authenticationV1.LoginRequest_Username{Username: "victim"},
		GrantType:  authenticationV1.GrantType_password,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "too many failed login attempts")
}

func TestAuthAndMfaHelpers(t *testing.T) {
	// normalizeLoginVerifyError 防用户枚举
	for _, err := range []error{
		authenticationV1.ErrorUserNotFound("nope"),
		authenticationV1.ErrorUserFreeze("frozen"),
		authenticationV1.ErrorInvalidPassword("bad"),
	} {
		norm := normalizeLoginVerifyError(err)
		assert.True(t, authenticationV1.IsInvalidPassword(norm), "should normalize %v", err)
		assert.Contains(t, norm.Error(), "invalid username or password")
	}
	otherErr := authenticationV1.ErrorInternalServerError("db down")
	assert.Equal(t, otherErr, normalizeLoginVerifyError(otherErr))

	// containsPermission
	assert.True(t, containsPermission([]string{"a", "b"}, "b"))
	assert.False(t, containsPermission([]string{"a", "b"}, "c"))
	assert.False(t, containsPermission(nil, "a"))

	// methodToEntity & parseFactorId
	entMethod, err := methodToEntity(authenticationV1.MFAMethod_TOTP)
	require.NoError(t, err)
	assert.Equal(t, usermfafactor.MethodTotp, entMethod)
	_, err = methodToEntity(authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED)
	require.Error(t, err)

	fid, err := parseFactorId("12345")
	require.NoError(t, err)
	assert.Equal(t, int64(12345), fid)
	_, err = parseFactorId("abc")
	require.Error(t, err)

	// buildEnrolledProto
	now := time.Now()
	enrolled := buildEnrolledProto([]data.EnrolledFactorInfo{
		{ID: 7, Method: authenticationV1.MFAMethod_TOTP, DisplayName: "MyPhone", Enabled: true, CreatedAt: &now, LastUsedAt: &now},
	})
	require.Len(t, enrolled, 1)
	assert.Equal(t, "7", enrolled[0].GetId())
	assert.Equal(t, "MyPhone", enrolled[0].GetDisplay())
	assert.True(t, enrolled[0].GetEnabled())
	assert.NotNil(t, enrolled[0].GetCreatedAt())
	assert.NotNil(t, enrolled[0].GetLastUsedAt())
}

func TestParseKey(t *testing.T) {
	cases := []struct {
		key      string
		folder   string
		filename string
		ext      string
	}{
		{"", "", "", ""},
		{"/a/b/c.PNG", "a/b", "c", "png"},
		{"a/b/", "a/b", "", ""},
		{".env", "", ".env", ""},
		{"README", "", "README", ""},
		{"docs/report.tar.gz", "docs", "report.tar", "gz"},
	}
	for _, tc := range cases {
		f, n, e := parseKey(tc.key)
		assert.Equal(t, tc.folder, f, "key=%s folder", tc.key)
		assert.Equal(t, tc.filename, n, "key=%s filename", tc.key)
		assert.Equal(t, tc.ext, e, "key=%s ext", tc.key)
	}
}
