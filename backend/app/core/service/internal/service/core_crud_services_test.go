package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	dictV1 "go-wind-oa/api/gen/go/dict/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	appViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestLanguageService_CRUDAndDefaults(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	repo := data.NewLanguageRepo(bCtx, ec)
	svc := NewLanguageService(bCtx, repo)
	ctx := appViewer.NewSystemViewerContext(context.Background())

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cnt.GetCount(), int64(7))

	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	_, err = svc.Create(ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{
			LanguageCode: trans.Ptr("nl-NL"),
			LanguageName: trans.Ptr("Dutch"),
			IsEnabled:    trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var id int64
	for _, item := range list.GetItems() {
		if item.GetLanguageCode() == "nl-NL" {
			id = item.GetId()
			break
		}
	}
	require.NotZero(t, id)

	got, err := svc.Get(ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Dutch", got.GetLanguageName())

	_, err = svc.Update(ctx, &dictV1.UpdateLanguageRequest{
		Id:   id,
		Data: &dictV1.Language{LanguageName: trans.Ptr("Nederlands")},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestFileService_CRUDAndImmutableFields(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	repo := data.NewFileRepo(bCtx, ec)
	svc := NewFileService(bCtx, repo, nil)
	ctx := appViewer.NewSystemViewerContext(context.Background())

	_, err := svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)

	created, err := svc.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			FileName:      trans.Ptr("doc.pdf"),
			BucketName:    trans.Ptr("evil-bucket"),
			FileDirectory: trans.Ptr("evil-dir"),
			SaveFileName:  trans.Ptr("evil.pdf"),
			LinkUrl:       trans.Ptr("https://evil.example"),
			TenantId:      trans.Ptr(int64(999)),
		},
	})
	require.NoError(t, err)
	assert.Empty(t, created.GetBucketName())
	assert.Empty(t, created.GetFileDirectory())
	assert.Empty(t, created.GetSaveFileName())
	assert.Empty(t, created.GetLinkUrl())

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	list, err := svc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	got, err := svc.Get(ctx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "doc.pdf", got.GetFileName())

	_, err = svc.Update(ctx, &storageV1.UpdateFileRequest{
		Id: created.GetId(),
		Data: &storageV1.File{
			FileName:   trans.Ptr("renamed.pdf"),
			BucketName: trans.Ptr("hacked"),
		},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: created.GetId()}})
	require.NoError(t, err)
}

func TestOrgUnitAndPositionServices_CRUD(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	orgRepo := data.NewOrgUnitRepo(bCtx, ec)
	posRepo := data.NewPositionRepo(bCtx, ec)
	orgSvc := NewOrgUnitService(bCtx, orgRepo, nil)
	posSvc := NewPositionService(bCtx, posRepo, orgRepo)
	ctx := appViewer.NewSystemViewerContext(context.Background())

	_, err := orgSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = posSvc.Create(ctx, nil)
	require.Error(t, err)

	_, err = orgSvc.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:   trans.Ptr("Engineering"),
			Status: identityV1.OrgUnit_ON.Enum(),
		},
	})
	require.NoError(t, err)

	orgCnt, err := orgSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), orgCnt.GetCount())

	orgList, err := orgSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, orgList.GetItems(), 1)
	orgID := orgList.GetItems()[0].GetId()

	gotOrg, err := orgSvc.Get(ctx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: orgID}})
	require.NoError(t, err)
	assert.Equal(t, "Engineering", gotOrg.GetName())

	_, err = orgSvc.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:   orgID,
		Data: &identityV1.OrgUnit{Name: trans.Ptr("R&D")},
	})
	require.NoError(t, err)

	_, err = posSvc.Create(ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{
			Name:      trans.Ptr("Engineer"),
			Code:      trans.Ptr("ENG"),
			OrgUnitId: trans.Ptr(orgID),
			Status:    identityV1.Position_ON.Enum(),
		},
	})
	require.NoError(t, err)

	posCnt, err := posSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), posCnt.GetCount())

	posList, err := posSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, posList.GetItems(), 1)
	assert.Equal(t, "R&D", posList.GetItems()[0].GetOrgUnitName())

	posID := posList.GetItems()[0].GetId()
	gotPos, err := posSvc.Get(ctx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: posID}})
	require.NoError(t, err)
	assert.Equal(t, "Engineer", gotPos.GetName())

	_, err = posSvc.Update(ctx, &identityV1.UpdatePositionRequest{
		Id:   posID,
		Data: &identityV1.Position{Name: trans.Ptr("Senior Engineer")},
	})
	require.NoError(t, err)

	_, err = posSvc.Delete(ctx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: posID}})
	require.NoError(t, err)
	_, err = orgSvc.Delete(ctx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: orgID}})
	require.NoError(t, err)
}

func TestDictAndPlanAndPolicyServices_CRUD(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	ctx := appViewer.NewSystemViewerContext(context.Background())

	// DictType + DictEntry (List/Count/nil guards)
	i18nRepo := data.NewDictEntryI18nRepo(bCtx, ec)
	deRepo := data.NewDictEntryRepo(bCtx, ec, i18nRepo)
	dtRepo := data.NewDictTypeRepo(bCtx, ec, deRepo)
	dtSvc := NewDictTypeService(bCtx, dtRepo)
	deSvc := NewDictEntryService(bCtx, deRepo)

	_, err := dtSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = deSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = deSvc.Update(ctx, nil)
	require.Error(t, err)

	dtCnt, err := dtSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(0), dtCnt.GetCount())
	dtList, err := dtSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, dtList.GetItems())

	deCnt, err := deSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(0), deCnt.GetCount())
	deList, err := deSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, deList.GetItems())
	_, err = deSvc.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "status"})
	require.NoError(t, err)

	// LoginPolicy (uses svc_cov_crud_test.go for full lifecycle with logger-backed bootstrap context)
	lpSvc := NewLoginPolicyService(bCtx, data.NewLoginPolicyRepo(bCtx, ec))
	_, err = lpSvc.Create(ctx, nil)
	require.Error(t, err)
	lpList, err := lpSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, lpList.GetItems())

	// Plan / PlanModule / PlanQuota
	planSvc := NewPlanService(bCtx, data.NewPlanRepo(bCtx, ec))
	pmSvc := NewPlanModuleService(bCtx, data.NewPlanModuleRepo(bCtx, ec))
	pqSvc := NewPlanQuotaService(bCtx, data.NewPlanQuotaRepo(bCtx, ec))

	_, err = planSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = planSvc.Create(ctx, &identityV1.CreatePlanRequest{
		Data: &identityV1.Plan{
			Name: trans.Ptr("Starter"),
		},
	})
	require.Error(t, err) // operator context missing
	planList, err := planSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, planList.GetItems())

	_, err = pmSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = pmSvc.Create(ctx, &identityV1.CreatePlanModuleRequest{
		Data: &identityV1.PlanModule{
			PlanId: trans.Ptr(int64(1)),
			Module: identityV1.Module_DASHBOARD.Enum(),
		},
	})
	require.Error(t, err)
	pmList, err := pmSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, pmList.GetItems())

	_, err = pqSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = pqSvc.Create(ctx, &identityV1.CreatePlanQuotaRequest{
		Data: &identityV1.PlanQuota{
			PlanId:     trans.Ptr(int64(1)),
			QuotaType:  identityV1.PlanQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(100)),
		},
	})
	require.Error(t, err)
	pqList, err := pqSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Empty(t, pqList.GetItems())
}

func TestApiPermissionGroupAndMessageCategoryServices_CRUD(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	ctx := appViewer.NewSystemViewerContext(context.Background())

	apiSvc := &ApiService{
		log:     log.NewHelper(log.DefaultLogger),
		apiRepo: data.NewApiRepo(bCtx, ec),
	}
	_, err := apiSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = apiSvc.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("GET /v1/ping"),
			Path:      trans.Ptr("/v1/ping"),
			Method:    trans.Ptr("GET"),
		},
	})
	require.NoError(t, err)
	apiCnt, err := apiSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), apiCnt.GetCount())
	apiList, err := apiSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	apiID := apiList.GetItems()[0].GetId()
	_, err = apiSvc.Get(ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: apiID}})
	require.NoError(t, err)
	_, err = apiSvc.Update(ctx, &permissionV1.UpdateApiRequest{Id: apiID, Data: &permissionV1.Api{Description: trans.Ptr("ping")}})
	require.NoError(t, err)
	_, err = apiSvc.Delete(ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: apiID}})
	require.NoError(t, err)

	permRepo := data.NewPermissionRepo(bCtx, ec, data.NewPermissionApiRepo(bCtx, ec), data.NewPermissionMenuRepo(bCtx, ec), data.NewRolePermissionRepo(bCtx, ec))
	pgSvc := NewPermissionGroupService(bCtx, data.NewPermissionGroupRepo(bCtx, ec), permRepo)
	_, err = pgSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = pgSvc.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:   trans.Ptr("Custom Group"),
			Module: trans.Ptr("oa"),
		},
	})
	require.NoError(t, err)
	pgList, err := pgSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, pgList.GetItems())
	pgID := pgList.GetItems()[len(pgList.GetItems())-1].GetId()
	_, err = pgSvc.Get(ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)
	_, err = pgSvc.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{Id: pgID, Data: &permissionV1.PermissionGroup{Name: trans.Ptr("Custom Group 2")}})
	require.NoError(t, err)
	_, err = pgSvc.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)

	mcSvc := NewInternalMessageCategoryService(bCtx, data.NewInternalMessageCategoryRepo(bCtx, ec))
	_, err = mcSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = mcSvc.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{
			Name: trans.Ptr("Notices"),
			Code: trans.Ptr("notices"),
		},
	})
	require.NoError(t, err)
	mcCnt, err := mcSvc.Count(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), mcCnt.GetCount())
	mcList, err := mcSvc.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	mcID := mcList.GetItems()[0].GetId()
	_, err = mcSvc.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: mcID}})
	require.NoError(t, err)
	_, err = mcSvc.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Id: mcID, Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Notices 2")}})
	require.NoError(t, err)
	_, err = mcSvc.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: mcID}})
	require.NoError(t, err)
}

func TestAuditLogServices_ListAndGet(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	ctx := appViewer.NewSystemViewerContext(context.Background())
	paging := &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}

	apiLog := NewApiAuditLogService(bCtx, data.NewApiAuditLogRepo(bCtx, ec), data.NewApiRepo(bCtx, ec))
	r1, err := apiLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r1.GetItems())
	_, err = apiLog.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: 999}})
	require.Error(t, err)

	daLog := NewDataAccessAuditLogService(bCtx, data.NewDataAccessAuditLogRepo(bCtx, ec))
	r2, err := daLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r2.GetItems())
	_, err = daLog.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: 999}})
	require.Error(t, err)

	loginLog := NewLoginAuditLogService(bCtx, data.NewLoginAuditLogRepo(bCtx, ec))
	r3, err := loginLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r3.GetItems())
	_, err = loginLog.Get(ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: 999}})
	require.Error(t, err)

	opLog := NewOperationAuditLogService(bCtx, data.NewOperationAuditLogRepo(bCtx, ec))
	r4, err := opLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r4.GetItems())
	_, err = opLog.Get(ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: 999}})
	require.Error(t, err)

	permLog := NewPermissionAuditLogService(bCtx, data.NewPermissionAuditLogRepo(bCtx, ec))
	r5, err := permLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r5.GetItems())
	_, err = permLog.Get(ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: 999}})
	require.Error(t, err)

	polLog := NewPolicyEvaluationLogService(bCtx, data.NewPolicyEvaluationLogRepo(bCtx, ec))
	r6, err := polLog.List(ctx, paging)
	require.NoError(t, err)
	assert.Empty(t, r6.GetItems())
	_, err = polLog.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: 999}})
	require.Error(t, err)
}
