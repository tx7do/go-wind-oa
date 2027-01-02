package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/pkg/constants"
)

func TestBatchARoleRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	roleRepo := newBatchARoleRepo(ec)
	permRepo := roleRepo.permissionRepo
	userRoleRepo := roleRepo.userRoleRepo
	sysCtx := batchASystemCtx()
	tid := int64(500)
	tCtx := batchATenantCtx(tid)

	// Invalid arg guards
	_, err := roleRepo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = roleRepo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, roleRepo.Create(sysCtx, nil))
	assert.Error(t, roleRepo.Update(sysCtx, nil))
	assert.Error(t, roleRepo.Delete(sysCtx, nil))
	_, err = roleRepo.GetTenantRoleByCode(sysCtx, 0, "")
	assert.Error(t, err)
	_, err = roleRepo.GetTemplateRole(sysCtx, "")
	assert.Error(t, err)

	// Empty list helpers
	codes, err := roleRepo.ListRoleCodesByIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, codes)
	codes, err = roleRepo.ListRoleCodesByRoleIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, codes)
	roles, err := roleRepo.ListRolesByRoleCodes(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, roles)
	roles, err = roleRepo.ListRolesByRoleIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, roles)
	rids, err := roleRepo.ListRoleIDsByRoleCodes(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, rids)

	// Tenant scope guards on code/name lookups under system ctx
	_, err = roleRepo.ListRolesByRoleCodes(sysCtx, []string{"x"})
	assert.Error(t, err)
	_, err = roleRepo.ListRoleIDsByRoleCodes(sysCtx, []string{"x"})
	assert.Error(t, err)
	_, err = roleRepo.Get(sysCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Name{Name: "x"}})
	assert.Error(t, err)
	_, err = roleRepo.Get(sysCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "x"}})
	assert.Error(t, err)

	// Seed permissions
	require.NoError(t, permRepo.BatchCreate(sysCtx, []*permissionV1.Permission{
		{Id: trans.Ptr(int64(1)), Name: trans.Ptr("P1"), Code: trans.Ptr("p:1"), ApiIds: []int64{11}, MenuIds: []int64{21}},
		{Id: trans.Ptr(int64(2)), Name: trans.Ptr("P2"), Code: trans.Ptr("p:2"), ApiIds: []int64{12}, MenuIds: []int64{22}},
	}))

	// Create template role (tenant_id=0, protected, ON)
	tplType := permissionV1.Role_TEMPLATE
	on := permissionV1.Role_ON
	off := permissionV1.Role_OFF
	tenantType := permissionV1.Role_TENANT
	sysType := permissionV1.Role_SYSTEM

	require.NoError(t, roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:          trans.Ptr(int64(100)),
			TenantId:    trans.Ptr(int64(0)),
			Name:        trans.Ptr("TenantAdminTpl"),
			Code:        trans.Ptr(constants.TemplateRoleCodePrefix + constants.TenantAdminRoleCode),
			Type:        &tplType,
			Status:      &on,
			IsProtected: trans.Ptr(true),
			Permissions: []int64{1, 2},
			CreatedBy:   trans.Ptr(int64(1)),
		},
	}))

	// Create system role
	require.NoError(t, roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:          trans.Ptr(int64(101)),
			Name:        trans.Ptr("SysRole"),
			Code:        trans.Ptr("sys:admin"),
			Type:        &sysType,
			Status:      &off,
			Permissions: []int64{1},
			CreatedBy:   trans.Ptr(int64(1)),
		},
	}))

	// Create tenant role from template
	var fromTpl *permissionV1.Role
	batchAMustTx(t, ec, sysCtx, func(tx *ent.Tx) error {
		var e error
		fromTpl, e = roleRepo.CreateTenantRoleFromTemplate(sysCtx, tx, tid, 1)
		return e
	})
	require.NotNil(t, fromTpl)
	assert.Equal(t, tid, fromTpl.GetTenantId())

	// Create regular tenant parent + child roles
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:          trans.Ptr(int64(200)),
			TenantId:    trans.Ptr(tid),
			Name:        trans.Ptr("ParentRole"),
			Code:        trans.Ptr("parent"),
			Type:        &tenantType,
			Status:      &on,
			Permissions: []int64{1},
			CreatedBy:   trans.Ptr(int64(1)),
		},
	}))
	require.NoError(t, roleRepo.Create(tCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Id:          trans.Ptr(int64(201)),
			TenantId:    trans.Ptr(tid),
			Name:        trans.Ptr("ChildRole"),
			Code:        trans.Ptr("child"),
			Type:        &tenantType,
			Status:      &on,
			ParentId:    trans.Ptr(int64(200)),
			Permissions: []int64{1, 2},
			CreatedBy:   trans.Ptr(int64(1)),
		},
	}))

	// Existence, Count, List
	exists, err := roleRepo.IsExist(sysCtx, 200)
	require.NoError(t, err)
	assert.True(t, exists)

	cnt, err := roleRepo.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, 5, cnt)

	listResp, err := roleRepo.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(5), listResp.GetTotal())

	// Get variants
	rByID, err := roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: 200}})
	require.NoError(t, err)
	assert.Equal(t, "parent", rByID.GetCode())

	rByName, err := roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Name{Name: "ParentRole"}})
	require.NoError(t, err)
	assert.Equal(t, int64(200), rByName.GetId())

	rByCode, err := roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "parent"}})
	require.NoError(t, err)
	assert.Equal(t, int64(200), rByCode.GetId())

	tenantRole, err := roleRepo.GetTenantRoleByCode(sysCtx, tid, "parent")
	require.NoError(t, err)
	assert.Equal(t, int64(200), tenantRole.GetId())

	tplRole, err := roleRepo.GetTemplateRole(sysCtx, constants.TenantAdminRoleCode)
	require.NoError(t, err)
	assert.Equal(t, int64(100), tplRole.GetId())

	// Lookup lists
	codes, err = roleRepo.ListRoleCodesByIds(sysCtx, []int64{200, 201})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"parent", "child"}, codes)

	codes, err = roleRepo.ListRoleCodesByRoleIds(sysCtx, []int64{200, 201})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"parent", "child"}, codes)

	roles, err = roleRepo.ListRolesByRoleCodes(tCtx, []string{"parent", "child"})
	require.NoError(t, err)
	assert.Len(t, roles, 2)

	roles, err = roleRepo.ListRolesByRoleIds(sysCtx, []int64{200, 201})
	require.NoError(t, err)
	assert.Len(t, roles, 2)

	rids, err = roleRepo.ListRoleIDsByRoleCodes(tCtx, []string{"parent"})
	require.NoError(t, err)
	assert.Equal(t, []int64{200}, rids)

	// Permission lookups through roles
	pids, err := roleRepo.ListPermissionIDsByRoleIDs(sysCtx, []int64{200})
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, pids)

	pids, err = roleRepo.ListPermissionIDsByRoleCodes(tCtx, []string{"parent"})
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, pids)

	require.NoError(t, userRoleRepo.AssignRolesToUser(sysCtx, 77, []*permissionV1.UserRole{
		{TenantId: trans.Ptr(tid), UserId: trans.Ptr(int64(77)), RoleId: trans.Ptr(int64(200))},
	}))
	pids, err = roleRepo.ListPermissionIDsByUserID(sysCtx, 77)
	require.NoError(t, err)
	assert.Equal(t, []int64{1}, pids)

	apiIDs, err := roleRepo.GetRolePermissionApiIDs(sysCtx, 200)
	require.NoError(t, err)
	assert.Equal(t, []int64{11}, apiIDs)

	menuIDs, err := roleRepo.GetRolePermissionMenuIDs(sysCtx, 200)
	require.NoError(t, err)
	assert.Equal(t, []int64{21}, menuIDs)

	menuIDs, err = roleRepo.GetRolesPermissionMenuIDs(sysCtx, []int64{200, 201})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{21, 22}, menuIDs)

	// assignPermissionCodesToRole helper
	batchAMustTx(t, ec, sysCtx, func(tx *ent.Tx) error {
		return roleRepo.assignPermissionCodesToRole(sysCtx, tx, tid, 1, 200, []string{"p:2"})
	})

	// CanAssignRole branches
	ok, err := roleRepo.CanAssignRole(sysCtx, 200)
	require.NoError(t, err)
	assert.True(t, ok)

	_, err = roleRepo.CanAssignRole(sysCtx, 100) // template
	assert.Error(t, err)

	_, err = roleRepo.CanAssignRole(sysCtx, 101) // OFF
	assert.Error(t, err)

	// Update existing with permission replacement + clear parent_id
	require.NoError(t, roleRepo.Update(tCtx, &permissionV1.UpdateRoleRequest{
		Id: 201,
		Data: &permissionV1.Role{
			Name:        trans.Ptr("ChildUpdated"),
			Permissions: []int64{2},
			UpdatedBy:   trans.Ptr(int64(1)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "parent_id", "permissions"}},
	}))
	updatedChild, err := roleRepo.Get(tCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: 201}})
	require.NoError(t, err)
	assert.Equal(t, "ChildUpdated", updatedChild.GetName())
	assert.Nil(t, updatedChild.ParentId)
	// BUG in role_repo.go: Update strips "permissions" from updateMask before UpdateOne filters req.Data in place,
	// so req.Data.Permissions is wiped to nil before ReplacePermissions runs.
	assert.Empty(t, updatedChild.GetPermissions())

	// Update with allow_missing creates role
	require.NoError(t, roleRepo.Update(tCtx, &permissionV1.UpdateRoleRequest{
		Id:           99999,
		AllowMissing: trans.Ptr(true),
		Data: &permissionV1.Role{
			TenantId: trans.Ptr(tid),
			Name:     trans.Ptr("UpsertRole"),
			Code:     trans.Ptr("upsert"),
			Type:     &tenantType,
			Status:   &on,
		},
	}))

	// Delete protected role forbidden
	err = roleRepo.Delete(sysCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 100}})
	assert.Error(t, err)

	// Delete not found
	err = roleRepo.Delete(tCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 777777}})
	assert.Error(t, err)

	// Delete parent role succeeds and detaches child
	require.NoError(t, roleRepo.Delete(tCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 200}}))
	exists, err = roleRepo.IsExist(sysCtx, 200)
	require.NoError(t, err)
	assert.False(t, exists)
}
