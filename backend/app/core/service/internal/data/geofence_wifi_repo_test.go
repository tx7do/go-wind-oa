package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestGeofenceAndWifiRepo_UpdateNotFound(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	gfRepo := &GeofenceRepo{entClient: ec, log: newPagingTestLogger()}
	wfRepo := &WifiFingerprintRepo{entClient: ec, log: newPagingTestLogger()}

	// 新建成功
	require.NoError(t, gfRepo.Upsert(ctx, 1, 10, 0, "HQ", 39.9, 116.4, 200))
	gfs, err := gfRepo.ListByTenant(ctx, 1)
	require.NoError(t, err)
	require.Len(t, gfs, 1)

	// 跨租户或不存在 ID 更新必须返回 NotFound
	assert.Error(t, gfRepo.Upsert(ctx, 2, 10, gfs[0].ID, "Hack", 39.9, 116.4, 200))
	assert.Error(t, gfRepo.Upsert(ctx, 1, 10, 999999, "Ghost", 39.9, 116.4, 200))
	// 同租户正常更新
	require.NoError(t, gfRepo.Upsert(ctx, 1, 10, gfs[0].ID, "HQ-2", 39.91, 116.41, 300))

	// Wi-Fi 同样验证
	require.NoError(t, wfRepo.Upsert(ctx, 1, 10, 0, "Office", "AA:BB:CC:DD:EE:FF"))
	wfs, err := wfRepo.ListByTenant(ctx, 1)
	require.NoError(t, err)
	require.Len(t, wfs, 1)

	assert.Error(t, wfRepo.Upsert(ctx, 2, 10, wfs[0].ID, "Hack", "11:22:33:44:55:66"))
	assert.Error(t, wfRepo.Upsert(ctx, 1, 10, 999999, "Ghost", "11:22:33:44:55:66"))
	require.NoError(t, wfRepo.Upsert(ctx, 1, 10, wfs[0].ID, "Office-2", "AA:BB:CC:DD:EE:00"))
}

func TestLeaveApplicationRepo_SumPendingDays(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	typeRepo := &LeaveTypeRepo{entClient: ec, log: newPagingTestLogger()}
	appRepo := &LeaveApplicationRepo{entClient: ec, log: newPagingTestLogger()}

	lt, err := typeRepo.Create(ctx, 10, 1, "ANNUAL", "年假", 5)
	require.NoError(t, err)

	d2026 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	d2025 := time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local)

	// 两条 2026 PENDING（2 + 1.5 = 3.5）
	_, err = appRepo.Create(ctx, 10, 1, lt.GetId(), d2026, d2026.AddDate(0, 0, 1), 2, "a", 0, 1)
	require.NoError(t, err)
	_, err = appRepo.Create(ctx, 10, 1, lt.GetId(), d2026, d2026.AddDate(0, 0, 1), 1.5, "b", 0, 0)
	require.NoError(t, err)

	// 一条 APPROVED（不计入 pending）
	idApproved, err := appRepo.Create(ctx, 10, 1, lt.GetId(), d2026, d2026, 3, "c", 0, 1)
	require.NoError(t, err)
	require.NoError(t, appRepo.UpdateStatus(ctx, 10, idApproved, oaV1.LeaveApplication_APPROVED))

	// 一条 2025 PENDING（不计入 2026）
	_, err = appRepo.Create(ctx, 10, 1, lt.GetId(), d2025, d2025, 4, "d", 0, 1)
	require.NoError(t, err)

	// 一条其他用户 2026 PENDING（不计入 user 1）
	_, err = appRepo.Create(ctx, 10, 2, lt.GetId(), d2026, d2026, 5, "e", 0, 1)
	require.NoError(t, err)

	sum, err := appRepo.SumPendingDays(ctx, 10, 1, lt.GetId(), 2026)
	require.NoError(t, err)
	assert.Equal(t, 3.5, sum)
}
