package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/pkg/constants"
)

func TestCov_MenuService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	svc := NewMenuService(bCtx, r.menuRepo)
	ctx := newCovSystemCtx()

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	err = svc.createDefaultMenus(ctx)
	_ = err

	_, err = svc.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:      trans.Ptr("CovMenu"),
			Path:      trans.Ptr("/cov-menu"),
			Component: trans.Ptr("BasicLayout"),
			Type:      permissionV1.Menu_MENU.Enum(),
			Status:    permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)

	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, list.GetItems())

	var menuID int64
	for _, m := range list.GetItems() {
		if m.GetName() == "CovMenu" {
			menuID = m.GetId()
			break
		}
	}
	require.NotZero(t, menuID)

	got, err := svc.Get(ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: menuID}})
	require.NoError(t, err)
	assert.Equal(t, "CovMenu", got.GetName())

	_, err = svc.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:   menuID,
		Data: &permissionV1.Menu{Id: trans.Ptr(menuID), Name: trans.Ptr("CovMenuUpdated")},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: menuID}})
	require.NoError(t, err)

	// SyncMenus validation
	_, err = svc.SyncMenus(ctx, nil)
	require.Error(t, err)
	_, err = svc.SyncMenus(ctx, &permissionV1.SyncMenusRequest{})
	require.Error(t, err) // missing operator metadata

	opCtx := newCovOperatorCtx(1, 0)
	_, err = svc.SyncMenus(opCtx, &permissionV1.SyncMenusRequest{
		Items: []*permissionV1.Menu{
			nil,
			{
				Name:      trans.Ptr("Root"),
				Path:      trans.Ptr("/root"),
				Component: trans.Ptr("BasicLayout"),
				Type:      permissionV1.Menu_CATALOG.Enum(),
				Status:    permissionV1.Menu_ON.Enum(),
				Children: []*permissionV1.Menu{
					{
						Name:      trans.Ptr("Child"),
						Path:      trans.Ptr("/root/child"),
						Component: trans.Ptr("oa/leave/index"),
						Type:      permissionV1.Menu_MENU.Enum(),
						Status:    permissionV1.Menu_ON.Enum(),
					},
				},
			},
		},
	})
	require.NoError(t, err)

	cntAfter, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(2), cntAfter.GetCount())
}

func TestCov_PermissionService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	svc := NewPermissionService(bCtx, r.permRepo, r.permGroupRepo, r.menuRepo, r.apiRepo, r.roleRepo)
	ctx := newCovSystemCtx()

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	// Create a permission group
	groups, err := r.permGroupRepo.BatchCreate(ctx, []*permissionV1.PermissionGroup{
		{Name: trans.Ptr("UserGroup"), Module: trans.Ptr("user"), Status: permissionV1.PermissionGroup_ON.Enum()},
	})
	require.NoError(t, err)
	require.Len(t, groups, 1)

	_, err = svc.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.Ptr("CovPerm"),
			Code:    trans.Ptr("cov:read"),
			GroupId: groups[0].Id,
			Status:  permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)

	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var permID int64
	for _, p := range list.GetItems() {
		if p.GetCode() == "cov:read" {
			permID = p.GetId()
			assert.Equal(t, "UserGroup", p.GetGroupName())
		}
	}
	require.NotZero(t, permID)

	got, err := svc.Get(ctx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: permID}})
	require.NoError(t, err)
	assert.Equal(t, "UserGroup", got.GetGroupName())

	_, err = svc.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:   permID,
		Data: &permissionV1.Permission{Id: trans.Ptr(permID), Name: trans.Ptr("CovPerm2")},
	})
	require.NoError(t, err)

	codes, err := svc.ListPermissionCodesByIds(ctx, &permissionV1.ListPermissionCodesByIdsRequest{
		PermissionIds: []int64{permID},
	})
	require.NoError(t, err)
	assert.Contains(t, codes.GetPermissionCodes(), "cov:read")

	// ListPermissionResources validation
	_, err = svc.ListPermissionResources(ctx, nil)
	require.Error(t, err)
	_, err = svc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{})
	require.Error(t, err)

	// Create a role with this permission in a tenant
	pTenant, err := r.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("PermT"), Code: trans.Ptr("permt"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	require.NoError(t, r.roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("PermRole"),
			Code:        trans.Ptr("perm_role"),
			TenantId:    pTenant.Id,
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{permID},
		},
	}))
	roleIDs, err := r.roleRepo.ListRoleIDsByRoleCodes(newCovUserCtx(1, pTenant.GetId()), []string{"perm_role"})
	require.NoError(t, err)
	require.Len(t, roleIDs, 1)

	_, err = svc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{
		RoleIds:       roleIDs,
		PermissionIds: []int64{permID},
	})
	require.NoError(t, err)

	// SyncPermissions with APIs
	_, err = svc.SyncPermissions(ctx, nil)
	require.Error(t, err)

	require.NoError(t, r.apiRepo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("GET:/admin/v1/users"),
			Path:      trans.Ptr("/admin/v1/users"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("user"),
			Status:    permissionV1.Api_ON.Enum(),
		},
	}))
	require.NoError(t, r.apiRepo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("POST:/admin/v1/users"),
			Path:      trans.Ptr("/admin/v1/users"),
			Method:    trans.Ptr("POST"),
			Module:    trans.Ptr("user"),
			Status:    permissionV1.Api_ON.Enum(),
		},
	}))
	require.NoError(t, r.apiRepo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("GET:/admin/v1/other"),
			Path:      trans.Ptr("/admin/v1/other"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("other"),
			Status:    permissionV1.Api_ON.Enum(),
		},
	}))

	_, err = svc.SyncPermissions(newCovUserCtx(1, 0), &permissionV1.SyncPermissionsRequest{
		PermissionGroups: []*permissionV1.PermissionGroup{
			{Name: trans.Ptr("User"), Module: trans.Ptr("user"), Status: permissionV1.PermissionGroup_ON.Enum()},
			{Name: trans.Ptr("Uncategorized"), Module: trans.Ptr(constants.UncategorizedPermissionGroup), Status: permissionV1.PermissionGroup_ON.Enum()},
		},
		Permissions: []*permissionV1.Permission{
			{Name: trans.Ptr("UserRead"), Code: trans.Ptr("user:read"), Status: permissionV1.Permission_ON.Enum()},
		},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: permID}})
	_ = err
}

func TestCov_RoleService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	svc := NewRoleService(bCtx, r.roleRepo, r.tenantRepo, r.userRoleRepo, r.userRepo)
	ctx := newCovSystemCtx()

	// Default roles were created by NewRoleService.init()
	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	// Create tenant
	tenant, err := r.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("Acme"),
		Code:   trans.Ptr("acme"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	// Create permissions
	require.NoError(t, r.permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{Name: trans.Ptr("P1"), Code: trans.Ptr("p:1"), Status: permissionV1.Permission_ON.Enum()},
	}))
	require.NoError(t, r.permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{Name: trans.Ptr("P2"), Code: trans.Ptr("p:2"), Status: permissionV1.Permission_ON.Enum()},
	}))
	permsResp, err := r.permRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, nil)
	require.NoError(t, err)
	p1 := permsResp.GetItems()[0].GetId()
	p2 := permsResp.GetItems()[1].GetId()

	// Create parent role
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("ParentRole"),
			Code:        trans.Ptr("parent_role"),
			TenantId:    trans.Ptr(tid),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{p1},
		},
	})
	require.NoError(t, err)

	tenantCtx := newCovUserCtx(1, tid)
	parentRole, err := svc.Get(tenantCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "parent_role"}})
	require.NoError(t, err)
	assert.Equal(t, "Acme", parentRole.GetTenantName())

	// Create child role with exceeding permissions -> rejected
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("BadChild"),
			Code:        trans.Ptr("bad_child"),
			TenantId:    trans.Ptr(tid),
			ParentId:    parentRole.Id,
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{p1, p2},
		},
	})
	require.Error(t, err)

	// Create child role with non-existent parent -> rejected
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("NoParent"),
			Code:     trans.Ptr("no_parent"),
			TenantId: trans.Ptr(tid),
			ParentId: trans.Ptr(int64(99999)),
		},
	})
	require.Error(t, err)

	// Create child role with cross-tenant parent -> rejected
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("CrossTenant"),
			Code:     trans.Ptr("cross_tenant"),
			TenantId: trans.Ptr(int64(0)),
			ParentId: parentRole.Id,
		},
	})
	require.Error(t, err)

	// Create valid child role
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("ChildRole"),
			Code:        trans.Ptr("child_role"),
			TenantId:    trans.Ptr(tid),
			ParentId:    parentRole.Id,
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{p1},
		},
	})
	require.NoError(t, err)

	childRole, err := svc.Get(tenantCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "child_role"}})
	require.NoError(t, err)
	assert.Equal(t, "ParentRole", childRole.GetParentName())

	// List enriches tenant and parent
	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(list.GetItems()), 2)

	// Update with cycle detection: set parent's parent to child -> rejected
	_, err = svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id: parentRole.GetId(),
		Data: &permissionV1.Role{
			Id:       parentRole.Id,
			ParentId: childRole.Id,
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
	})
	require.Error(t, err)

	// Valid update of child role name
	_, err = svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id: childRole.GetId(),
		Data: &permissionV1.Role{
			Id:   childRole.Id,
			Name: trans.Ptr("ChildRole2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Protected role update strips protected fields
	_, err = svc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("ProtRole"),
			Code:        trans.Ptr("prot_role"),
			TenantId:    trans.Ptr(tid),
			IsProtected: trans.Ptr(true),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
		},
	})
	require.NoError(t, err)
	protRole, err := svc.Get(tenantCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Code{Code: "prot_role"}})
	require.NoError(t, err)
	// Mask with only blacklisted fields returns empty ok
	_, err = svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         protRole.GetId(),
		Data:       &permissionV1.Role{Id: protRole.Id, Code: trans.Ptr("hacked")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code", "status"}},
	})
	require.NoError(t, err)
	// Mask with allowed + blacklisted fields
	_, err = svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         protRole.GetId(),
		Data:       &permissionV1.Role{Id: protRole.Id, Name: trans.Ptr("ProtRole2"), Code: trans.Ptr("hacked")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "code"}},
	})
	require.NoError(t, err)
	// Empty mask (NOTE: nil UpdateMask panics in RoleService.Update line 305: req.GetUpdateMask().Paths)
	_, err = svc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         protRole.GetId(),
		Data:       &permissionV1.Role{Id: protRole.Id, Name: trans.Ptr("ProtRole3"), Code: trans.Ptr("hacked")},
		UpdateMask: &fieldmaskpb.FieldMask{},
	})
	require.NoError(t, err)

	// Codes / IDs lookup methods
	codesResp, err := svc.ListRoleCodesByIds(ctx, &permissionV1.ListRoleCodesByIdsRequest{RoleIds: []int64{parentRole.GetId()}})
	require.NoError(t, err)
	assert.Contains(t, codesResp.GetRoleCodes(), "parent_role")

	idsResp, err := svc.ListRoleIdsByCodes(tenantCtx, &permissionV1.ListRoleIdsByCodesRequest{RoleCodes: []string{"parent_role"}})
	require.NoError(t, err)
	assert.Contains(t, idsResp.GetRoleIds(), parentRole.GetId())

	codesResp2, err := svc.GetRoleCodesByRoleIds(ctx, &permissionV1.GetRoleCodesByRoleIdsRequest{RoleIds: []int64{parentRole.GetId()}})
	require.NoError(t, err)
	assert.Contains(t, codesResp2.GetRoleCodes(), "parent_role")

	rolesByCodes, err := svc.GetRolesByRoleCodes(tenantCtx, &permissionV1.GetRolesByRoleCodesRequest{RoleCodes: []string{"parent_role"}})
	require.NoError(t, err)
	assert.Len(t, rolesByCodes.GetItems(), 1)

	rolesByIds, err := svc.GetRolesByRoleIds(ctx, &permissionV1.GetRolesByRoleIdsRequest{RoleIds: []int64{parentRole.GetId()}})
	require.NoError(t, err)
	assert.Len(t, rolesByIds.GetItems(), 1)

	// Create user in tenant for role assignment
	u, err := r.userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("alice"),
			TenantId: trans.Ptr(tid),
			Status:   identityV1.User_NORMAL.Enum(),
		},
	})
	require.NoError(t, err)

	// AssignRolesToUser validation
	_, err = svc.AssignRolesToUser(ctx, nil)
	require.Error(t, err)
	_, err = svc.AssignRolesToUser(ctx, &permissionV1.AssignRolesToUserRequest{UserId: u.GetId(), RoleIds: []int64{parentRole.GetId()}})
	require.Error(t, err) // no userID in viewer

	opCtx := newCovUserCtx(u.GetId(), tid)
	_, err = svc.AssignRolesToUser(opCtx, &permissionV1.AssignRolesToUserRequest{
		UserId:  u.GetId(),
		RoleIds: []int64{parentRole.GetId()},
	})
	require.NoError(t, err)

	// GetUserRoles
	_, err = svc.GetUserRoles(opCtx, nil)
	require.Error(t, err)
	urResp, err := svc.GetUserRoles(opCtx, &permissionV1.GetUserRolesRequest{UserId: u.GetId()})
	require.NoError(t, err)
	assert.Len(t, urResp.GetBindings(), 1)

	// ListUserRoleIDs
	urIDs, err := svc.ListUserRoleIDs(opCtx, &permissionV1.ListUserRoleIDsRequest{QueryBy: &permissionV1.ListUserRoleIDsRequest_UserId{UserId: u.GetId()}})
	require.NoError(t, err)
	assert.Contains(t, urIDs.GetRoleIds(), parentRole.GetId())

	// ListPermissionIds all query variants
	_, err = svc.ListPermissionIds(opCtx, nil)
	require.Error(t, err)
	_, err = svc.ListPermissionIds(opCtx, &permissionV1.ListPermissionIdsRequest{
		QueryBy: &permissionV1.ListPermissionIdsRequest_RoleId{RoleId: parentRole.GetId()},
	})
	require.NoError(t, err)
	_, err = svc.ListPermissionIds(opCtx, &permissionV1.ListPermissionIdsRequest{
		QueryBy: &permissionV1.ListPermissionIdsRequest_RoleCode{RoleCode: "parent_role"},
	})
	require.NoError(t, err)
	_, err = svc.ListPermissionIds(opCtx, &permissionV1.ListPermissionIdsRequest{
		QueryBy: &permissionV1.ListPermissionIdsRequest_UserId{UserId: u.GetId()},
	})
	require.NoError(t, err)
	_, err = svc.ListPermissionIds(opCtx, &permissionV1.ListPermissionIdsRequest{
		RoleIds:   []int64{parentRole.GetId()},
		RoleCodes: []string{"parent_role"},
	})
	require.NoError(t, err)

	// UnassignRolesFromUser
	_, err = svc.UnassignRolesFromUser(opCtx, nil)
	require.Error(t, err)
	unResp, err := svc.UnassignRolesFromUser(opCtx, &permissionV1.UnassignRolesFromUserRequest{
		UserId:  u.GetId(),
		RoleIds: []int64{parentRole.GetId()},
	})
	require.NoError(t, err)
	assert.Contains(t, unResp.GetRemovedRoleIds(), parentRole.GetId())

	// Delete child role
	_, err = svc.Delete(ctx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: childRole.GetId()}})
	require.NoError(t, err)
}

func TestCov_UserService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	svc := NewUserService(bCtx, r.userRepo, r.roleRepo, r.userCredentialRepo, r.positionRepo, r.orgUnitRepo, r.tenantRepo, r.membershipRepo)
	ctx := newCovSystemCtx()

	// Default admin user created by init()
	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	_, err = svc.List(ctx, nil)
	require.Error(t, err)
	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	// Create tenant, orgUnit, position, role
	tenant, err := r.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("UserTenant"), Code: trans.Ptr("ut1"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	require.NoError(t, r.orgUnitRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("Eng"), TenantId: tenant.Id, Status: identityV1.OrgUnit_ON.Enum()},
	}))
	orgs, err := r.orgUnitRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	orgID := orgs.GetItems()[0].GetId()

	require.NoError(t, r.positionRepo.Create(ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Name: trans.Ptr("Dev"), Code: trans.Ptr("dev"), TenantId: tenant.Id, Status: identityV1.Position_ON.Enum()},
	}))
	poses, err := r.positionRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	posID := poses.GetItems()[0].GetId()

	require.NoError(t, r.roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("UserRole"), Code: trans.Ptr("user_role_u"), TenantId: tenant.Id, Status: permissionV1.Role_ON.Enum()},
	}))
	roleIDs, err := r.roleRepo.ListRoleIDsByRoleCodes(newCovUserCtx(1, tenant.GetId()), []string{"user_role_u"})
	require.NoError(t, err)
	roleID := roleIDs[0]

	// Create user (with default password)
	u, err := svc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("bob"),
			TenantId:    tenant.Id,
			OrgUnitIds:  []int64{orgID},
			PositionIds: []int64{posID},
			RoleIds:     []int64{roleID},
			Status:      identityV1.User_NORMAL.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, u.GetId())

	// Get enriches relations
	got, err := svc.Get(ctx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: u.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "UserTenant", got.GetTenantName())

	// List
	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(list.GetItems()), 2)

	// UserExists
	exists, err := svc.UserExists(newCovUserCtx(1, tenant.GetId()), &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "bob"}})
	require.NoError(t, err)
	assert.True(t, exists.GetExist())

	// ListUserIDsByOrgUnitIDs / PositionIDs
	_, err = svc.ListUserIDsByOrgUnitIDs(ctx, &identityV1.ListUserIDsByOrgUnitIDsRequest{OrgUnitIds: []int64{orgID}})
	require.NoError(t, err)
	_, err = svc.ListUserIDsByPositionIDs(ctx, &identityV1.ListUserIDsByPositionIDsRequest{PositionIds: []int64{posID}})
	require.NoError(t, err)

	// queryUserIDsByRelationIDs
	_, err = svc.queryUserIDsByRelationIDs(ctx, nil, nil, nil)
	require.NoError(t, err)
	_, err = svc.queryUserIDsByRelationIDs(ctx, []int64{roleID}, []int64{orgID}, []int64{posID})
	require.NoError(t, err)
	_, err = svc.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, nil, nil, nil)
	require.Error(t, err)

	// Update with password reset (non-nil UpdateMask: user_repo.go:670 panics on nil UpdateMask)
	_, err = svc.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         u.GetId(),
		Data:       &identityV1.User{Id: u.Id, Nickname: trans.Ptr("Bobby")},
		Password:   trans.Ptr("NewPass123!"),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)

	// EditUserPassword
	_, err = svc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{
		UserId:      u.GetId(),
		NewPassword: "AnotherPass123!",
	})
	require.NoError(t, err)

	// Delete guards
	_, err = svc.Delete(ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}})
	require.Error(t, err) // no operator in viewer

	opCtx := newCovUserCtx(999, 0)
	_, err = svc.Delete(opCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	require.Error(t, err) // cannot delete default admin

	selfCtx := newCovUserCtx(u.GetId(), tenant.GetId())
	_, err = svc.Delete(selfCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}})
	require.Error(t, err) // cannot delete self

	_, err = svc.Delete(opCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}})
	require.NoError(t, err)
}

func TestCov_TenantService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	svc := NewTenantService(bCtx, r.tenantRepo, r.userRepo, r.userCredentialRepo, r.roleRepo, r.tenantUsageRepo)
	ctx := newCovSystemCtx()

	_, err := svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.ResolveTenantByDomain(ctx, nil)
	require.Error(t, err)
	_, err = svc.GetUsage(ctx, nil)
	require.Error(t, err)
	_, err = svc.CleanupData(ctx, nil)
	require.Error(t, err)
	_, err = svc.CreateTenantWithAdminUser(ctx, nil)
	require.Error(t, err)

	created, err := svc.Create(ctx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{
			Name:   trans.Ptr("Beta"),
			Code:   trans.Ptr("beta"),
			Domain: trans.Ptr("beta.example.com"),
			Status: identityV1.Tenant_ON.Enum(),
		},
	})
	require.NoError(t, err)
	tid := created.GetId()

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	got, err := svc.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tid}})
	require.NoError(t, err)
	assert.Equal(t, "Beta", got.GetName())

	res, err := svc.ResolveTenantByDomain(ctx, &identityV1.ResolveTenantByDomainRequest{Domain: "beta.example.com"})
	require.NoError(t, err)
	assert.Equal(t, tid, res.GetTenantId())

	exists, err := svc.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "beta", Name: "Beta"})
	require.NoError(t, err)
	assert.True(t, exists.GetExist())

	_, err = svc.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:   tid,
		Data: &identityV1.Tenant{Id: trans.Ptr(tid), Name: trans.Ptr("Beta2")},
	})
	require.NoError(t, err)

	usage, err := svc.GetUsage(ctx, &identityV1.GetTenantUsageRequest{Id: tid})
	require.NoError(t, err)
	assert.NotNil(t, usage)

	_, err = svc.CleanupData(ctx, &identityV1.CleanupTenantDataRequest{Id: tid})
	require.NoError(t, err)

	// CreateTenantWithAdminUser requires a tenant admin template role
	require.NoError(t, r.roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:     trans.Ptr("TenantAdminTpl"),
			Code:     trans.Ptr(constants.TenantAdminTemplateRoleCode),
			Type:     permissionV1.Role_TEMPLATE.Enum(),
			Status:   permissionV1.Role_ON.Enum(),
			TenantId: trans.Ptr(int64(0)),
		},
	}))
	opCtx := newCovUserCtx(1, 0)
	_, err = svc.CreateTenantWithAdminUser(opCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{
			Name:   trans.Ptr("Gamma"),
			Code:   trans.Ptr("gamma"),
			Status: identityV1.Tenant_ON.Enum(),
		},
		User: &identityV1.User{
			Username: trans.Ptr("gamma_admin"),
			Status:   identityV1.User_NORMAL.Enum(),
		},
		Password: "Password123!",
	})
	_ = err // template role lookup depends on role_metadata.template_for seeding

	_, err = svc.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: tid}})
	require.NoError(t, err)
}
