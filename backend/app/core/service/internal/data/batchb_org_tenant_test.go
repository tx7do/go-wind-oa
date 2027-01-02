package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/planquota"
	"go-wind-oa/app/core/service/internal/data/ent/tenant"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchB_OrgUnitRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	repo := NewOrgUnitRepo(bctx, ec)

	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	// Nil guards
	_, err := repo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = repo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(sysCtx, nil))
	assert.Error(t, repo.Update(sysCtx, nil))
	assert.Error(t, repo.Delete(sysCtx, nil))

	// Create root + child
	require.NoError(t, repo.Create(sysCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:        trans.Ptr(int64(1)),
			TenantId:  trans.Ptr(int64(1)),
			Name:      trans.Ptr("HQ"),
			Code:      trans.Ptr("HQ"),
			SortOrder: trans.Ptr(uint32(1)),
			Status:    identityV1.OrgUnit_ON.Enum(),
			Type:      identityV1.OrgUnit_COMPANY.Enum(),
		},
	}))
	require.NoError(t, repo.Create(sysCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Id:        trans.Ptr(int64(2)),
			TenantId:  trans.Ptr(int64(1)),
			Name:      trans.Ptr("Eng"),
			Code:      trans.Ptr("ENG"),
			ParentId:  trans.Ptr(int64(1)),
			SortOrder: trans.Ptr(uint32(2)),
			Status:    identityV1.OrgUnit_ON.Enum(),
			Type:      identityV1.OrgUnit_DEPARTMENT.Enum(),
		},
	}))

	cnt, err := repo.Count(sysCtx, paging)
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)

	listResp, err := repo.List(sysCtx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(2), listResp.GetTotal())
	assert.NotEmpty(t, listResp.GetItems())

	exist, err := repo.IsExist(sysCtx, 1)
	require.NoError(t, err)
	assert.True(t, exist)

	got, err := repo.Get(sysCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: 1}})
	require.NoError(t, err)
	assert.Equal(t, "HQ", got.GetName())

	byIds, err := repo.ListOrgUnitsByIds(sysCtx, []int64{1, 2})
	require.NoError(t, err)
	assert.Len(t, byIds, 2)
	emptyIds, err := repo.ListOrgUnitsByIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyIds)

	require.NoError(t, repo.Update(tenantCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         2,
		Data:       &identityV1.OrgUnit{Name: trans.Ptr("Engineering")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, repo.Update(sysCtx, &identityV1.UpdateOrgUnitRequest{
		Id:           99,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.OrgUnit{
			Id:       trans.Ptr(int64(99)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("Temp"),
			Code:     trans.Ptr("TMP"),
		},
	}))

	require.NoError(t, repo.Delete(tenantCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 99}}))
	require.NoError(t, repo.Delete(tenantCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 1}}))
}

func TestBatchB_PositionRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	repo := NewPositionRepo(bctx, ec)

	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	// Nil guards
	_, err := repo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = repo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(sysCtx, nil))
	assert.Error(t, repo.Update(sysCtx, nil))
	assert.Error(t, repo.Delete(sysCtx, nil))

	require.NoError(t, repo.Create(sysCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{
			Id:       trans.Ptr(int64(301)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("Engineer"),
			Code:     trans.Ptr("ENG"),
			Status:   identityV1.Position_ON.Enum(),
			Type:     identityV1.Position_REGULAR.Enum(),
		},
	}))

	cnt, err := repo.Count(sysCtx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = repo.count(sysCtx, nil)
	require.NoError(t, err)

	listResp, err := repo.List(sysCtx, paging)
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)

	exist, err := repo.IsExist(sysCtx, 301)
	require.NoError(t, err)
	assert.True(t, exist)

	// Get by ID / Name / Code
	_, err = repo.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: 301}})
	require.NoError(t, err)
	_, err = repo.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Name{Name: "Engineer"}})
	assert.Error(t, err)
	_, err = repo.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Code{Code: "ENG"}})
	assert.Error(t, err)
	_, err = repo.Get(tenantCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Name{Name: "Engineer"}})
	require.NoError(t, err)
	_, err = repo.Get(tenantCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Code{Code: "ENG"}})
	require.NoError(t, err)

	byIds, err := repo.ListPositionByIds(sysCtx, []int64{301})
	require.NoError(t, err)
	assert.Len(t, byIds, 1)
	emptyIds, err := repo.ListPositionByIds(sysCtx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyIds)

	require.NoError(t, repo.Update(tenantCtx, &identityV1.UpdatePositionRequest{
		Id:         301,
		Data:       &identityV1.Position{Name: trans.Ptr("Senior Engineer")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, repo.Update(sysCtx, &identityV1.UpdatePositionRequest{
		Id:           302,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Position{
			Id:       trans.Ptr(int64(302)),
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.Ptr("PM"),
			Code:     trans.Ptr("PM"),
		},
	}))

	require.NoError(t, repo.Delete(tenantCtx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: 301}}))
	require.NoError(t, repo.Delete(tenantCtx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: 302}}))
}

func TestBatchB_TenantAndUsageRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	auth, _ := newBatchBAuthenticator(t)
	tenantRepo := NewTenantRepo(bctx, ec)
	usageRepo := NewTenantUsageRepo(bctx, ec, auth)

	ctx := oaViewer.NewSystemViewerContext(context.Background())
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	// Nil guards
	_, err := tenantRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = tenantRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = tenantRepo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, tenantRepo.Update(ctx, nil))
	assert.Error(t, tenantRepo.Delete(ctx, nil))
	tenantRepo.FinishTx(nil, nil)

	// Create tenant via repo
	created, err := tenantRepo.Create(ctx, &identityV1.Tenant{
		Id:     trans.Ptr(int64(701)),
		Name:   trans.Ptr("Acme"),
		Code:   trans.Ptr("acme"),
		Domain: trans.Ptr("acme.example.com"),
		Status: identityV1.Tenant_ON.Enum(),
		Type:   identityV1.Tenant_PAID.Enum(),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(701), created.GetId())

	// BeginTx / AssignTenantAdmin / FinishTx
	tx, err := tenantRepo.BeginTx(ctx)
	require.NoError(t, err)
	require.NoError(t, tenantRepo.AssignTenantAdmin(ctx, tx, 701, 42))
	tenantRepo.FinishTx(tx, nil)

	cnt, err := tenantRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	_, err = tenantRepo.count(ctx, nil)
	require.NoError(t, err)

	listResp, err := tenantRepo.List(ctx, paging)
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)

	exist, err := tenantRepo.IsExist(ctx, 701)
	require.NoError(t, err)
	assert.True(t, exist)

	_, err = tenantRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: 701}})
	require.NoError(t, err)
	_, err = tenantRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "acme"}})
	require.NoError(t, err)
	_, err = tenantRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Name{Name: "Acme"}})
	require.NoError(t, err)

	existsResp, err := tenantRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "acme", Name: "Acme"})
	require.NoError(t, err)
	assert.True(t, existsResp.GetExist())

	tid, err := tenantRepo.GetTenantIdByDomain(ctx, "acme.example.com")
	require.NoError(t, err)
	assert.Equal(t, int64(701), tid)
	tid, err = tenantRepo.GetTenantIdByDomain(ctx, "")
	require.NoError(t, err)
	assert.Equal(t, int64(0), tid)
	tid, err = tenantRepo.GetTenantIdByDomain(ctx, "missing.example.com")
	require.NoError(t, err)
	assert.Equal(t, int64(0), tid)

	byIds, err := tenantRepo.ListTenantsByIds(ctx, []int64{701})
	require.NoError(t, err)
	assert.Len(t, byIds, 1)
	emptyIds, err := tenantRepo.ListTenantsByIds(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, emptyIds)

	require.NoError(t, tenantRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         701,
		Data:       &identityV1.Tenant{Name: trans.Ptr("Acme Corp")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, tenantRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:           702,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Tenant{
			Id:   trans.Ptr(int64(702)),
			Name: trans.Ptr("Beta"),
			Code: trans.Ptr("beta"),
		},
	}))

	// TenantUsageRepo: GetUsage
	_, err = usageRepo.GetUsage(ctx, 999999)
	assert.Error(t, err)

	_, err = ec.DB().ExecContext(ctx, `INSERT INTO sys_plans (id, name, expiry_policy) VALUES (801, 'Enterprise', 'BLOCK_LOGIN'), (802, 'FreezePlan', 'FREEZE')`)
	require.NoError(t, err)
	_, err = ec.Client().PlanQuota.Create().
		SetPlanID(801).
		SetQuotaType(planquota.QuotaTypeUserLimit).
		SetQuotaValue(50).
		Save(ctx)
	require.NoError(t, err)
	_, err = ec.Client().PlanQuota.Create().
		SetPlanID(801).
		SetQuotaType(planquota.QuotaTypeStorage).
		SetQuotaValue(1024).
		Save(ctx)
	require.NoError(t, err)
	_, err = ec.Client().PlanQuota.Create().
		SetPlanID(801).
		SetQuotaType(planquota.QuotaTypeApiCall).
		SetQuotaValue(5000).
		Save(ctx)
	require.NoError(t, err)

	expiredPast := time.Now().Add(-time.Hour)
	err = ec.Client().Tenant.UpdateOneID(701).
		SetPlanID(801).
		SetExpiredAt(expiredPast).
		Exec(ctx)
	require.NoError(t, err)

	u1, err := ec.Client().User.Create().SetTenantID(701).SetUsername("u701").Save(ctx)
	require.NoError(t, err)
	_, err = ec.Client().File.Create().SetTenantID(701).SetSize(512).Save(ctx)
	require.NoError(t, err)
	_, err = ec.Client().ApiAuditLog.Create().SetTenantID(701).Save(ctx)
	require.NoError(t, err)

	usage, err := usageRepo.GetUsage(ctx, 701)
	require.NoError(t, err)
	assert.Equal(t, int64(1), usage.GetUserCount())
	assert.Equal(t, int64(512), usage.GetStorageUsedBytes())
	assert.Equal(t, int64(1), usage.GetApiCallCount())
	assert.Len(t, usage.GetQuotas(), 3)

	assert.Equal(t, identityV1.PlanQuota_PLAN_QUOTA_TYPE_UNSPECIFIED, mapEntQuotaTypeToProto("OTHER"))

	// EnforceExpiryPolicies
	_, _, err = auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{UserId: u1.ID})
	require.NoError(t, err)

	err = ec.Client().Tenant.UpdateOneID(702).
		SetStatus(tenant.StatusOn).
		SetPlanID(802).
		SetExpiredAt(expiredPast).
		Exec(ctx)
	require.NoError(t, err)

	enforced, err := usageRepo.EnforceExpiryPolicies(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, enforced)

	t701, err := ec.Client().Tenant.Get(ctx, 701)
	require.NoError(t, err)
	assert.Equal(t, tenant.StatusExpired, *t701.Status)

	t702, err := ec.Client().Tenant.Get(ctx, 702)
	require.NoError(t, err)
	assert.Equal(t, tenant.StatusFreeze, *t702.Status)

	// CleanupTenantData
	require.NoError(t, usageRepo.CleanupTenantData(ctx, 701))
	t701, err = ec.Client().Tenant.Get(ctx, 701)
	require.NoError(t, err)
	assert.Equal(t, tenant.StatusOff, *t701.Status)

	// Delete tenants
	require.NoError(t, tenantRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 701}}))
	require.NoError(t, tenantRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 702}}))
	assert.Error(t, tenantRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 702}}))
}
