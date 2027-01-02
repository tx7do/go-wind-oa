package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
)

func TestBatchAMembershipOrgUnitRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAMembershipOrgUnitRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(100)
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)

	// Guard branches
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignMembershipOrgUnits(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, 1, nil))

	ids, err := repo.ListOrgUnitIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)

	ids, err = repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)

	ids, err = repo.ListMembershipIDsByOrgUnitIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	// Assign membership 10 -> org units 1 (no expiry, primary=true), 2 (expired, primary=false)
	// Note: unique index (tenant_id, membership_id, is_primary) limits to at most 2 rows per membership+tenant
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignMembershipOrgUnits(ctx, tx, 10, []*identityV1.MembershipOrgUnit{
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), OrgUnitId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), OrgUnitId: trans.Ptr(int64(2)), IsPrimary: trans.Ptr(false), EndAt: timeutil.TimeToTimestamppb(&past)},
		})
	})
	// Assign membership 20 -> org unit 1 (future)
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignMembershipOrgUnits(ctx, tx, 20, []*identityV1.MembershipOrgUnit{
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(20)), OrgUnitId: trans.Ptr(int64(1)), EndAt: timeutil.TimeToTimestamppb(&future)},
		})
	})

	allOUs, err := repo.ListOrgUnitIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, allOUs)

	activeOUs, err := repo.ListOrgUnitIDs(ctx, 10, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1}, activeOUs)

	mids, err := repo.ListMembershipIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 20}, mids)

	mids, err = repo.ListMembershipIDs(ctx, 2, true)
	require.NoError(t, err)
	assert.Empty(t, mids)

	mids, err = repo.ListMembershipIDsByOrgUnitIDs(ctx, []int64{1, 2}, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 20, 10}, mids)

	mids, err = repo.ListMembershipIDsByOrgUnitIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 20}, mids)

	// Remove specific
	require.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, 10, []int64{1}))
	allOUs, err = repo.ListOrgUnitIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{2}, allOUs)

	// Clean variants
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, []int64{10, 20}))
		return nil
	})
	mids, err = repo.ListMembershipIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Empty(t, mids)
}

func TestBatchAMembershipPositionRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAMembershipPositionRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(101)
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByPositionID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByPositionIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignMembershipPositions(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemovePositionsFromMembership(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemovePositionsFromMembership(ctx, 1, nil))

	ids, err := repo.ListPositionIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListMembershipIDsByPositionIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignMembershipPositions(ctx, tx, 10, []*identityV1.MembershipPosition{
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), PositionId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), PositionId: trans.Ptr(int64(2)), EndAt: timeutil.TimeToTimestamppb(&past)},
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), PositionId: trans.Ptr(int64(3)), EndAt: timeutil.TimeToTimestamppb(&future)},
		})
	})

	posIDs, err := repo.ListPositionIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2, 3}, posIDs)

	activePosIDs, err := repo.ListPositionIDs(ctx, 10, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 3}, activePosIDs)

	mids, err := repo.ListMembershipIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)

	mids, err = repo.ListMembershipIDs(ctx, 2, true)
	require.NoError(t, err)
	assert.Empty(t, mids)

	mids, err = repo.ListMembershipIDsByPositionIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)

	mids, err = repo.ListMembershipIDsByPositionIDs(ctx, []int64{1, 2}, false)
	require.NoError(t, err)
	assert.Len(t, mids, 2)

	require.NoError(t, repo.RemovePositionsFromMembership(ctx, 10, []int64{3}))
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByPositionID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByPositionIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, []int64{10}))
		return nil
	})
	posIDs, err = repo.ListPositionIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.Empty(t, posIDs)
}

func TestBatchAMembershipRoleRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAMembershipRoleRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(102)
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByRoleID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByRoleIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignMembershipRoles(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemoveRolesFromMembership(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemoveRolesFromMembership(ctx, 1, nil))

	ids, err := repo.ListRoleIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListMembershipIDsByRoleIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignMembershipRoles(ctx, tx, 10, []*permissionV1.MembershipRole{
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), RoleId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), RoleId: trans.Ptr(int64(2)), EndAt: timeutil.TimeToTimestamppb(&past)},
			{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(int64(10)), RoleId: trans.Ptr(int64(3)), EndAt: timeutil.TimeToTimestamppb(&future)},
		})
	})

	rids, err := repo.ListRoleIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2, 3}, rids)

	activeRids, err := repo.ListRoleIDs(ctx, 10, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 3}, activeRids)

	mids, err := repo.ListMembershipIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)

	mids, err = repo.ListMembershipIDs(ctx, 2, true)
	require.NoError(t, err)
	assert.Empty(t, mids)

	mids, err = repo.ListMembershipIDsByRoleIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{10}, mids)

	mids, err = repo.ListMembershipIDsByRoleIDs(ctx, []int64{1, 2}, false)
	require.NoError(t, err)
	assert.Len(t, mids, 2)

	require.NoError(t, repo.RemoveRolesFromMembership(ctx, 10, []int64{3}))
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByRoleID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByRoleIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx, []int64{10}))
		return nil
	})
	rids, err = repo.ListRoleIDs(ctx, 10, false)
	require.NoError(t, err)
	assert.Empty(t, rids)
}

func TestBatchAUserOrgUnitRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAUserOrgUnitRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(200)
	past := time.Now().Add(-24 * time.Hour)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByUserID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserOrgUnit(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserOrgUnits(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemoveOrgUnitsFromUser(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemoveOrgUnitsFromUser(ctx, 1, nil))

	ids, err := repo.ListOrgUnitIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListUserIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListUserIDsByOrgUnitIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignUserOrgUnit(ctx, tx, &identityV1.UserOrgUnit{
			UserId: trans.Ptr(int64(1)), OrgUnitId: trans.Ptr(int64(11)),
		})
	})
	ous, err := repo.ListOrgUnitIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Equal(t, []int64{11}, ous)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignUserOrgUnits(ctx, tx, 1, []*identityV1.UserOrgUnit{
			{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), OrgUnitId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
			{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), OrgUnitId: trans.Ptr(int64(2)), IsPrimary: trans.Ptr(false), EndAt: timeutil.TimeToTimestamppb(&past)},
		})
	})
	ous, err = repo.ListOrgUnitIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, ous)

	ous, err = repo.ListOrgUnitIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1}, ous)

	uids, err := repo.ListUserIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)
	uids, err = repo.ListUserIDs(ctx, 2, true)
	require.NoError(t, err)
	assert.Empty(t, uids)

	uids, err = repo.ListUserIDsByOrgUnitIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)

	require.NoError(t, repo.RemoveOrgUnitsFromUser(ctx, 1, []int64{1}))
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, []int64{1}))
		return nil
	})
	ous, err = repo.ListOrgUnitIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Empty(t, ous)
}

func TestBatchAUserPositionRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAUserPositionRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(201)
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByUserID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByPositionID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByPositionIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserPosition(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserPositions(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemovePositionsFromUser(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemovePositionsFromUser(ctx, 1, nil))

	ids, err := repo.ListPositionIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListUserIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListUserIDsByPositionIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignUserPosition(ctx, tx, &identityV1.UserPosition{
			UserId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(11)),
		})
	})
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignUserPositions(ctx, tx, 1, []*identityV1.UserPosition{
			{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
			{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(2)), EndAt: timeutil.TimeToTimestamppb(&past)},
			{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(3)), EndAt: timeutil.TimeToTimestamppb(&future)},
		})
	})

	posIDs, err := repo.ListPositionIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2, 3}, posIDs)
	posIDs, err = repo.ListPositionIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 3}, posIDs)

	uids, err := repo.ListUserIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)
	uids, err = repo.ListUserIDsByPositionIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)

	require.NoError(t, repo.RemovePositionsFromUser(ctx, 1, []int64{3}))
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByPositionID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByPositionIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, []int64{1}))
		return nil
	})
	posIDs, err = repo.ListPositionIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Empty(t, posIDs)
}

func TestBatchAUserRoleRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAUserRoleRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(202)
	past := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(24 * time.Hour)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanRelationsByUserID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, nil))
		assert.NoError(t, repo.CleanRelationsByRoleID(ctx, tx, 0))
		assert.NoError(t, repo.CleanRelationsByRoleIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserRole(ctx, tx, nil))
		assert.NoError(t, repo.AssignUserRoles(ctx, tx, 0, nil))
		return nil
	})
	assert.NoError(t, repo.RemoveRolesFromUser(ctx, 0, []int64{1}))
	assert.NoError(t, repo.RemoveRolesFromUser(ctx, 1, nil))

	ids, err := repo.ListRoleIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	rows, err := repo.ListByUserID(ctx, 0, false)
	require.NoError(t, err)
	assert.Nil(t, rows)
	ids, err = repo.ListUserIDs(ctx, 0, false)
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListUserIDsByRoleIDs(ctx, nil, false)
	require.NoError(t, err)
	assert.Nil(t, ids)

	// AssignUserRole single
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.AssignUserRole(ctx, tx, &permissionV1.UserRole{
			UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(99)),
		})
	})

	// AssignRolesToUser (own tx)
	require.NoError(t, repo.AssignRolesToUser(ctx, 1, []*permissionV1.UserRole{
		{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(1)), IsPrimary: trans.Ptr(true)},
		{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(2)), EndAt: timeutil.TimeToTimestamppb(&past)},
		{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(3)), EndAt: timeutil.TimeToTimestamppb(&future)},
	}))

	rids, err := repo.ListRoleIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2, 3}, rids)
	rids, err = repo.ListRoleIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 3}, rids)

	rows, err = repo.ListByUserID(ctx, 1, true)
	require.NoError(t, err)
	assert.Len(t, rows, 3)
	rows, err = repo.ListByUserID(ctx, 1, false)
	require.NoError(t, err)
	assert.Len(t, rows, 2)

	uids, err := repo.ListUserIDs(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)
	uids, err = repo.ListUserIDsByRoleIDs(ctx, []int64{1, 2}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, uids)

	// Tenant-scoped remove should NOT delete another tenant's row
	otherCtx := batchATenantCtx(tid + 1)
	require.NoError(t, repo.RemoveRolesFromUser(otherCtx, 1, []int64{1}))
	rids, err = repo.ListRoleIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Contains(t, rids, int64(1))

	// Same-tenant remove SHOULD delete it
	tCtx := batchATenantCtx(tid)
	require.NoError(t, repo.RemoveRolesFromUser(tCtx, 1, []int64{1}))
	rids, err = repo.ListRoleIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.NotContains(t, rids, int64(1))

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.CleanRelationsByRoleID(ctx, tx, 2))
		require.NoError(t, repo.CleanRelationsByRoleIDs(ctx, tx, []int64{99}))
		require.NoError(t, repo.CleanRelationsByUserIDs(ctx, tx, []int64{1}))
		return nil
	})
	rids, err = repo.ListRoleIDs(ctx, 1, false)
	require.NoError(t, err)
	assert.Empty(t, rids)
}
