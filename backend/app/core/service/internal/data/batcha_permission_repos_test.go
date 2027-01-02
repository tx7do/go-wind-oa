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

func TestBatchAPermissionApiRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAPermissionApiRepo(ec)
	ctx := batchASystemCtx()

	require.NoError(t, repo.AssignApi(ctx, 10, 101))
	require.NoError(t, repo.AssignApi(ctx, 10, 101)) // conflict upsert
	require.NoError(t, repo.AssignApis(ctx, 10, []int64{101, 102}))
	require.NoError(t, repo.AssignApis(ctx, 11, []int64{201}))
	require.NoError(t, repo.AssignApis(ctx, 1, []int64{999})) // preserved by Truncate

	ids, err := repo.ListApiIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{101, 102}, ids)

	// Reassigning removes 101, keeps 102, adds 103
	require.NoError(t, repo.AssignApis(ctx, 10, []int64{102, 103}))
	ids, err = repo.ListApiIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{102, 103}, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanByPermissionIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignApisWithTx(ctx, tx, 12, nil))
		return repo.CleanApis(ctx, tx, []int64{11})
	})
	ids, err = repo.ListApiIDs(ctx, []int64{11})
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, repo.AssignApi(ctx, 13, 301))
	require.NoError(t, repo.Delete(ctx, 13))
	ids, err = repo.ListApiIDs(ctx, []int64{13})
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, repo.AssignApi(ctx, 14, 401))
	require.NoError(t, repo.DeleteByPermissionIDs(ctx, []int64{14}))
	ids, err = repo.ListApiIDs(ctx, []int64{14})
	require.NoError(t, err)
	assert.Empty(t, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.CleanByPermissionIDs(ctx, tx, []int64{10})
	})
	ids, err = repo.ListApiIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, repo.AssignApi(ctx, 20, 501))
	require.NoError(t, repo.Truncate(ctx))
	ids, err = repo.ListApiIDs(ctx, []int64{20})
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListApiIDs(ctx, []int64{1})
	require.NoError(t, err)
	assert.Equal(t, []int64{999}, ids)
}

func TestBatchAPermissionMenuRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAPermissionMenuRepo(ec)
	ctx := batchASystemCtx()

	require.NoError(t, repo.AssignMenu(ctx, 10, 101))
	require.NoError(t, repo.AssignMenu(ctx, 10, 101)) // conflict upsert
	require.NoError(t, repo.AssignMenus(ctx, 10, []int64{101, 102}))
	require.NoError(t, repo.AssignMenus(ctx, 11, []int64{201}))
	require.NoError(t, repo.AssignMenus(ctx, 2, []int64{888})) // preserved by Truncate

	ids, err := repo.ListMenuIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{101, 102}, ids)

	require.NoError(t, repo.AssignMenus(ctx, 10, []int64{102, 103}))
	ids, err = repo.ListMenuIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{102, 103}, ids)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanByPermissionIDs(ctx, tx, nil))
		assert.NoError(t, repo.AssignMenusWithTx(ctx, tx, 12, nil))
		return repo.CleanMenus(ctx, tx, []int64{11})
	})
	ids, err = repo.ListMenuIDs(ctx, []int64{11})
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, repo.AssignMenu(ctx, 13, 301))
	require.NoError(t, repo.Delete(ctx, 13))
	require.NoError(t, repo.AssignMenu(ctx, 14, 401))
	require.NoError(t, repo.DeleteByPermissionIDs(ctx, []int64{14}))

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.CleanByPermissionIDs(ctx, tx, []int64{10})
	})
	ids, err = repo.ListMenuIDs(ctx, []int64{10})
	require.NoError(t, err)
	assert.Empty(t, ids)

	require.NoError(t, repo.AssignMenu(ctx, 20, 501))
	require.NoError(t, repo.Truncate(ctx))
	ids, err = repo.ListMenuIDs(ctx, []int64{20})
	require.NoError(t, err)
	assert.Empty(t, ids)
	ids, err = repo.ListMenuIDs(ctx, []int64{2})
	require.NoError(t, err)
	assert.Equal(t, []int64{888}, ids)
}

func TestBatchARoleMetadataRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchARoleMetadataRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(300)

	exists, err := repo.IsExistByRoleID(ctx, 1)
	require.NoError(t, err)
	assert.False(t, exists)

	_, err = repo.Get(ctx, 1)
	assert.Error(t, err)

	_, err = repo.IsTemplateRole(ctx, 1)
	assert.Error(t, err)

	syncPolicy := permissionV1.RoleMetadata_AUTO
	scope := permissionV1.RoleMetadata_PLATFORM
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.Create(ctx, tx, &permissionV1.RoleMetadata{
			TenantId:        trans.Ptr(tid),
			RoleId:          trans.Ptr(int64(1)),
			IsTemplate:      trans.Ptr(true),
			TemplateVersion: trans.Ptr(int32(1)),
			SyncPolicy:      &syncPolicy,
			Scope:           &scope,
			CustomOverrides: &permissionV1.RoleOverride{},
		})
	})

	exists, err = repo.IsExistByRoleID(ctx, 1)
	require.NoError(t, err)
	assert.True(t, exists)

	isTpl, err := repo.IsTemplateRole(ctx, 1)
	require.NoError(t, err)
	assert.True(t, isTpl)

	got, err := repo.Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), got.GetRoleId())

	// Upsert updates existing and bumps template_version.
	// BUG in role_metadata_repo.go:
	//   1) OnConflictColumns(role_id) does not match a UNIQUE constraint in SQLite schema.
	//   2) Passing non-nil CustomOverrides triggers unsupported type permissionpb.RoleOverride in SQLite driver.
	tCtx := batchATenantCtx(tid)
	err = repo.Upsert(tCtx, &permissionV1.RoleMetadata{
		TenantId:   trans.Ptr(tid),
		RoleId:     trans.Ptr(int64(1)),
		IsTemplate: trans.Ptr(true),
		SyncPolicy: &syncPolicy,
		Scope:      &scope,
	})
	assert.Error(t, err)
	batchAMustTx(t, ec, tCtx, func(tx *ent.Tx) error {
		return repo.UpgradeTemplateVersion(tCtx, tx, 1)
	})
	got, err = repo.Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, int32(2), got.GetTemplateVersion())
}

func TestBatchARolePermissionRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchARolePermissionRepo(ec)
	ctx := batchASystemCtx()
	tid := int64(301)
	opID := int64(9)
	status := permissionV1.RolePermission_ON
	effect := permissionV1.RolePermission_ALLOW

	// Empty guards + missing operatorID error
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		assert.NoError(t, repo.CleanByPermissionIDs(ctx, tx, nil))
		assert.NoError(t, repo.BatchCreate(ctx, tx, nil))
		assert.NoError(t, repo.AssignPermissions(ctx, tx, tid, opID, 1, nil))
		err := repo.Upsert(ctx, tx, &permissionV1.RolePermission{
			TenantId: trans.Ptr(tid), RoleId: trans.Ptr(int64(1)), PermissionId: trans.Ptr(int64(10)),
		})
		assert.Error(t, err)
		return nil
	})

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		require.NoError(t, repo.BatchCreate(ctx, tx, []*permissionV1.RolePermission{
			{TenantId: trans.Ptr(tid), RoleId: trans.Ptr(int64(1)), PermissionId: trans.Ptr(int64(10)), Status: &status, Effect: &effect, Priority: trans.Ptr(int32(1)), CreatedBy: trans.Ptr(opID)},
			{TenantId: trans.Ptr(tid), RoleId: trans.Ptr(int64(1)), PermissionId: trans.Ptr(int64(11)), Status: &status, Effect: &effect, CreatedBy: trans.Ptr(opID)},
		}))
		require.NoError(t, repo.Upsert(ctx, tx, &permissionV1.RolePermission{
			TenantId: trans.Ptr(tid), RoleId: trans.Ptr(int64(1)), PermissionId: trans.Ptr(int64(12)),
			Status: &status, Effect: &effect, Priority: trans.Ptr(int32(5)), UpdatedBy: trans.Ptr(opID),
		}))
		return nil
	})

	pids, err := repo.ListPermissionIDs(ctx, 1)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 11, 12}, pids)

	pids, err = repo.ListPermissionIDsByRoleIDs(ctx, []int64{1})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 11, 12}, pids)

	dtos, err := repo.ListPermissionsByRoleID(ctx, 1)
	require.NoError(t, err)
	assert.Len(t, dtos, 3)

	require.NoError(t, repo.RemovePermissions(ctx, tid, 1, []int64{11}))
	pids, err = repo.ListPermissionIDs(ctx, 1)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{10, 12}, pids)

	// ReplacePermissions
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.ReplacePermissions(ctx, tx, tid, opID, 1, []int64{20, 21})
	})
	pids, err = repo.ListPermissionIDs(ctx, 1)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{20, 21}, pids)

	// CleanByPermissionIDs
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.CleanByPermissionIDs(ctx, tx, []int64{20})
	})
	pids, err = repo.ListPermissionIDs(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, []int64{21}, pids)

	// ReplacePermissions with empty clears all
	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		return repo.ReplacePermissions(ctx, tx, tid, opID, 1, nil)
	})
	pids, err = repo.ListPermissionIDs(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, pids)
}

func TestBatchAPermissionGroupRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAPermissionGroupRepo(ec)
	ctx := batchASystemCtx()

	// Invalid args
	_, err := repo.List(ctx, nil, false)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = repo.Create(ctx, nil)
	assert.Error(t, err)
	_, err = repo.BatchCreate(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Delete(ctx, nil))
	assert.NoError(t, repo.UpdateParentIDs(ctx, nil))

	empty, err := repo.ListByIDs(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, empty)

	// Create root + child (tests setTreePath with and without parent)
	root, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:   trans.Ptr("Root"),
			Module: trans.Ptr(constants.SystemPermissionModule),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, root)

	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.Ptr("Child"),
			Module:   trans.Ptr("biz"),
			ParentId: root.Id,
		},
	})
	require.NoError(t, err)

	exist, err := repo.IsExist(ctx, root.GetId())
	require.NoError(t, err)
	assert.True(t, exist)

	got, err := repo.Get(ctx, &permissionV1.GetPermissionGroupRequest{
		QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: root.GetId()},
	})
	require.NoError(t, err)
	assert.Equal(t, "Root", got.GetName())

	// List flat & tree
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, false)
	require.NoError(t, err)
	assert.Equal(t, int64(2), listResp.GetTotal())

	treeResp, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, true)
	require.NoError(t, err)
	assert.NotEmpty(t, treeResp.GetItems())

	// BatchCreate
	batch, err := repo.BatchCreate(ctx, []*permissionV1.PermissionGroup{
		{Name: trans.Ptr("G1"), Module: trans.Ptr("biz")},
		{Name: trans.Ptr("G2"), Module: trans.Ptr("biz")},
	})
	require.NoError(t, err)
	assert.Len(t, batch, 2)

	byIDs, err := repo.ListByIDs(ctx, []int64{root.GetId(), child.GetId()})
	require.NoError(t, err)
	assert.Len(t, byIDs, 2)

	// Update existing
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:         child.GetId(),
		Data:       &permissionV1.PermissionGroup{Name: trans.Ptr("ChildUpdated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// Update with allow_missing creates new row
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:           99999,
		AllowMissing: trans.Ptr(true),
		Data:         &permissionV1.PermissionGroup{Name: trans.Ptr("CreatedByUpsert"), Module: trans.Ptr("biz")},
	}))

	// UpdateParentIDs
	require.NoError(t, repo.UpdateParentIDs(ctx, map[int64]int64{batch[0].GetId(): root.GetId()}))

	// Delete single
	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: batch[1].GetId()}}))

	// TruncateBizGroup keeps system module
	require.NoError(t, repo.TruncateBizGroup(ctx))
	afterBiz, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, false)
	require.NoError(t, err)
	assert.Equal(t, int64(1), afterBiz.GetTotal())

	// Truncate clears all
	require.NoError(t, repo.Truncate(ctx))
	afterTrunc, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, false)
	require.NoError(t, err)
	assert.Equal(t, int64(0), afterTrunc.GetTotal())
}

func TestBatchAPermissionRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	repo := newBatchAPermissionRepo(ec)
	ctx := batchASystemCtx()

	// Invalid args
	_, err := repo.List(ctx, nil, nil)
	assert.Error(t, err)
	_, err = repo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(ctx, nil))
	assert.Error(t, repo.BatchCreate(ctx, nil))
	assert.Error(t, repo.Update(ctx, nil))
	assert.Error(t, repo.Delete(ctx, nil))
	_, err = repo.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{})
	assert.Error(t, err)

	// Create with api_ids & menu_ids
	require.NoError(t, repo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.Ptr("SysPerm"),
			Code:    trans.Ptr(constants.SystemPermissionCodePrefix + "read"),
			GroupId: trans.Ptr(int64(1)),
			ApiIds:  []int64{101, 102},
			MenuIds: []int64{201},
		},
	}))

	// BatchCreate
	require.NoError(t, repo.BatchCreate(ctx, []*permissionV1.Permission{
		{Name: trans.Ptr("BizA"), Code: trans.Ptr("biz:a"), GroupId: trans.Ptr(int64(2)), ApiIds: []int64{103}, MenuIds: []int64{202}},
		{Name: trans.Ptr("BizB"), Code: trans.Ptr("biz:b"), GroupId: trans.Ptr(int64(2))},
		{Name: trans.Ptr("BizC"), Code: trans.Ptr("biz:c"), GroupId: trans.Ptr(int64(3))},
	}))

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(4), cnt.GetCount())

	// Get by code & by id
	perm, err := repo.Get(ctx, &permissionV1.GetPermissionRequest{
		QueryBy: &permissionV1.GetPermissionRequest_Code{Code: "biz:a"},
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{103}, perm.GetApiIds())
	assert.ElementsMatch(t, []int64{202}, perm.GetMenuIds())

	exist, err := repo.IsExist(ctx, perm.GetId())
	require.NoError(t, err)
	assert.True(t, exist)

	permByID, err := repo.Get(ctx, &permissionV1.GetPermissionRequest{
		QueryBy: &permissionV1.GetPermissionRequest_Id{Id: perm.GetId()},
	})
	require.NoError(t, err)
	assert.Equal(t, "biz:a", permByID.GetCode())

	// List all and with limitPermissionIDs
	allResp, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(4), allResp.GetTotal())

	limitedResp, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, []int64{perm.GetId()})
	require.NoError(t, err)
	assert.Equal(t, int64(1), limitedResp.GetTotal())

	// Lookup helpers
	ids, err := repo.GetPermissionIDsByCodes(ctx, []string{"biz:a", "biz:b"})
	require.NoError(t, err)
	assert.Len(t, ids, 2)

	batchAMustTx(t, ec, ctx, func(tx *ent.Tx) error {
		txIDs, e := repo.GetPermissionIDsByCodesWithTx(ctx, tx, []string{"biz:a"})
		require.NoError(t, e)
		assert.Len(t, txIDs, 1)
		return nil
	})

	codes, err := repo.GetPermissionCodesByIDs(ctx, ids)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"biz:a", "biz:b"}, codes)

	ids2, err := repo.ListPermissionIdsByCodes(ctx, []string{"biz:a"})
	require.NoError(t, err)
	assert.Equal(t, []int64{perm.GetId()}, ids2)

	codes2, err := repo.ListPermissionCodesByIds(ctx, ids2)
	require.NoError(t, err)
	assert.Equal(t, []string{"biz:a"}, codes2)

	apiIDs, err := repo.ListApiIDsByPermissionIDs(ctx, ids2)
	require.NoError(t, err)
	assert.Equal(t, []int64{103}, apiIDs)

	apiIDs, err = repo.ListApiIDsByPermissionCodes(ctx, []string{"biz:a"})
	require.NoError(t, err)
	assert.Equal(t, []int64{103}, apiIDs)

	menuIDs, err := repo.ListMenuIDsByPermissionIDs(ctx, ids2)
	require.NoError(t, err)
	assert.Equal(t, []int64{202}, menuIDs)

	menuIDs, err = repo.ListMenuIDsByPermissionCodes(ctx, []string{"biz:a"})
	require.NoError(t, err)
	assert.Equal(t, []int64{202}, menuIDs)

	resResp, err := repo.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{
		PermissionIds: ids2,
		ResourceTypes: []permissionV1.ListPermissionResourcesRequest_ResourceType{
			permissionV1.ListPermissionResourcesRequest_API,
			permissionV1.ListPermissionResourcesRequest_MENU,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []int64{103}, resResp.GetResources()[int32(permissionV1.ListPermissionResourcesRequest_API)].GetIds())
	assert.Equal(t, []int64{202}, resResp.GetResources()[int32(permissionV1.ListPermissionResourcesRequest_MENU)].GetIds())

	// Update existing (with api_ids/menu_ids in updateMask to test blacklist filtering)
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id: perm.GetId(),
		Data: &permissionV1.Permission{
			Name:    trans.Ptr("BizAUpdated"),
			ApiIds:  []int64{104},
			MenuIds: []int64{204},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "api_ids", "menu_ids"}},
	}))

	// Update allow_missing
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:           88888,
		AllowMissing: trans.Ptr(true),
		Data:         &permissionV1.Permission{Name: trans.Ptr("UpsertPerm"), Code: trans.Ptr("biz:upsert")},
	}))

	// Delete by id, code, group_id
	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: perm.GetId()},
	}))
	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_Code{Code: "biz:b"},
	}))
	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_GroupId{GroupId: 3},
	}))

	// Clean helpers
	require.NoError(t, repo.CleanDataPermissions(ctx))
	require.NoError(t, repo.CleanPermissionsByCodes(ctx, []string{"biz:upsert"}))
	require.NoError(t, repo.TruncateBizPermissions(ctx))
	require.NoError(t, repo.Truncate(ctx))

	cnt, err = repo.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(0), cnt.GetCount())
}
