package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestLoginRateLimiter(t *testing.T) *LoginRateLimiter {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return &LoginRateLimiter{
		log: log.NewHelper(log.DefaultLogger),
		rdb: rdb,
	}
}

func TestLoginRateLimiter_LockoutAndReset(t *testing.T) {
	rl := newTestLoginRateLimiter(t)
	ctx := context.Background()

	// nil receiver / nil rdb 降级放行
	var nilRL *LoginRateLimiter
	locked, _, _, err := nilRL.CheckAndIncr(ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	assert.False(t, locked)
	locked, err = nilRL.IsLocked(ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	assert.False(t, locked)

	// 前 5 次失败未触发前置锁定返回值（第 5 次计数达到阈值）
	for i := 1; i <= loginFailThreshold; i++ {
		l, attempts, _, err := rl.CheckAndIncr(ctx, "203.0.113.1", "alice")
		require.NoError(t, err)
		assert.False(t, l, "attempt %d should increment without returning locked yet", i)
		assert.Equal(t, i, attempts)
	}

	// 已达阈值 -> IsLocked 与下一次 CheckAndIncr 均返回 locked=true
	isLocked, err := rl.IsLocked(ctx, "203.0.113.1", "alice")
	require.NoError(t, err)
	assert.True(t, isLocked)

	l, attempts, retryAfter, err := rl.CheckAndIncr(ctx, "203.0.113.1", "alice")
	require.NoError(t, err)
	assert.True(t, l)
	assert.Equal(t, loginFailThreshold, attempts)
	assert.Equal(t, loginLockoutDuration, retryAfter)

	// Reset 后解除锁定
	rl.Reset(ctx, "203.0.113.1", "alice")
	isLocked, err = rl.IsLocked(ctx, "203.0.113.1", "alice")
	require.NoError(t, err)
	assert.False(t, isLocked)
}
