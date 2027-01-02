package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-oa/api/gen/go/dict/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func TestCov_MiscCrudServices_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	sysCtx := newCovSystemCtx()

	// Create tenant & user for FK-bearing records
	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("CrudT"), Code: trans.Ptr("crudt"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	u, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("crud_u"), TenantId: tenant.Id, Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)

	// ---- UserCredentialService ----
	credSvc := NewUserCredentialService(bCtx, r.userCredentialRepo)
	_, err = credSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = credSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = credSvc.Create(sysCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         u.Id,
			TenantId:       tenant.Id,
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("crud_u"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("Pass123!"),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)
	credList, err := credSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, credList.GetItems(), 1)
	credID := credList.GetItems()[0].GetId()
	_, err = credSvc.Get(sysCtx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: credID}})
	require.NoError(t, err)
	_, err = credSvc.GetByIdentifier(sysCtx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "crud_u",
	})
	require.NoError(t, err)
	_, err = credSvc.Update(sysCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id:   credID,
		Data: &authenticationV1.UserCredential{Id: credID, Status: authenticationV1.UserCredential_ENABLED.Enum()},
	})
	require.NoError(t, err)
	_, err = credSvc.ResetCredential(sysCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "crud_u",
		NewCredential: "NewPass123!",
	})
	require.NoError(t, err)
	_, err = credSvc.VerifyCredential(newCovUserCtx(u.GetId(), tenant.GetId()), &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "crud_u",
		Credential:   "NewPass123!",
	})
	_ = err
	_, err = credSvc.ChangeCredential(newCovUserCtx(u.GetId(), tenant.GetId()), &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "crud_u",
		OldCredential: "NewPass123!",
		NewCredential: "FinalPass123!",
	})
	_ = err
	_, err = credSvc.Delete(sysCtx, &authenticationV1.DeleteUserCredentialRequest{QueryBy: &authenticationV1.DeleteUserCredentialRequest_Id{Id: credID}})
	require.NoError(t, err)

	// ---- DictTypeService & DictEntryService ----
	deI18nRepo := data.NewDictEntryI18nRepo(bCtx, ec)
	deRepo := data.NewDictEntryRepo(bCtx, ec, deI18nRepo)
	dtRepo := data.NewDictTypeRepo(bCtx, ec, deRepo)
	dtSvc := NewDictTypeService(bCtx, dtRepo)
	deSvc := NewDictEntryService(bCtx, deRepo)

	_, err = dtSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = dtSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = dtSvc.Create(sysCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{TypeCode: trans.Ptr("status"), IsEnabled: trans.Ptr(true)},
	})
	_ = err
	dtCnt, err := dtSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_ = dtCnt
	dtList, err := dtSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var dtID int64
	if len(dtList.GetItems()) > 0 {
		dtID = dtList.GetItems()[0].GetId()
		_, _ = dtSvc.Get(sysCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: dtID}})
		_, _ = dtSvc.Update(sysCtx, &dictV1.UpdateDictTypeRequest{
			Id:   dtID,
			Data: &dictV1.DictType{Id: trans.Ptr(dtID), IsEnabled: trans.Ptr(true)},
		})
	}

	_, err = deSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = deSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, _ = deSvc.Create(sysCtx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{TypeId: trans.Ptr(dtID), EntryValue: trans.Ptr("1"), IsEnabled: trans.Ptr(true)},
	})
	_, err = deSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	deList, err := deSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	if len(deList.GetItems()) > 0 {
		deID := deList.GetItems()[0].GetId()
		_, _ = deSvc.Update(sysCtx, &dictV1.UpdateDictEntryRequest{
			Id:   deID,
			Data: &dictV1.DictEntry{Id: trans.Ptr(deID), EntryValue: trans.Ptr("2")},
		})
		_, _ = deSvc.Delete(sysCtx, &dictV1.DeleteDictEntryRequest{Ids: []int64{deID}})
	}
	_, _ = deSvc.ListByTypeCode(sysCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "status"})
	if dtID != 0 {
		_, _ = dtSvc.Delete(sysCtx, &dictV1.DeleteDictTypeRequest{Ids: []int64{dtID}})
	}

	// ---- LoginPolicyService ----
	lpRepo := data.NewLoginPolicyRepo(bCtx, ec)
	lpSvc := NewLoginPolicyService(bCtx, lpRepo)
	_, err = lpSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = lpSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = lpSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)

	// ---- InternalMessageCategoryService ----
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, ec)
	catSvc := NewInternalMessageCategoryService(bCtx, catRepo)
	_, err = catSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = catSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = catSvc.Create(sysCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("News"), Code: trans.Ptr("news"), IsEnabled: trans.Ptr(true)},
	})
	require.NoError(t, err)
	_, err = catSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	catList, err := catSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	catID := catList.GetItems()[0].GetId()
	_, err = catSvc.Get(sysCtx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: catID}})
	require.NoError(t, err)
	_, err = catSvc.Update(sysCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:   catID,
		Data: &internalMessageV1.InternalMessageCategory{Id: trans.Ptr(catID), Name: trans.Ptr("News2")},
	})
	require.NoError(t, err)
	_, err = catSvc.Delete(sysCtx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: catID}})
	require.NoError(t, err)

	// ---- PermissionGroupService ----
	pgSvc := NewPermissionGroupService(bCtx, r.permGroupRepo, r.permRepo)
	_, err = pgSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = pgSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = pgSvc.Create(sysCtx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("G1"), Module: trans.Ptr("g1"), Status: permissionV1.PermissionGroup_ON.Enum()},
	})
	require.NoError(t, err)
	_, err = pgSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.Error(t, err) // Unimplemented on PermissionGroupService
	pgList, err := pgSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	pgID := pgList.GetItems()[0].GetId()
	_, err = pgSvc.Get(sysCtx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)
	_, err = pgSvc.Update(sysCtx, &permissionV1.UpdatePermissionGroupRequest{
		Id:   pgID,
		Data: &permissionV1.PermissionGroup{Id: trans.Ptr(pgID), Name: trans.Ptr("G1-upd")},
	})
	require.NoError(t, err)
	_, err = pgSvc.Delete(sysCtx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: pgID}})
	require.NoError(t, err)

	// ---- Plan / PlanModule / PlanQuota ----
	planRepo := data.NewPlanRepo(bCtx, ec)
	pmRepo := data.NewPlanModuleRepo(bCtx, ec)
	pqRepo := data.NewPlanQuotaRepo(bCtx, ec)
	planSvc := NewPlanService(bCtx, planRepo)
	pmSvc := NewPlanModuleService(bCtx, pmRepo)
	pqSvc := NewPlanQuotaService(bCtx, pqRepo)

	_, err = planSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = planSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = planSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = planSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.Error(t, err) // Unimplemented on PlanService
	_, err = pmSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = pmSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = pmSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = pqSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = pqSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = pqSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
}
