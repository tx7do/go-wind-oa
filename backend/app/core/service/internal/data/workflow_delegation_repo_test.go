package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestWorkflowDelegationRepo_UpsertAndResolve(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := &WorkflowDelegationRepo{entClient: ec, log: newPagingTestLogger()}
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	const tid1 = int64(101)
	const tid2 = int64(102)
	const delegator = int64(10)

	// 初始无委托
	got, err := repo.ResolveDelegate(ctx, tid1, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got)

	// 首次创建委托 -> 20
	d1, err := repo.Upsert(ctx, tid1, delegator, delegator, 20)
	require.NoError(t, err)
	require.NotNil(t, d1)
	assert.Equal(t, int64(20), d1.GetDelegateUserId())

	got, err = repo.ResolveDelegate(ctx, tid1, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(20), got)

	// 回归 Bug #1：同一租户同一委托人再次 Upsert 必须更新而非撞唯一索引报错
	d2, err := repo.Upsert(ctx, tid1, delegator, delegator, 30)
	require.NoError(t, err)
	require.NotNil(t, d2)
	assert.Equal(t, d1.GetId(), d2.GetId(), "should update existing record in place")
	assert.Equal(t, int64(30), d2.GetDelegateUserId())

	got, err = repo.ResolveDelegate(ctx, tid1, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(30), got)

	// 租户隔离：不同租户可为同一 delegator 设置独立委托
	dOther, err := repo.Upsert(ctx, tid2, delegator, delegator, 99)
	require.NoError(t, err)
	assert.NotEqual(t, d1.GetId(), dOther.GetId())

	got, err = repo.ResolveDelegate(ctx, tid2, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(99), got)
	got, err = repo.ResolveDelegate(ctx, tid1, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(30), got)

	// 列表查询仅返回本租户（且仅 1 条，证明未产生重复行）
	listResp, err := repo.List(ctx, tid1, &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), listResp.GetTotal())
	require.Len(t, listResp.GetItems(), 1)
	assert.Equal(t, int64(30), listResp.GetItems()[0].GetDelegateUserId())

	// 删除与重复删除
	require.NoError(t, repo.DeleteByID(ctx, tid1, d1.GetId()))
	got, err = repo.ResolveDelegate(ctx, tid1, delegator)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got)
	assert.Error(t, repo.DeleteByID(ctx, tid1, d1.GetId()))
}
