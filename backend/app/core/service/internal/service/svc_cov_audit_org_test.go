package service

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func TestCov_OrgPosApiAndAuditServices_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	sysCtx := newCovSystemCtx()

	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("OrgT"), Code: trans.Ptr("orgt"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)

	// ---- OrgUnitService ----
	ouSvc := NewOrgUnitService(bCtx, r.orgUnitRepo, r.userRepo)
	_, err = ouSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = ouSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = ouSvc.Create(sysCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("Sales"), TenantId: tenant.Id, Status: identityV1.OrgUnit_ON.Enum()},
	})
	require.NoError(t, err)
	_, err = ouSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	ouList, err := ouSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, ouList.GetItems())
	ouID := ouList.GetItems()[0].GetId()
	_, err = ouSvc.Get(sysCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: ouID}})
	require.NoError(t, err)
	_, err = ouSvc.Update(sysCtx, &identityV1.UpdateOrgUnitRequest{
		Id:   ouID,
		Data: &identityV1.OrgUnit{Id: trans.Ptr(ouID), Name: trans.Ptr("Sales2")},
	})
	require.NoError(t, err)
	_, err = ouSvc.Delete(sysCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: ouID}})
	require.NoError(t, err)

	// ---- PositionService ----
	posSvc := NewPositionService(bCtx, r.positionRepo, r.orgUnitRepo)
	_, err = posSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = posSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = posSvc.Create(sysCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Name: trans.Ptr("Lead"), Code: trans.Ptr("lead"), TenantId: tenant.Id, Status: identityV1.Position_ON.Enum()},
	})
	require.NoError(t, err)
	_, err = posSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	posList, err := posSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	posID := posList.GetItems()[0].GetId()
	_, err = posSvc.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: posID}})
	require.NoError(t, err)
	_, err = posSvc.Update(sysCtx, &identityV1.UpdatePositionRequest{
		Id:   posID,
		Data: &identityV1.Position{Id: trans.Ptr(posID), Name: trans.Ptr("Lead2")},
	})
	require.NoError(t, err)
	_, err = posSvc.Delete(sysCtx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: posID}})
	require.NoError(t, err)

	// ---- ApiService ----
	apiSvc := NewApiService(bCtx, r.apiRepo)
	_, err = apiSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Create(sysCtx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{Operation: trans.Ptr("GET:/v1/ping"), Path: trans.Ptr("/v1/ping"), Method: trans.Ptr("GET"), Module: trans.Ptr("sys"), Status: permissionV1.Api_ON.Enum()},
	})
	require.NoError(t, err)
	_, err = apiSvc.Count(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	apiList, err := apiSvc.List(sysCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	apiID := apiList.GetItems()[0].GetId()
	_, err = apiSvc.Get(sysCtx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: apiID}})
	require.NoError(t, err)
	_, err = apiSvc.Update(sysCtx, &permissionV1.UpdateApiRequest{
		Id:   apiID,
		Data: &permissionV1.Api{Id: trans.Ptr(apiID), Path: trans.Ptr("/v1/pong")},
	})
	require.NoError(t, err)
	_, err = apiSvc.GetWalkRouteData(sysCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Delete(sysCtx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: apiID}})
	require.NoError(t, err)

	// ---- Audit Log Services ----
	loginLogSvc := NewLoginAuditLogService(bCtx, data.NewLoginAuditLogRepo(bCtx, ec))
	_, err = loginLogSvc.Create(sysCtx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{Username: trans.Ptr("u1")}})
	require.NoError(t, err)

	permLogSvc := NewPermissionAuditLogService(bCtx, data.NewPermissionAuditLogRepo(bCtx, ec))
	_, err = permLogSvc.Create(sysCtx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{}})
	require.NoError(t, err)

	// ---- RedisCacheMonitorService ----
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	rmSvc := NewRedisCacheMonitorService(bCtx, data.NewRedisCacheMonitorRepo(bCtx, rdb))
	assert.NotNil(t, rmSvc)
}
