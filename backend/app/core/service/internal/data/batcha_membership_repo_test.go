package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
)

func TestBatchAMembershipRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAMembershipRepo(ec)
	sysCtx := batchASystemCtx()
	tid := int64(600)
	tCtx := batchATenantCtx(tid)
	userID := int64(10)

	// Tenant scope guard
	_, err := repo.GetMembershipIDByUserID(sysCtx, userID)
	assert.Error(t, err)

	// CleanRelationsByUserID zero guard
	batchAMustTx(t, ec, sysCtx, func(tx *ent.Tx) error {
		return repo.CleanRelationsByUserID(sysCtx, tx, 0)
	})

	// AssignTenantMembershipWith (creates membership + roles + org unit + positions)
	status := identityV1.Membership_ACTIVE
	require.NoError(t, repo.AssignTenantMembershipWith(sysCtx, &identityV1.Membership{
		TenantId:    trans.Ptr(tid),
		UserId:      trans.Ptr(userID),
		RoleId:      trans.Ptr(int64(1)),
		RoleIds:     []int64{1, 2},
		OrgUnitId:   trans.Ptr(int64(10)),
		OrgUnitIds:  []int64{10},
		PositionId:  trans.Ptr(int64(20)),
		PositionIds: []int64{20, 21},
		Status:      &status,
		CreatedBy:   trans.Ptr(int64(1)),
	}))

	// GetMembershipID / ByUserTenant / Active / ByUserID
	mid, err := repo.GetMembershipID(tCtx, userID)
	require.NoError(t, err)
	assert.Greater(t, mid, int64(0))

	mid2, err := repo.GetMembershipIDByUserID(tCtx, userID)
	require.NoError(t, err)
	assert.Equal(t, mid, mid2)

	m, err := repo.GetMembershipByUserTenant(tCtx, userID)
	require.NoError(t, err)
	assert.Equal(t, mid, m.GetId())

	actives, err := repo.GetUserActiveMemberships(tCtx, userID)
	require.NoError(t, err)
	assert.Len(t, actives, 1)

	// Relation ID queries
	rids, pids, oids, err := repo.ListMembershipRelationIDs(tCtx, userID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, rids)
	assert.ElementsMatch(t, []int64{20, 21}, pids)
	assert.ElementsMatch(t, []int64{10}, oids)

	rids2, err := repo.ListMembershipRoleIDs(tCtx, userID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, rids2)

	rids3, err := repo.GetRoleIDsByMembership(tCtx, mid)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, rids3)

	oids2, err := repo.ListMembershipOrgUnitIDs(tCtx, userID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10}, oids2)

	pids2, err := repo.ListMembershipPositionIDs(tCtx, userID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{20, 21}, pids2)

	// Reverse lookups
	uids, err := repo.ListUserIDs(sysCtx, mid, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByMembershipIDs(sysCtx, []int64{mid}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByOrgUnitID(sysCtx, 10, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByOrgUnitIDs(sysCtx, []int64{10, 11}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByPositionID(sysCtx, 20, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByPositionIDs(sysCtx, []int64{20}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByRoleID(sysCtx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	uids, err = repo.ListUserIDsByRoleIDs(sysCtx, []int64{1}, true)
	require.NoError(t, err)
	assert.Equal(t, []int64{userID}, uids)

	// Assign individual relation sets
	require.NoError(t, repo.AssignMembershipRoles(tCtx, userID, []*permissionV1.MembershipRole{
		{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(mid), RoleId: trans.Ptr(int64(3))},
	}))
	require.NoError(t, repo.AssignMembershipPositions(tCtx, userID, []*identityV1.MembershipPosition{
		{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(mid), PositionId: trans.Ptr(int64(30))},
	}))
	require.NoError(t, repo.AssignMembershipOrgUnits(tCtx, userID, []*identityV1.MembershipOrgUnit{
		{TenantId: trans.Ptr(tid), MembershipId: trans.Ptr(mid), OrgUnitId: trans.Ptr(int64(40))},
	}))

	// Set single fields + clear variants
	require.NoError(t, repo.SetUserOrgUnitID(tCtx, userID, 99))
	require.NoError(t, repo.SetUserOrgUnitID(tCtx, userID, 0))
	require.NoError(t, repo.SetUserRoleID(tCtx, userID, 88))
	require.NoError(t, repo.SetUserRoleID(tCtx, userID, 0))
	require.NoError(t, repo.SetUserPositionID(tCtx, userID, 77))
	require.NoError(t, repo.SetUserPositionID(tCtx, userID, 0))

	disabled := identityV1.Membership_DISABLED
	require.NoError(t, repo.SetUserStatus(tCtx, userID, &disabled))
	require.NoError(t, repo.SetUserStatus(tCtx, userID, nil))

	future := time.Now().Add(48 * time.Hour)
	require.NoError(t, repo.SetUserEndAt(tCtx, userID, &future))
	require.NoError(t, repo.SetUserEndAt(tCtx, userID, nil))

	// createMembership wrapper
	batchAMustTx(t, ec, sysCtx, func(tx *ent.Tx) error {
		_, e := repo.createMembership(sysCtx, tx, &identityV1.Membership{
			TenantId: trans.Ptr(tid),
			UserId:   trans.Ptr(int64(11)),
			Status:   &status,
		})
		return e
	})

	// CleanRelationsByUserID deletes membership + all child relations
	batchAMustTx(t, ec, tCtx, func(tx *ent.Tx) error {
		return repo.CleanRelationsByUserID(tCtx, tx, userID)
	})
	actives, err = repo.GetUserActiveMemberships(tCtx, userID)
	require.NoError(t, err)
	assert.Empty(t, actives)
}
