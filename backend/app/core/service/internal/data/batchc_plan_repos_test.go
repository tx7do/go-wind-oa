package data

import (
	"context"
	"testing"

	"github.com/tx7do/go-utils/mapper"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/planmodule"
	"go-wind-oa/app/core/service/internal/data/ent/planquota"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchCPlanQuotaAndModuleRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	qRepo := &PlanQuotaRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
		mapper:    mapper.NewCopierMapper[identityV1.PlanQuota, ent.PlanQuota](),
		quotaTypeConv: mapper.NewEnumTypeConverter[identityV1.PlanQuota_QuotaType, planquota.QuotaType](
			identityV1.PlanQuota_QuotaType_name, identityV1.PlanQuota_QuotaType_value,
		),
	}
	qRepo.init()

	mRepo := &PlanModuleRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
		mapper:    mapper.NewCopierMapper[identityV1.PlanModule, ent.PlanModule](),
		moduleConv: mapper.NewEnumTypeConverter[identityV1.Module, planmodule.Module](
			identityV1.Module_name, identityV1.Module_value,
		),
	}
	mRepo.init()

	// Seed a plan (with required edges) via PlanRepo or SQLite FK-safe ID
	// Using Plan.Create with dummy quota/module IDs isn't needed; seed directly with IDs after creating a tenant-free row via ExecContext, or create PlanQuota/PlanModule with Save:
	qRow, err := ec.Client().PlanQuota.Create().
		SetQuotaType(planquota.QuotaTypeUserLimit).
		SetQuotaValue(50).
		Save(ctx)
	if err != nil {
		t.Fatalf("seed quota: %v", err)
	}
	mRow, err := ec.Client().PlanModule.Create().
		SetModule(planmodule.ModuleDashboard).
		Save(ctx)
	if err != nil {
		t.Fatalf("seed module: %v", err)
	}
	plan, err := ec.Client().Plan.Create().
		SetName("Pro").
		AddQuotas(qRow).
		AddModules(mRow).
		Save(ctx)
	if err != nil {
		t.Fatalf("seed plan: %v", err)
	}

	// PlanQuota validation error paths
	if _, err := qRepo.List(ctx, nil); err == nil {
		t.Fatalf("expected error for nil List req")
	}
	if _, err := qRepo.Get(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Get req")
	}
	if err := qRepo.Create(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Create req")
	}
	if err := qRepo.Update(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Update req")
	}
	if err := qRepo.Update(ctx, &identityV1.UpdatePlanQuotaRequest{Data: &identityV1.PlanQuota{}}); err == nil {
		t.Fatalf("expected error for zero id Update req")
	}
	if err := qRepo.Delete(ctx, 0); err == nil {
		t.Fatalf("expected error for zero id Delete")
	}
	if err := qRepo.Delete(ctx, 99999); err == nil {
		t.Fatalf("expected not found for missing Delete")
	}

	if exist, err := qRepo.IsExist(ctx, qRow.ID); err != nil || !exist {
		t.Fatalf("qRepo.IsExist = %v, %v", exist, err)
	}
	if got, err := qRepo.Get(ctx, &identityV1.GetPlanQuotaRequest{QueryBy: &identityV1.GetPlanQuotaRequest_Id{Id: qRow.ID}}); err != nil || got == nil {
		t.Fatalf("qRepo.Get: %v, %v", got, err)
	}
	if resp, err := qRepo.List(ctx, paginationV1PagingRequestForTest(1, 10)); err != nil || resp.GetTotal() != 1 {
		t.Fatalf("qRepo.List: %v, %v", resp, err)
	}
	newVal := uint64(100)
	if err := qRepo.Update(ctx, &identityV1.UpdatePlanQuotaRequest{
		Id:         qRow.ID,
		Data:       &identityV1.PlanQuota{QuotaValue: &newVal},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	}); err != nil {
		t.Fatalf("qRepo.Update: %v", err)
	}
	if err := qRepo.Delete(ctx, qRow.ID); err != nil {
		t.Fatalf("qRepo.Delete: %v", err)
	}

	// PlanModule validation error paths
	if _, err := mRepo.List(ctx, nil); err == nil {
		t.Fatalf("expected error for nil List req")
	}
	if _, err := mRepo.Get(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Get req")
	}
	if err := mRepo.Create(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Create req")
	}
	if err := mRepo.Update(ctx, nil); err == nil {
		t.Fatalf("expected error for nil Update req")
	}
	if err := mRepo.Update(ctx, &identityV1.UpdatePlanModuleRequest{Data: &identityV1.PlanModule{}}); err == nil {
		t.Fatalf("expected error for zero id Update req")
	}
	if err := mRepo.Delete(ctx, 0); err == nil {
		t.Fatalf("expected error for zero id Delete")
	}
	if err := mRepo.Delete(ctx, 99999); err == nil {
		t.Fatalf("expected not found for missing Delete")
	}

	if exist, err := mRepo.IsExist(ctx, mRow.ID); err != nil || !exist {
		t.Fatalf("mRepo.IsExist = %v, %v", exist, err)
	}
	if got, err := mRepo.Get(ctx, &identityV1.GetPlanModuleRequest{QueryBy: &identityV1.GetPlanModuleRequest_Id{Id: mRow.ID}}); err != nil || got == nil {
		t.Fatalf("mRepo.Get: %v, %v", got, err)
	}
	if resp, err := mRepo.List(ctx, paginationV1PagingRequestForTest(1, 10)); err != nil || resp.GetTotal() != 1 {
		t.Fatalf("mRepo.List: %v, %v", resp, err)
	}
	newMod := identityV1.Module_SYSTEM
	if err := mRepo.Update(ctx, &identityV1.UpdatePlanModuleRequest{
		Id:         mRow.ID,
		Data:       &identityV1.PlanModule{Module: &newMod},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"module"}},
	}); err != nil {
		t.Fatalf("mRepo.Update: %v", err)
	}
	if mods, err := mRepo.ListModulesByPlanId(ctx, 0); err != nil || mods != nil {
		t.Fatalf("ListModulesByPlanId(0): %v, %v", mods, err)
	}
	mods, err := mRepo.ListModulesByPlanId(ctx, plan.ID)
	if err != nil || !mods[identityV1.Module_SYSTEM] {
		t.Fatalf("ListModulesByPlanId: %v, %v", mods, err)
	}
	if err := mRepo.Delete(ctx, mRow.ID); err != nil {
		t.Fatalf("mRepo.Delete: %v", err)
	}

	// Cover all mapEntModuleToProto branches
	for _, em := range []planmodule.Module{
		planmodule.ModuleDashboard,
		planmodule.ModuleOpm,
		planmodule.ModuleSystem,
		planmodule.ModuleDict,
		planmodule.ModuleTenant,
		planmodule.ModulePermission,
		planmodule.ModuleLog,
		planmodule.ModuleInternalMessage,
		planmodule.ModuleFile,
		planmodule.ModuleTask,
		planmodule.Module("UNKNOWN"),
	} {
		_ = mapEntModuleToProto(em)
	}
}
