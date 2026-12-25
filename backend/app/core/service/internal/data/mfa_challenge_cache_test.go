package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
)

func newTestMfaChallengeCache(t *testing.T) *MfaChallengeCache {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return &MfaChallengeCache{
		log: log.NewHelper(log.DefaultLogger),
		rdb: rdb,
	}
}

func TestMfaChallengeCache_LoginAtomicAndFailureLimit(t *testing.T) {
	cache := newTestMfaChallengeCache(t)
	ctx := context.Background()

	payload := &authenticationV1.UserTokenPayload{
		UserId:   42,
		TenantId: trans.Ptr(int64(7)),
		Username: trans.Ptr("alice"),
	}
	opId, err := cache.SetLoginChallenge(ctx, payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)
	require.NotEmpty(t, opId)

	// Peek 不消耗
	peek1, err := cache.PeekLoginChallenge(ctx, opId)
	require.NoError(t, err)
	assert.Equal(t, int64(42), peek1.Payload.GetUserId())
	assert.Equal(t, authenticationV1.ClientType_admin, peek1.ClientType)

	// 原子消耗仅第一次成功（防并发双花）
	assert.True(t, cache.TakeLoginChallengeAtomic(ctx, opId))
	assert.False(t, cache.TakeLoginChallengeAtomic(ctx, opId))
	_, err = cache.PeekLoginChallenge(ctx, opId)
	assert.ErrorIs(t, err, ErrMfaChallengeNotFound)

	// 失败计数达上限自动作废挑战
	opId2, err := cache.SetLoginChallenge(ctx, payload, authenticationV1.ClientType_app)
	require.NoError(t, err)
	assert.False(t, cache.RecordLoginFailure(ctx, opId2))
	assert.False(t, cache.RecordLoginFailure(ctx, opId2))
	assert.True(t, cache.RecordLoginFailure(ctx, opId2))
	_, err = cache.PeekLoginChallenge(ctx, opId2)
	assert.ErrorIs(t, err, ErrMfaChallengeNotFound)
}

func TestMfaChallengeCache_EnrollAndCooldown(t *testing.T) {
	cache := newTestMfaChallengeCache(t)
	ctx := context.Background()

	assert.True(t, cache.TryAcquireEnrollCooldown(ctx, 1, 10))
	assert.False(t, cache.TryAcquireEnrollCooldown(ctx, 1, 10))
	assert.True(t, cache.TryAcquireEnrollCooldown(ctx, 1, 11))

	opId, err := cache.SetEnrollChallenge(ctx, "SECRETBASE32", 1, 10)
	require.NoError(t, err)
	ec, err := cache.PeekEnrollChallenge(ctx, opId)
	require.NoError(t, err)
	assert.Equal(t, "SECRETBASE32", ec.Secret)
	assert.Equal(t, int64(1), ec.TenantID)
	assert.Equal(t, int64(10), ec.UserID)

	cache.DeleteEnrollChallenge(ctx, opId)
	_, err = cache.PeekEnrollChallenge(ctx, opId)
	assert.ErrorIs(t, err, ErrMfaChallengeNotFound)
}
