package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-wind-oa/app/core/service/internal/data/ent/user"
	"go-wind-oa/app/core/service/internal/data/ent/userorgunit"
	"go-wind-oa/app/core/service/internal/data/ent/userposition"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestWorkflowResolverRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	repo := &WorkflowResolverRepo{entClient: ec, log: newPagingTestLogger()}

	const tid = int64(77)

	// 创建用户（正常 & 禁用）
	alice, err := ec.Client().User.Create().SetTenantID(tid).SetUsername("alice").SetStatus(user.StatusNormal).Save(ctx)
	require.NoError(t, err)
	boss, err := ec.Client().User.Create().SetTenantID(tid).SetUsername("boss").SetStatus(user.StatusNormal).Save(ctx)
	require.NoError(t, err)
	disabledUser, err := ec.Client().User.Create().SetTenantID(tid).SetUsername("disabled").SetStatus(user.StatusDisabled).Save(ctx)
	require.NoError(t, err)
	otherTenantUser, err := ec.Client().User.Create().SetTenantID(tid + 1).SetUsername("stranger").SetStatus(user.StatusNormal).Save(ctx)
	require.NoError(t, err)

	// UserIsActive 校验状态与租户隔离
	active, err := repo.UserIsActive(ctx, tid, alice.ID)
	require.NoError(t, err)
	assert.True(t, active)

	active, err = repo.UserIsActive(ctx, tid, disabledUser.ID)
	require.NoError(t, err)
	assert.False(t, active)

	active, err = repo.UserIsActive(ctx, tid, otherTenantUser.ID)
	require.NoError(t, err)
	assert.False(t, active)

	active, err = repo.UserIsActive(ctx, tid, 0)
	require.NoError(t, err)
	assert.False(t, active)

	// ResolveUsernames 仅返回本租户匹配的用户
	names, err := repo.ResolveUsernames(ctx, tid, []int64{alice.ID, boss.ID, otherTenantUser.ID})
	require.NoError(t, err)
	assert.Equal(t, map[int64]string{alice.ID: "alice", boss.ID: "boss"}, names)

	emptyNames, err := repo.ResolveUsernames(ctx, tid, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyNames)

	// ResolveOrgLeader：主组织优先，无负责人时返回错误
	_, err = repo.ResolveOrgLeader(ctx, tid, alice.ID)
	require.Error(t, err)

	dept, err := ec.Client().OrgUnit.Create().SetTenantID(tid).SetName("Eng").SetLeaderID(boss.ID).Save(ctx)
	require.NoError(t, err)
	_, err = ec.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(alice.ID).
		SetOrgUnitID(dept.ID).
		SetIsPrimary(true).
		SetStatus(userorgunit.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	leaderID, err := repo.ResolveOrgLeader(ctx, tid, alice.ID)
	require.NoError(t, err)
	assert.Equal(t, boss.ID, leaderID)

	// ResolvePositionHolders
	const posID = int64(500)
	_, err = repo.ResolvePositionHolders(ctx, tid, posID)
	require.Error(t, err)

	_, err = ec.Client().UserPosition.Create().
		SetTenantID(tid).
		SetUserID(boss.ID).
		SetPositionID(posID).
		SetStatus(userposition.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	holders, err := repo.ResolvePositionHolders(ctx, tid, posID)
	require.NoError(t, err)
	assert.Equal(t, []int64{boss.ID}, holders)
}
