package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
)

func TestBatchAUserRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAUserRepo(ec)
	sysCtx := batchASystemCtx()
	tid := int64(700)
	tCtx := batchATenantCtx(tid)

	// Invalid parameter guards
	_, err := repo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = repo.Get(sysCtx, nil)
	assert.Error(t, err)
	_, err = repo.Create(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(sysCtx, nil))

	// Tenant scope guards under system context
	_, err = repo.Get(sysCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Username{Username: "alice"}})
	assert.Error(t, err)
	_, err = repo.UserExists(sysCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice"}})
	assert.Error(t, err)
	_, err = repo.UserExists(sysCtx, &identityV1.UserExistsRequest{})
	assert.Error(t, err)

	// Empty list helpers
	users, err := repo.ListUsersByIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, users)

	rids, pids, oids, err := repo.ListUserRelationIDs(sysCtx, 0)
	require.NoError(t, err)
	assert.Empty(t, rids)
	assert.Empty(t, pids)
	assert.Empty(t, oids)

	// BeginTx / FinishTx helper
	tx, err := repo.BeginTx(sysCtx)
	require.NoError(t, err)
	repo.FinishTx(nil, nil)
	repo.FinishTx(tx, nil)

	// Create user with relations
	normalStatus := identityV1.User_NORMAL
	male := identityV1.User_MALE
	u1, err := repo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId:    trans.Ptr(tid),
			Username:    trans.Ptr("alice"),
			Realname:    trans.Ptr("Alice"),
			Email:       trans.Ptr("alice@example.com"),
			Gender:      &male,
			Status:      &normalStatus,
			RoleId:      trans.Ptr(int64(1)),
			RoleIds:     []int64{1, 2},
			OrgUnitId:   trans.Ptr(int64(10)),
			OrgUnitIds:  []int64{10},
			PositionId:  trans.Ptr(int64(20)),
			PositionIds: []int64{20},
			CreatedBy:   trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, u1)
	assert.Equal(t, "alice", u1.GetUsername())

	u2, err := repo.Create(tCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId: trans.Ptr(tid),
			Username: trans.Ptr("bob"),
			Realname: trans.Ptr("Bob"),
			Status:   &normalStatus,
		},
	})
	require.NoError(t, err)

	// Count & UserExists
	cnt, err := repo.Count(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)

	ex, err := repo.UserExists(tCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Id{Id: u1.GetId()}})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())

	ex, err = repo.UserExists(tCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice"}})
	require.NoError(t, err)
	assert.True(t, ex.GetExist())

	// Get by ID and username
	got, err := repo.Get(tCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: u1.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "alice", got.GetUsername())

	got, err = repo.Get(tCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Username{Username: "alice"}})
	require.NoError(t, err)
	assert.Equal(t, u1.GetId(), got.GetId())

	// List users (no filter + relation filters + unmatched relation filter)
	listResp, err := repo.List(tCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(2), listResp.GetTotal())

	listFiltered, err := repo.List(tCtx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "role_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "1"}},
					{Field: "org_unit_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "10"}},
					{Field: "position_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "20"}},
				},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), listFiltered.GetTotal())

	listEmpty, err := repo.List(tCtx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "role_ids", Op: paginationV1.Operator_IN, Values: []string{"9999"}},
					{Field: "org_unit_ids", Op: paginationV1.Operator_IN, Values: []string{"9999"}},
					{Field: "position_ids", Op: paginationV1.Operator_IN, Values: []string{"9999"}},
				},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(0), listEmpty.GetTotal())

	// ListUsersByIds
	byIDs, err := repo.ListUsersByIds(tCtx, []int64{u1.GetId(), u2.GetId()})
	require.NoError(t, err)
	assert.Len(t, byIDs, 2)

	// Assign individual relation methods
	require.NoError(t, repo.AssignUserRole(tCtx, &permissionV1.UserRole{UserId: u2.Id, RoleId: trans.Ptr(int64(5))}))
	require.NoError(t, repo.AssignUserRoles(tCtx, u2.GetId(), []*permissionV1.UserRole{
		{TenantId: trans.Ptr(tid), UserId: u2.Id, RoleId: trans.Ptr(int64(6))},
	}))
	require.NoError(t, repo.AssignUserOrgUnit(tCtx, &identityV1.UserOrgUnit{UserId: u2.Id, OrgUnitId: trans.Ptr(int64(15))}))
	require.NoError(t, repo.AssignUserOrgUnits(tCtx, u2.GetId(), []*identityV1.UserOrgUnit{
		{TenantId: trans.Ptr(tid), UserId: u2.Id, OrgUnitId: trans.Ptr(int64(16))},
	}))
	require.NoError(t, repo.AssignUserPosition(tCtx, &identityV1.UserPosition{UserId: u2.Id, PositionId: trans.Ptr(int64(25))}))
	require.NoError(t, repo.AssignUserPositions(tCtx, u2.GetId(), []*identityV1.UserPosition{
		{TenantId: trans.Ptr(tid), UserId: u2.Id, PositionId: trans.Ptr(int64(26))},
	}))

	// Relation ID queries
	rids, err = repo.ListRoleIDsByUserID(tCtx, u2.GetId())
	require.NoError(t, err)
	assert.Equal(t, []int64{6}, rids)

	pids, err = repo.ListPositionIDsByUserID(tCtx, u2.GetId())
	require.NoError(t, err)
	assert.Equal(t, []int64{26}, pids)

	oids, err = repo.ListOrgUnitIDsByUserID(tCtx, u2.GetId())
	require.NoError(t, err)
	assert.Equal(t, []int64{16}, oids)

	uids, err := repo.ListUserIDsByOrgUnitIDs(tCtx, []int64{16}, false)
	require.NoError(t, err)
	assert.Equal(t, []int64{u2.GetId()}, uids)

	uids, err = repo.ListUserIDsByPositionIDs(tCtx, []int64{26}, false)
	require.NoError(t, err)
	assert.Equal(t, []int64{u2.GetId()}, uids)

	uids, err = repo.ListUserIDsByRoleIDs(tCtx, []int64{6}, false)
	require.NoError(t, err)
	assert.Equal(t, []int64{u2.GetId()}, uids)

	// Exercise membership-based internal helpers directly too
	batchAMustTx(t, ec, tCtx, func(tx *ent.Tx) error {
		return repo.assignMembershipRelations(tCtx, tx, tid, u2.GetId(), []int64{6}, []int64{16}, []int64{26})
	})
	mUserIDs, err := repo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(tCtx, []int64{6}, []int64{16}, []int64{26})
	require.NoError(t, err)
	assert.Equal(t, []int64{u2.GetId()}, mUserIDs)
	batchAMustTx(t, ec, tCtx, func(tx *ent.Tx) error {
		return repo.removeMembershipRelations(tCtx, tx, u2.GetId())
	})

	// Update existing user (with blacklisted fields in mask)
	require.NoError(t, repo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id: u1.GetId(),
		Data: &identityV1.User{
			Id:          u1.Id,
			Realname:    trans.Ptr("AliceUpdated"),
			RoleIds:     []int64{1, 3},
			OrgUnitIds:  []int64{10},
			PositionIds: []int64{20},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"realname", "role_ids", "position_ids", "org_unit_ids", "status", "last_login_at"}},
	}))

	// Update allow_missing creates user
	require.NoError(t, repo.Update(tCtx, &identityV1.UpdateUserRequest{
		Id:           88888,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.User{
			TenantId: trans.Ptr(tid),
			Username: trans.Ptr("charlie"),
			Realname: trans.Ptr("Charlie"),
		},
	}))

	// Delete non-existent user -> NotFound
	err = repo.Delete(tCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 777777}})
	assert.Error(t, err)

	// Delete by ID
	require.NoError(t, repo.Delete(tCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u1.GetId()}}))

	// Delete by username under tenant ctx
	require.NoError(t, repo.Delete(tCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "bob"}}))
}
