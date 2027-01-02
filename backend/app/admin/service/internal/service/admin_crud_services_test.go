package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-oa/api/gen/go/dict/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
)

// --- Shared Stubs ---

type stubAdminApiClient struct {
	permissionV1.ApiServiceClient
	listResp  *permissionV1.ListApiResponse
	countResp *permissionV1.CountApiResponse
	err       error
}

func (s *stubAdminApiClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return s.listResp, s.err
}
func (s *stubAdminApiClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	if s.countResp != nil {
		return s.countResp, s.err
	}
	return &permissionV1.CountApiResponse{Count: 1}, s.err
}
func (s *stubAdminApiClient) Get(context.Context, *permissionV1.GetApiRequest, ...grpc.CallOption) (*permissionV1.Api, error) {
	return &permissionV1.Api{}, s.err
}
func (s *stubAdminApiClient) Create(context.Context, *permissionV1.CreateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminApiClient) Update(context.Context, *permissionV1.UpdateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminApiClient) Delete(context.Context, *permissionV1.DeleteApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminApiClient) SyncApis(context.Context, *permissionV1.SyncApisRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubRouteWalker struct {
	routes []http.RouteInfo
	err    error
}

func (w *stubRouteWalker) WalkRoute(fn http.WalkRouteFunc) error {
	if w.err != nil {
		return w.err
	}
	for _, r := range w.routes {
		if err := fn(r); err != nil {
			return err
		}
	}
	return nil
}

type stubAdminDictEntryClient struct {
	dictV1.DictEntryServiceClient
	err error
}

func (s *stubAdminDictEntryClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListDictEntryResponse, error) {
	return &dictV1.ListDictEntryResponse{}, s.err
}
func (s *stubAdminDictEntryClient) Create(context.Context, *dictV1.CreateDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminDictEntryClient) Update(context.Context, *dictV1.UpdateDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminDictEntryClient) Delete(context.Context, *dictV1.DeleteDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminDictEntryClient) ListByTypeCode(context.Context, *dictV1.ListDictEntryByTypeCodeRequest, ...grpc.CallOption) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	return &dictV1.ListDictEntryByTypeCodeResponse{}, s.err
}

type stubAdminDictTypeClient struct {
	dictV1.DictTypeServiceClient
	err error
}

func (s *stubAdminDictTypeClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListDictTypeResponse, error) {
	return &dictV1.ListDictTypeResponse{}, s.err
}
func (s *stubAdminDictTypeClient) Get(context.Context, *dictV1.GetDictTypeRequest, ...grpc.CallOption) (*dictV1.DictType, error) {
	return &dictV1.DictType{}, s.err
}
func (s *stubAdminDictTypeClient) Create(context.Context, *dictV1.CreateDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminDictTypeClient) Update(context.Context, *dictV1.UpdateDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminDictTypeClient) Delete(context.Context, *dictV1.DeleteDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminLanguageClient struct {
	dictV1.LanguageServiceClient
	err error
}

func (s *stubAdminLanguageClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListLanguageResponse, error) {
	return &dictV1.ListLanguageResponse{}, s.err
}
func (s *stubAdminLanguageClient) Get(context.Context, *dictV1.GetLanguageRequest, ...grpc.CallOption) (*dictV1.Language, error) {
	return &dictV1.Language{}, s.err
}
func (s *stubAdminLanguageClient) Create(context.Context, *dictV1.CreateLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminLanguageClient) Update(context.Context, *dictV1.UpdateLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminLanguageClient) Delete(context.Context, *dictV1.DeleteLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminMenuClient struct {
	permissionV1.MenuServiceClient
	listResp  *permissionV1.ListMenuResponse
	countResp *permissionV1.CountMenuResponse
	err       error
}

func (s *stubAdminMenuClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	if s.listResp != nil {
		return s.listResp, s.err
	}
	return &permissionV1.ListMenuResponse{}, s.err
}
func (s *stubAdminMenuClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountMenuResponse, error) {
	if s.countResp != nil {
		return s.countResp, s.err
	}
	return &permissionV1.CountMenuResponse{Count: 1}, s.err
}
func (s *stubAdminMenuClient) Get(context.Context, *permissionV1.GetMenuRequest, ...grpc.CallOption) (*permissionV1.Menu, error) {
	return &permissionV1.Menu{}, s.err
}
func (s *stubAdminMenuClient) Create(context.Context, *permissionV1.CreateMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminMenuClient) Update(context.Context, *permissionV1.UpdateMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminMenuClient) Delete(context.Context, *permissionV1.DeleteMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminMenuClient) SyncMenus(context.Context, *permissionV1.SyncMenusRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminOrgUnitClient struct {
	identityV1.OrgUnitServiceClient
	err error
}

func (s *stubAdminOrgUnitClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListOrgUnitResponse, error) {
	return &identityV1.ListOrgUnitResponse{}, s.err
}
func (s *stubAdminOrgUnitClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountOrgUnitResponse, error) {
	return &identityV1.CountOrgUnitResponse{}, s.err
}
func (s *stubAdminOrgUnitClient) Get(context.Context, *identityV1.GetOrgUnitRequest, ...grpc.CallOption) (*identityV1.OrgUnit, error) {
	return &identityV1.OrgUnit{}, s.err
}
func (s *stubAdminOrgUnitClient) Create(context.Context, *identityV1.CreateOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminOrgUnitClient) Update(context.Context, *identityV1.UpdateOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminOrgUnitClient) Delete(context.Context, *identityV1.DeleteOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPositionClient struct {
	identityV1.PositionServiceClient
	err error
}

func (s *stubAdminPositionClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPositionResponse, error) {
	return &identityV1.ListPositionResponse{}, s.err
}
func (s *stubAdminPositionClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountPositionResponse, error) {
	return &identityV1.CountPositionResponse{}, s.err
}
func (s *stubAdminPositionClient) Get(context.Context, *identityV1.GetPositionRequest, ...grpc.CallOption) (*identityV1.Position, error) {
	return &identityV1.Position{}, s.err
}
func (s *stubAdminPositionClient) Create(context.Context, *identityV1.CreatePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPositionClient) Update(context.Context, *identityV1.UpdatePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPositionClient) Delete(context.Context, *identityV1.DeletePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPermissionClient struct {
	permissionV1.PermissionServiceClient
	getResp   *permissionV1.Permission
	countResp *permissionV1.CountPermissionResponse
	err       error
}

func (s *stubAdminPermissionClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResponse, error) {
	return &permissionV1.ListPermissionResponse{}, s.err
}
func (s *stubAdminPermissionClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	if s.countResp != nil {
		return s.countResp, s.err
	}
	return &permissionV1.CountPermissionResponse{Count: 100}, s.err
}
func (s *stubAdminPermissionClient) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	if s.getResp != nil {
		return s.getResp, s.err
	}
	return &permissionV1.Permission{Id: trans.Ptr(int64(1))}, s.err
}
func (s *stubAdminPermissionClient) Create(context.Context, *permissionV1.CreatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPermissionClient) Update(context.Context, *permissionV1.UpdatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPermissionClient) Delete(context.Context, *permissionV1.DeletePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPermissionClient) SyncPermissions(context.Context, *permissionV1.SyncPermissionsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPermissionGroupClient struct {
	permissionV1.PermissionGroupServiceClient
	err error
}

func (s *stubAdminPermissionGroupClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionGroupResponse, error) {
	return &permissionV1.ListPermissionGroupResponse{}, s.err
}
func (s *stubAdminPermissionGroupClient) Get(context.Context, *permissionV1.GetPermissionGroupRequest, ...grpc.CallOption) (*permissionV1.PermissionGroup, error) {
	return &permissionV1.PermissionGroup{}, s.err
}
func (s *stubAdminPermissionGroupClient) Create(context.Context, *permissionV1.CreatePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPermissionGroupClient) Update(context.Context, *permissionV1.UpdatePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPermissionGroupClient) Delete(context.Context, *permissionV1.DeletePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPlanClient struct {
	identityV1.PlanServiceClient
	err error
}

func (s *stubAdminPlanClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanResponse, error) {
	return &identityV1.ListPlanResponse{}, s.err
}
func (s *stubAdminPlanClient) Get(context.Context, *identityV1.GetPlanRequest, ...grpc.CallOption) (*identityV1.Plan, error) {
	return &identityV1.Plan{}, s.err
}
func (s *stubAdminPlanClient) Create(context.Context, *identityV1.CreatePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanClient) Update(context.Context, *identityV1.UpdatePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanClient) Delete(context.Context, *identityV1.DeletePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPlanModuleClient struct {
	identityV1.PlanModuleServiceClient
	err error
}

func (s *stubAdminPlanModuleClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanModuleResponse, error) {
	return &identityV1.ListPlanModuleResponse{}, s.err
}
func (s *stubAdminPlanModuleClient) Get(context.Context, *identityV1.GetPlanModuleRequest, ...grpc.CallOption) (*identityV1.PlanModule, error) {
	return &identityV1.PlanModule{}, s.err
}
func (s *stubAdminPlanModuleClient) Create(context.Context, *identityV1.CreatePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanModuleClient) Update(context.Context, *identityV1.UpdatePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanModuleClient) Delete(context.Context, *identityV1.DeletePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminPlanQuotaClient struct {
	identityV1.PlanQuotaServiceClient
	err error
}

func (s *stubAdminPlanQuotaClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanQuotaResponse, error) {
	return &identityV1.ListPlanQuotaResponse{}, s.err
}
func (s *stubAdminPlanQuotaClient) Get(context.Context, *identityV1.GetPlanQuotaRequest, ...grpc.CallOption) (*identityV1.PlanQuota, error) {
	return &identityV1.PlanQuota{}, s.err
}
func (s *stubAdminPlanQuotaClient) Create(context.Context, *identityV1.CreatePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanQuotaClient) Update(context.Context, *identityV1.UpdatePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminPlanQuotaClient) Delete(context.Context, *identityV1.DeletePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminRoleClient struct {
	permissionV1.RoleServiceClient
	listResp          *permissionV1.ListRoleResponse
	getResp           *permissionV1.Role
	listPermIDsResp   *permissionV1.ListPermissionIdsResponse
	getUserRolesResp  *permissionV1.GetUserRolesResponse
	err               error
}

func (s *stubAdminRoleClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	if s.listResp != nil {
		return s.listResp, s.err
	}
	return &permissionV1.ListRoleResponse{}, s.err
}
func (s *stubAdminRoleClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountRoleResponse, error) {
	return &permissionV1.CountRoleResponse{}, s.err
}
func (s *stubAdminRoleClient) Get(context.Context, *permissionV1.GetRoleRequest, ...grpc.CallOption) (*permissionV1.Role, error) {
	if s.getResp != nil {
		return s.getResp, s.err
	}
	return &permissionV1.Role{}, s.err
}
func (s *stubAdminRoleClient) Create(context.Context, *permissionV1.CreateRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminRoleClient) Update(context.Context, *permissionV1.UpdateRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminRoleClient) Delete(context.Context, *permissionV1.DeleteRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminRoleClient) ListPermissionIds(context.Context, *permissionV1.ListPermissionIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	if s.listPermIDsResp != nil {
		return s.listPermIDsResp, s.err
	}
	return &permissionV1.ListPermissionIdsResponse{}, s.err
}
func (s *stubAdminRoleClient) AssignRolesToUser(context.Context, *permissionV1.AssignRolesToUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminRoleClient) UnassignRolesFromUser(context.Context, *permissionV1.UnassignRolesFromUserRequest, ...grpc.CallOption) (*permissionV1.UnassignRolesFromUserResponse, error) {
	return &permissionV1.UnassignRolesFromUserResponse{}, s.err
}
func (s *stubAdminRoleClient) GetUserRoles(context.Context, *permissionV1.GetUserRolesRequest, ...grpc.CallOption) (*permissionV1.GetUserRolesResponse, error) {
	if s.getUserRolesResp != nil {
		return s.getUserRolesResp, s.err
	}
	return &permissionV1.GetUserRolesResponse{}, s.err
}

type stubAdminTenantClient struct {
	identityV1.TenantServiceClient
	err error
}

func (s *stubAdminTenantClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListTenantResponse, error) {
	return &identityV1.ListTenantResponse{}, s.err
}
func (s *stubAdminTenantClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountTenantResponse, error) {
	return &identityV1.CountTenantResponse{}, s.err
}
func (s *stubAdminTenantClient) Get(context.Context, *identityV1.GetTenantRequest, ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, s.err
}
func (s *stubAdminTenantClient) Create(context.Context, *identityV1.CreateTenantRequest, ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{}, s.err
}
func (s *stubAdminTenantClient) Update(context.Context, *identityV1.UpdateTenantRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTenantClient) Delete(context.Context, *identityV1.DeleteTenantRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTenantClient) TenantExists(context.Context, *identityV1.TenantExistsRequest, ...grpc.CallOption) (*identityV1.TenantExistsResponse, error) {
	return &identityV1.TenantExistsResponse{}, s.err
}
func (s *stubAdminTenantClient) CreateTenantWithAdminUser(context.Context, *identityV1.CreateTenantWithAdminUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTenantClient) GetUsage(context.Context, *identityV1.GetTenantUsageRequest, ...grpc.CallOption) (*identityV1.TenantUsage, error) {
	return &identityV1.TenantUsage{}, s.err
}
func (s *stubAdminTenantClient) CleanupData(context.Context, *identityV1.CleanupTenantDataRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminUserClient struct {
	identityV1.UserServiceClient
	listResp      *identityV1.ListUserResponse
	getResp       *identityV1.User
	getErr        error
	lastUpdateReq *identityV1.UpdateUserRequest
	err           error
}

func (s *stubAdminUserClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	if s.listResp != nil {
		return s.listResp, s.err
	}
	return &identityV1.ListUserResponse{}, s.err
}
func (s *stubAdminUserClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountUserResponse, error) {
	return &identityV1.CountUserResponse{}, s.err
}
func (s *stubAdminUserClient) ListUserIDsByOrgUnitIDs(context.Context, *identityV1.ListUserIDsByOrgUnitIDsRequest, ...grpc.CallOption) (*identityV1.ListUserIDsResponse, error) {
	return &identityV1.ListUserIDsResponse{}, s.err
}
func (s *stubAdminUserClient) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.getResp != nil {
		return s.getResp, nil
	}
	return &identityV1.User{Id: trans.Ptr(int64(1)), Username: trans.Ptr("alice"), TenantId: trans.Ptr(int64(10))}, nil
}
func (s *stubAdminUserClient) Create(context.Context, *identityV1.CreateUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{}, s.err
}
func (s *stubAdminUserClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastUpdateReq = req
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminUserClient) Delete(context.Context, *identityV1.DeleteUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminUserClient) UserExists(context.Context, *identityV1.UserExistsRequest, ...grpc.CallOption) (*identityV1.UserExistsResponse, error) {
	return &identityV1.UserExistsResponse{}, s.err
}

type stubAdminUserCredentialClient struct {
	authenticationV1.UserCredentialServiceClient
	err error
}

func (s *stubAdminUserCredentialClient) ChangeCredential(context.Context, *authenticationV1.ChangeCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminUserCredentialClient) ResetCredential(context.Context, *authenticationV1.ResetCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

// --- Tests ---

func TestAdminApiService(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	svc := NewApiService(bctx, &stubAdminApiClient{})
	_, err := svc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = svc.Get(platCtx, &permissionV1.GetApiRequest{})
	require.NoError(t, err)
	_, err = svc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = svc.Create(tenantCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{}})
	require.Error(t, err)
	_, err = svc.Create(platCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{}})
	require.NoError(t, err)
	_, err = svc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = svc.Update(tenantCtx, &permissionV1.UpdateApiRequest{Data: &permissionV1.Api{}})
	require.Error(t, err)
	_, err = svc.Update(platCtx, &permissionV1.UpdateApiRequest{
		Id:         1,
		Data:       &permissionV1.Api{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}},
	})
	require.NoError(t, err)
	_, err = svc.Delete(tenantCtx, &permissionV1.DeleteApiRequest{})
	require.Error(t, err)
	_, err = svc.Delete(platCtx, &permissionV1.DeleteApiRequest{})
	require.NoError(t, err)
	_, err = svc.SyncApis(tenantCtx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.SyncApis(platCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// WalkRoute
	_, err = svc.GetWalkRouteData(platCtx, &emptypb.Empty{})
	require.Error(t, err)
	require.Error(t, svc.syncWithWalkRoute(platCtx))
	walker := &stubRouteWalker{routes: []http.RouteInfo{{Path: "/b", Method: "GET"}, {Path: "/a", Method: "POST"}, {Path: "/a", Method: "GET"}}}
	svc.RegisterRouteWalker(walker)
	resp, err := svc.GetWalkRouteData(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), resp.Total)
	require.NoError(t, svc.syncWithWalkRoute(platCtx))
	walker.err = errors.New("walk err")
	_, err = svc.GetWalkRouteData(platCtx, &emptypb.Empty{})
	require.Error(t, err)
	require.Error(t, svc.syncWithWalkRoute(platCtx))
}

func TestAdminDictAndLanguageServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	de := NewDictEntryService(bctx, &stubAdminDictEntryClient{})
	_, err := de.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = de.ListByTypeCode(platCtx, &dictV1.ListDictEntryByTypeCodeRequest{})
	require.NoError(t, err)
	_, err = de.Create(platCtx, nil)
	require.Error(t, err)
	_, err = de.Create(platCtx, &dictV1.CreateDictEntryRequest{Data: &dictV1.DictEntry{}})
	require.NoError(t, err)
	_, err = de.Update(platCtx, nil)
	require.Error(t, err)
	_, err = de.Update(platCtx, &dictV1.UpdateDictEntryRequest{
		Id:         1,
		Data:       &dictV1.DictEntry{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	})
	require.NoError(t, err)
	_, err = de.Delete(platCtx, &dictV1.DeleteDictEntryRequest{})
	require.NoError(t, err)

	dt := NewDictTypeService(bctx, &stubAdminDictTypeClient{})
	_, err = dt.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = dt.Get(platCtx, &dictV1.GetDictTypeRequest{})
	require.NoError(t, err)
	_, err = dt.Create(platCtx, nil)
	require.Error(t, err)
	_, err = dt.Create(platCtx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{}})
	require.NoError(t, err)
	_, err = dt.Update(platCtx, nil)
	require.Error(t, err)
	_, err = dt.Update(platCtx, &dictV1.UpdateDictTypeRequest{
		Id:         1,
		Data:       &dictV1.DictType{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = dt.Delete(platCtx, &dictV1.DeleteDictTypeRequest{})
	require.NoError(t, err)

	lg := NewLanguageService(bctx, &stubAdminLanguageClient{})
	_, err = lg.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lg.Get(platCtx, &dictV1.GetLanguageRequest{})
	require.NoError(t, err)
	_, err = lg.Create(platCtx, nil)
	require.Error(t, err)
	_, err = lg.Create(tenantCtx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
	require.Error(t, err)
	_, err = lg.Create(platCtx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
	require.NoError(t, err)
	_, err = lg.Update(platCtx, nil)
	require.Error(t, err)
	_, err = lg.Update(tenantCtx, &dictV1.UpdateLanguageRequest{Data: &dictV1.Language{}})
	require.Error(t, err)
	_, err = lg.Update(platCtx, &dictV1.UpdateLanguageRequest{
		Id:         1,
		Data:       &dictV1.Language{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = lg.Delete(tenantCtx, &dictV1.DeleteLanguageRequest{})
	require.Error(t, err)
	_, err = lg.Delete(platCtx, &dictV1.DeleteLanguageRequest{})
	require.NoError(t, err)
}

func TestAdminMenuPermissionAndGroupServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false, "t_role")

	mc := &stubAdminMenuClient{
		listResp: &permissionV1.ListMenuResponse{
			Items: []*permissionV1.Menu{
				{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Sys"), Path: trans.Ptr("/sys"), Type: trans.Ptr(permissionV1.Menu_CATALOG)},
				{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Users"), Path: trans.Ptr("users"), Type: trans.Ptr(permissionV1.Menu_MENU)},
			},
		},
	}
	menuSvc := NewMenuService(bctx, mc)
	_, err := menuSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = menuSvc.Get(platCtx, &permissionV1.GetMenuRequest{})
	require.NoError(t, err)
	_, err = menuSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = menuSvc.Create(tenantCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	require.Error(t, err)
	_, err = menuSvc.Create(platCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	require.NoError(t, err)
	_, err = menuSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = menuSvc.Update(tenantCtx, &permissionV1.UpdateMenuRequest{Data: &permissionV1.Menu{}})
	require.Error(t, err)
	_, err = menuSvc.Update(platCtx, &permissionV1.UpdateMenuRequest{
		Id:         1,
		Data:       &permissionV1.Menu{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = menuSvc.Delete(tenantCtx, &permissionV1.DeleteMenuRequest{})
	require.Error(t, err)
	_, err = menuSvc.Delete(platCtx, &permissionV1.DeleteMenuRequest{})
	require.NoError(t, err)
	_, err = menuSvc.SyncMenus(tenantCtx, &permissionV1.SyncMenusRequest{})
	require.Error(t, err)
	_, err = menuSvc.SyncMenus(platCtx, &permissionV1.SyncMenusRequest{})
	require.NoError(t, err)

	pc := &stubAdminPermissionClient{getResp: &permissionV1.Permission{Id: trans.Ptr(int64(1))}}
	pgc := &stubAdminPermissionGroupClient{}
	rc := &stubAdminRoleClient{listPermIDsResp: &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}}

	pgSvc := NewPermissionGroupService(bctx, pc, pgc)
	_, err = pgSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pgSvc.Get(platCtx, &permissionV1.GetPermissionGroupRequest{})
	require.NoError(t, err)
	_, err = pgSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = pgSvc.Create(tenantCtx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}})
	require.Error(t, err)
	_, err = pgSvc.Create(platCtx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}})
	require.NoError(t, err)
	_, err = pgSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = pgSvc.Update(tenantCtx, &permissionV1.UpdatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}})
	require.Error(t, err)
	_, err = pgSvc.Update(platCtx, &permissionV1.UpdatePermissionGroupRequest{
		Id:         1,
		Data:       &permissionV1.PermissionGroup{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = pgSvc.Delete(tenantCtx, &permissionV1.DeletePermissionGroupRequest{})
	require.Error(t, err)
	_, err = pgSvc.Delete(platCtx, &permissionV1.DeletePermissionGroupRequest{})
	require.NoError(t, err)

	permSvc := NewPermissionService(bctx, pc, pgc, rc, &stubAdminApiClient{}, mc)
	_, err = permSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = permSvc.List(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	rc.listPermIDsResp = &permissionV1.ListPermissionIdsResponse{}
	emptyList, err := permSvc.List(tenantCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(0), emptyList.Total)

	rc.listPermIDsResp = &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}
	_, err = permSvc.Get(platCtx, &permissionV1.GetPermissionRequest{})
	require.NoError(t, err)
	_, err = permSvc.Get(tenantCtx, &permissionV1.GetPermissionRequest{})
	require.NoError(t, err)
	rc.listPermIDsResp = &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{99}}
	_, err = permSvc.Get(tenantCtx, &permissionV1.GetPermissionRequest{})
	require.Error(t, err)

	_, err = permSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = permSvc.Create(tenantCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("app:x")}})
	require.Error(t, err)
	_, err = permSvc.Create(platCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("sys:access_backend")}})
	require.Error(t, err)
	_, err = permSvc.Create(platCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("custom:read")}})
	require.NoError(t, err)

	_, err = permSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = permSvc.Update(tenantCtx, &permissionV1.UpdatePermissionRequest{Data: &permissionV1.Permission{}})
	require.Error(t, err)
	_, err = permSvc.Update(platCtx, &permissionV1.UpdatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("sys:access_backend")}})
	require.Error(t, err)
	_, err = permSvc.Update(platCtx, &permissionV1.UpdatePermissionRequest{
		Id:         1,
		Data:       &permissionV1.Permission{Code: trans.Ptr("custom:write")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	_, err = permSvc.Delete(tenantCtx, &permissionV1.DeletePermissionRequest{})
	require.Error(t, err)
	_, err = permSvc.Delete(platCtx, &permissionV1.DeletePermissionRequest{})
	require.NoError(t, err)

	_, err = permSvc.SyncPermissions(tenantCtx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = permSvc.SyncPermissions(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
}

func TestAdminOrgUnitPositionAndPlanServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	ou := NewOrgUnitService(bctx, &stubAdminOrgUnitClient{}, &stubAdminUserClient{})
	_, err := ou.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ou.Count(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ou.Get(platCtx, &identityV1.GetOrgUnitRequest{})
	require.NoError(t, err)
	_, err = ou.Create(platCtx, nil)
	require.Error(t, err)
	_, err = ou.Create(platCtx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{}})
	require.NoError(t, err)
	_, err = ou.Update(platCtx, nil)
	require.Error(t, err)
	_, err = ou.Update(platCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         1,
		Data:       &identityV1.OrgUnit{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = ou.Delete(platCtx, &identityV1.DeleteOrgUnitRequest{})
	require.NoError(t, err)

	pos := NewPositionService(bctx, &stubAdminPositionClient{}, &stubAdminOrgUnitClient{})
	_, err = pos.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pos.Count(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pos.Get(platCtx, &identityV1.GetPositionRequest{})
	require.NoError(t, err)
	_, err = pos.Create(platCtx, nil)
	require.Error(t, err)
	_, err = pos.Create(platCtx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{}})
	require.NoError(t, err)
	_, err = pos.Update(platCtx, nil)
	require.Error(t, err)
	_, err = pos.Update(platCtx, &identityV1.UpdatePositionRequest{
		Id:         1,
		Data:       &identityV1.Position{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = pos.Delete(platCtx, &identityV1.DeletePositionRequest{})
	require.NoError(t, err)

	plan := NewPlanService(bctx, &stubAdminPlanClient{})
	_, err = plan.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = plan.Get(platCtx, &identityV1.GetPlanRequest{})
	require.NoError(t, err)
	_, err = plan.Create(platCtx, nil)
	require.Error(t, err)
	_, err = plan.Create(tenantCtx, &identityV1.CreatePlanRequest{Data: &identityV1.Plan{}})
	require.Error(t, err)
	_, err = plan.Create(platCtx, &identityV1.CreatePlanRequest{Data: &identityV1.Plan{}})
	require.NoError(t, err)
	_, err = plan.Update(platCtx, nil)
	require.Error(t, err)
	_, err = plan.Update(tenantCtx, &identityV1.UpdatePlanRequest{Data: &identityV1.Plan{}})
	require.Error(t, err)
	_, err = plan.Update(platCtx, &identityV1.UpdatePlanRequest{Id: 1, Data: &identityV1.Plan{}})
	require.NoError(t, err)
	_, err = plan.Delete(tenantCtx, &identityV1.DeletePlanRequest{})
	require.Error(t, err)
	_, err = plan.Delete(platCtx, &identityV1.DeletePlanRequest{})
	require.NoError(t, err)

	pm := NewPlanModuleService(bctx, &stubAdminPlanModuleClient{})
	_, err = pm.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pm.Get(platCtx, &identityV1.GetPlanModuleRequest{})
	require.NoError(t, err)
	_, err = pm.Create(platCtx, nil)
	require.Error(t, err)
	_, err = pm.Create(tenantCtx, &identityV1.CreatePlanModuleRequest{Data: &identityV1.PlanModule{}})
	require.Error(t, err)
	_, err = pm.Create(platCtx, &identityV1.CreatePlanModuleRequest{Data: &identityV1.PlanModule{}})
	require.NoError(t, err)
	_, err = pm.Update(platCtx, nil)
	require.Error(t, err)
	_, err = pm.Update(tenantCtx, &identityV1.UpdatePlanModuleRequest{Data: &identityV1.PlanModule{}})
	require.Error(t, err)
	_, err = pm.Update(platCtx, &identityV1.UpdatePlanModuleRequest{Id: 1, Data: &identityV1.PlanModule{}})
	require.NoError(t, err)
	_, err = pm.Delete(tenantCtx, &identityV1.DeletePlanModuleRequest{})
	require.Error(t, err)
	_, err = pm.Delete(platCtx, &identityV1.DeletePlanModuleRequest{})
	require.NoError(t, err)

	pq := NewPlanQuotaService(bctx, &stubAdminPlanQuotaClient{})
	_, err = pq.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pq.Get(platCtx, &identityV1.GetPlanQuotaRequest{})
	require.NoError(t, err)
	_, err = pq.Create(platCtx, nil)
	require.Error(t, err)
	_, err = pq.Create(tenantCtx, &identityV1.CreatePlanQuotaRequest{Data: &identityV1.PlanQuota{}})
	require.Error(t, err)
	_, err = pq.Create(platCtx, &identityV1.CreatePlanQuotaRequest{Data: &identityV1.PlanQuota{}})
	require.NoError(t, err)
	_, err = pq.Update(platCtx, nil)
	require.Error(t, err)
	_, err = pq.Update(tenantCtx, &identityV1.UpdatePlanQuotaRequest{Data: &identityV1.PlanQuota{}})
	require.Error(t, err)
	_, err = pq.Update(platCtx, &identityV1.UpdatePlanQuotaRequest{Id: 1, Data: &identityV1.PlanQuota{}})
	require.NoError(t, err)
	_, err = pq.Delete(tenantCtx, &identityV1.DeletePlanQuotaRequest{})
	require.Error(t, err)
	_, err = pq.Delete(platCtx, &identityV1.DeletePlanQuotaRequest{})
	require.NoError(t, err)
}

func TestAdminRoleTenantUserAndProfileServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	// RoleService
	rc := &stubAdminRoleClient{}
	roleSvc := NewRoleService(bctx, rc, &stubAdminTenantClient{})
	_, err := roleSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = roleSvc.Count(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = roleSvc.Get(platCtx, &permissionV1.GetRoleRequest{})
	require.NoError(t, err)
	_, err = roleSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = roleSvc.Create(platCtx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{Code: trans.Ptr("platform:admin")}})
	require.Error(t, err)
	_, err = roleSvc.Create(tenantCtx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{Code: trans.Ptr("custom:role")}})
	require.NoError(t, err)

	_, err = roleSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = roleSvc.Update(platCtx, &permissionV1.UpdateRoleRequest{Data: &permissionV1.Role{Code: trans.Ptr("platform:admin")}})
	require.Error(t, err)
	rc.getResp = &permissionV1.Role{Type: trans.Ptr(permissionV1.Role_SYSTEM)}
	_, err = roleSvc.Update(tenantCtx, &permissionV1.UpdateRoleRequest{Id: 1, Data: &permissionV1.Role{Code: trans.Ptr("ok")}})
	require.Error(t, err)
	rc.getResp = &permissionV1.Role{IsProtected: trans.Ptr(true)}
	_, err = roleSvc.Update(platCtx, &permissionV1.UpdateRoleRequest{
		Id:         1,
		Data:       &permissionV1.Role{Code: trans.Ptr("ok")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "code", "is_protected"}},
	})
	require.NoError(t, err)
	_, err = roleSvc.Update(platCtx, &permissionV1.UpdateRoleRequest{
		Id:         1,
		Data:       &permissionV1.Role{Code: trans.Ptr("ok"), Status: trans.Ptr(permissionV1.Role_ON)},
		UpdateMask: &fieldmaskpb.FieldMask{},
	})
	require.NoError(t, err)
	_, err = roleSvc.Delete(platCtx, nil)
	require.Error(t, err)
	_, err = roleSvc.Delete(platCtx, &permissionV1.DeleteRoleRequest{})
	require.NoError(t, err)

	// TenantService
	tSvc := NewTenantService(bctx, &stubAdminUserClient{}, &stubAdminUserCredentialClient{}, &stubAdminTenantClient{}, rc)
	_, err = tSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Count(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Get(platCtx, &identityV1.GetTenantRequest{})
	require.NoError(t, err)
	_, err = tSvc.TenantExists(platCtx, &identityV1.TenantExistsRequest{})
	require.NoError(t, err)
	_, err = tSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = tSvc.Create(tenantCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{}})
	require.Error(t, err)
	_, err = tSvc.Create(platCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{}})
	require.NoError(t, err)
	_, err = tSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = tSvc.Update(tenantCtx, &identityV1.UpdateTenantRequest{Data: &identityV1.Tenant{}})
	require.Error(t, err)
	_, err = tSvc.Update(platCtx, &identityV1.UpdateTenantRequest{
		Id:         1,
		Data:       &identityV1.Tenant{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = tSvc.Delete(tenantCtx, &identityV1.DeleteTenantRequest{})
	require.Error(t, err)
	_, err = tSvc.Delete(platCtx, &identityV1.DeleteTenantRequest{})
	require.NoError(t, err)
	_, err = tSvc.CreateTenantWithAdminUser(tenantCtx, &identityV1.CreateTenantWithAdminUserRequest{})
	require.Error(t, err)
	_, err = tSvc.CreateTenantWithAdminUser(platCtx, &identityV1.CreateTenantWithAdminUserRequest{})
	require.Error(t, err)
	_, err = tSvc.CreateTenantWithAdminUser(platCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{},
		User:   &identityV1.User{},
	})
	require.NoError(t, err)
	_, err = tSvc.GetUsage(tenantCtx, &identityV1.GetTenantUsageRequest{Id: 99})
	require.Error(t, err)
	_, err = tSvc.GetUsage(tenantCtx, &identityV1.GetTenantUsageRequest{Id: 10})
	require.NoError(t, err)
	_, err = tSvc.GetUsage(platCtx, &identityV1.GetTenantUsageRequest{Id: 99})
	require.NoError(t, err)
	_, err = tSvc.CleanupData(platCtx, nil)
	require.Error(t, err)
	_, err = tSvc.CleanupData(tenantCtx, &identityV1.CleanupTenantDataRequest{Id: 10})
	require.Error(t, err)
	_, err = tSvc.CleanupData(platCtx, &identityV1.CleanupTenantDataRequest{Id: 10})
	require.NoError(t, err)

	// UserService
	uc := &stubAdminUserClient{}
	credClient := &stubAdminUserCredentialClient{}
	rc.listResp = &permissionV1.ListRoleResponse{Items: []*permissionV1.Role{{Id: trans.Ptr(int64(1))}}}
	rc.getUserRolesResp = &permissionV1.GetUserRolesResponse{
		Bindings: []*permissionV1.UserRole{{RoleId: trans.Ptr(int64(1))}},
	}
	uSvc := NewUserService(bctx, uc, &stubAdminTenantClient{}, &stubAdminOrgUnitClient{}, &stubAdminPositionClient{}, rc, credClient)
	_, err = uSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = uSvc.Count(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = uSvc.ListUserIDsByOrgUnitIDs(platCtx, &identityV1.ListUserIDsByOrgUnitIDsRequest{})
	require.NoError(t, err)
	_, err = uSvc.Get(platCtx, &identityV1.GetUserRequest{})
	require.NoError(t, err)
	_, err = uSvc.UserExists(platCtx, &identityV1.UserExistsRequest{})
	require.NoError(t, err)

	_, err = uSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = uSvc.Create(platCtx, &identityV1.CreateUserRequest{Data: &identityV1.User{}})
	require.Error(t, err)
	_, err = uSvc.Create(tenantCtx, &identityV1.CreateUserRequest{Data: &identityV1.User{RoleId: trans.Ptr(int64(1))}})
	require.NoError(t, err)

	_, err = uSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = uSvc.Update(tenantCtx, &identityV1.UpdateUserRequest{
		Id:         1,
		Data:       &identityV1.User{RoleIds: []int64{1}},
		Password:   trans.Ptr("secret"),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "tenant_id", "password"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"nickname", "updated_by"}, uc.lastUpdateReq.UpdateMask.Paths)

	_, err = uSvc.Delete(platCtx, nil)
	require.Error(t, err)
	_, err = uSvc.Delete(platCtx, &identityV1.DeleteUserRequest{})
	require.Error(t, err)
	_, err = uSvc.Delete(platCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	require.NoError(t, err)
	_, err = uSvc.Delete(platCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "alice"}})
	require.NoError(t, err)

	// EditUserPassword: cross tenant forbidden, same tenant ok, platform ok
	uc.getResp = &identityV1.User{Id: trans.Ptr(int64(5)), Username: trans.Ptr("bob"), TenantId: trans.Ptr(int64(20))}
	_, err = uSvc.EditUserPassword(tenantCtx, &identityV1.EditUserPasswordRequest{UserId: 5, NewPassword: "new"})
	require.Error(t, err)
	_, err = uSvc.EditUserPassword(platCtx, &identityV1.EditUserPasswordRequest{UserId: 5, NewPassword: "new"})
	require.NoError(t, err)

	// UserProfileService
	upSvc := NewUserProfileService(bctx, uc, &stubAdminTenantClient{}, &stubAdminOrgUnitClient{}, &stubAdminPositionClient{}, rc, credClient)
	_, err = upSvc.GetUser(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = upSvc.GetUser(tenantCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = upSvc.UpdateUser(tenantCtx, &identityV1.UpdateUserRequest{
		Data:       &identityV1.User{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "tenant_id"}},
	})
	require.NoError(t, err)
	_, err = upSvc.ChangePassword(context.Background(), &identityV1.ChangePasswordRequest{})
	require.Error(t, err)
	_, err = upSvc.ChangePassword(tenantCtx, &identityV1.ChangePasswordRequest{OldPassword: "o", NewPassword: "n"})
	require.NoError(t, err)
	_, err = upSvc.UploadAvatar(tenantCtx, &identityV1.UploadAvatarRequest{})
	require.Error(t, err)
	_, err = upSvc.DeleteAvatar(tenantCtx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = upSvc.BindContact(tenantCtx, &identityV1.BindContactRequest{})
	require.Error(t, err)
	_, err = upSvc.VerifyContact(tenantCtx, &identityV1.VerifyContactRequest{})
	require.Error(t, err)
}
