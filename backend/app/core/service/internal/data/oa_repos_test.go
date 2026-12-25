package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestExpenseApplicationRepo_CRUD(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	repo := &ExpenseApplicationRepo{entClient: ec, log: newPagingTestLogger()}

	const tid = int64(80)
	const uid = int64(10)

	id, total, err := repo.CreateWithItems(ctx, tid, uid, "差旅报销", []*oaV1.ExpenseItem{
		{Category: trans.Ptr("交通"), Amount: trans.Ptr(120.5), Description: trans.Ptr("高铁")},
		{Category: trans.Ptr("餐饮"), Amount: trans.Ptr(79.5), Description: trans.Ptr("午餐")},
	})
	require.NoError(t, err)
	assert.Equal(t, 200.0, total)

	got, err := repo.Get(ctx, tid, id)
	require.NoError(t, err)
	assert.Equal(t, "差旅报销", got.GetTitle())
	assert.Equal(t, 200.0, got.GetTotalAmount())
	assert.Len(t, got.GetItems(), 2)

	// 跨租户不可读取
	_, err = repo.Get(ctx, tid+1, id)
	require.Error(t, err)

	require.NoError(t, repo.UpdateStatus(ctx, tid, id, oaV1.ExpenseApplication_APPROVED))
	got, err = repo.Get(ctx, tid, id)
	require.NoError(t, err)
	assert.Equal(t, oaV1.ExpenseApplication_APPROVED, got.GetExpenseStatus())
}

func TestAttendanceRepo_CheckInOutAndSettle(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	repo := &AttendanceRepo{entClient: ec, log: newPagingTestLogger()}

	const tid = int64(81)
	const uid = int64(11)
	workDate := time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)

	// 初始无记录
	rec, err := repo.GetByUserDate(ctx, tid, uid, workDate)
	require.NoError(t, err)
	assert.Nil(t, rec)

	// 签到 -> 签退
	inTime := workDate.Add(8*time.Hour + 55*time.Minute)
	created, err := repo.CreateCheckIn(ctx, tid, uid, workDate, inTime, 39.9, 116.4, "AA:BB:CC:DD:EE:FF")
	require.NoError(t, err)

	outTime := workDate.Add(18*time.Hour + 10*time.Minute)
	require.NoError(t, repo.SetCheckOut(ctx, tid, created.ID, outTime, 39.9, 116.4, "AA:BB:CC:DD:EE:FF", oaV1.AttendanceRecord_NORMAL))

	reloaded, err := repo.GetByUserDate(ctx, tid, uid, workDate)
	require.NoError(t, err)
	require.NotNil(t, reloaded)
	dto := AttendanceRecordToDTO(reloaded)
	assert.Equal(t, oaV1.AttendanceRecord_NORMAL, dto.GetDayResult())

	// 结算物化与列表查询
	require.NoError(t, repo.SettleMaterialize(ctx, tid, 12, workDate, oaV1.AttendanceRecord_ABSENT, 0))
	rangeItems, err := repo.ListByUserRange(ctx, tid, uid, workDate, workDate)
	require.NoError(t, err)
	assert.Len(t, rangeItems, 1)

	dayItems, total, err := repo.ListByDate(ctx, tid, 0, workDate, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Len(t, dayItems, 2)
}
