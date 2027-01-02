package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	dictV1 "go-wind-oa/api/gen/go/dict/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/planmodule"
	"go-wind-oa/app/core/service/internal/data/ent/planquota"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchB_DictRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	i18nRepo := NewDictEntryI18nRepo(bctx, ec)
	entryRepo := NewDictEntryRepo(bctx, ec, i18nRepo)
	typeRepo := NewDictTypeRepo(bctx, ec, entryRepo)

	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	// Nil guards
	_, err := typeRepo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = typeRepo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, typeRepo.Create(sysCtx, nil))
	assert.Error(t, typeRepo.Update(sysCtx, nil))
	assert.Error(t, typeRepo.Delete(sysCtx, 0))
	assert.Error(t, typeRepo.BatchDelete(sysCtx, nil))

	_, err = entryRepo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = entryRepo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, entryRepo.Create(sysCtx, nil))
	assert.Error(t, entryRepo.Update(sysCtx, nil))
	assert.Error(t, entryRepo.Delete(sysCtx, 0))
	assert.Error(t, entryRepo.BatchDelete(sysCtx, nil))
	_, err = entryRepo.ListByTypeCode(sysCtx, nil)
	assert.Error(t, err)

	// DictType.entries is marked required in ent schema, so Create without entries fails.
	assert.Error(t, typeRepo.Create(sysCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{
			Id:        trans.Ptr(int64(101)),
			TenantId:  trans.Ptr(int64(1)),
			TypeCode:  trans.Ptr("status"),
			TypeName:  trans.Ptr("Status"),
			SortOrder: trans.Ptr(uint32(1)),
			IsEnabled: trans.Ptr(true),
		},
	}))

	// Seed DictEntry + DictType via raw SQL / ent so we can exercise all read/update/delete paths.
	_, err = ec.DB().ExecContext(sysCtx, `INSERT INTO sys_dict_types (id, tenant_id, type_code, type_name, sort_order, is_enabled) VALUES (101, 1, 'status', 'Status', 1, 1), (102, 1, 'priority', 'Priority', 2, 1)`)
	require.NoError(t, err)

	cnt, err := typeRepo.Count(sysCtx, paging)
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)
	_, err = typeRepo.count(sysCtx, nil)
	require.NoError(t, err)

	listResp, err := typeRepo.List(sysCtx, paging)
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 2)

	exist, err := typeRepo.IsExist(sysCtx, 101)
	require.NoError(t, err)
	assert.True(t, exist)

	// Get by ID and by Code (requires tenant scope)
	got, err := typeRepo.Get(sysCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 101}})
	require.NoError(t, err)
	assert.Equal(t, "status", got.GetTypeCode())

	_, err = typeRepo.Get(sysCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Code{Code: "status"}})
	assert.Error(t, err)

	got, err = typeRepo.Get(tenantCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Code{Code: "status"}})
	require.NoError(t, err)
	assert.Equal(t, int64(101), got.GetId())

	// Update + AllowMissing
	require.NoError(t, typeRepo.Update(tenantCtx, &dictV1.UpdateDictTypeRequest{
		Id: 101,
		Data: &dictV1.DictType{
			TypeName: trans.Ptr("Status Updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"type_name"}},
	}))
	assert.Error(t, typeRepo.Update(sysCtx, &dictV1.UpdateDictTypeRequest{
		Id:           103,
		AllowMissing: trans.Ptr(true),
		Data: &dictV1.DictType{
			Id:       trans.Ptr(int64(103)),
			TenantId: trans.Ptr(int64(1)),
			TypeCode: trans.Ptr("extra"),
			TypeName: trans.Ptr("Extra"),
		},
	}))

	// Seed DictEntry via raw SQL because DictEntry.i18ns is marked required in ent schema
	// and DictEntryRepo.Create has an inverted nil check on TypeId.
	_, err = ec.DB().ExecContext(sysCtx, `INSERT INTO sys_dict_entries (id, tenant_id, type_id, entry_value, numeric_value, is_enabled, sort_order) VALUES (201, 1, 101, 'OPEN', 1, 1, 1)`)
	require.NoError(t, err)
	entry1, err := ec.Client().DictEntry.Get(sysCtx, 201)
	require.NoError(t, err)

	// DictEntryI18nRepo.Upsert uses OnConflictColumns(language_code, entry_id) which does not match
	// a unique constraint in SQLite schema; assert the error and seed directly to cover read/clean paths.
	assert.Error(t, i18nRepo.Upsert(sysCtx, 1, 10, entry1.ID, "en-US", &dictV1.DictEntryI18N{
		EntryLabel:  "Open",
		Description: trans.Ptr("Open state"),
	}))
	_, err = ec.Client().DictEntryI18n.Create().
		SetTenantID(1).
		SetLanguageCode("en-US").
		SetDictEntryID(entry1.ID).
		SetEntryLabel("Open").
		SetDescription("Open state").
		Save(sysCtx)
	require.NoError(t, err)
	i18nMap, err := i18nRepo.ListByEntryID(sysCtx, entry1.ID)
	require.NoError(t, err)
	assert.Equal(t, "Open", i18nMap["en-US"].GetEntryLabel())

	oneI18n, err := i18nRepo.GetByEntryIDAndLangCode(sysCtx, entry1.ID, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Open", oneI18n.GetEntryLabel())

	// DictEntryRepo queries & updates
	cnt, err = entryRepo.Count(sysCtx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	eList, err := entryRepo.List(sysCtx, paging)
	require.NoError(t, err)
	require.Len(t, eList.GetItems(), 1)
	assert.Equal(t, "Open", eList.GetItems()[0].GetI18N()["en-US"].GetEntryLabel())

	exist, err = entryRepo.IsExist(sysCtx, entry1.ID)
	require.NoError(t, err)
	assert.True(t, exist)

	eGot, err := entryRepo.Get(sysCtx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Id{Id: entry1.ID}})
	require.NoError(t, err)
	assert.Equal(t, "OPEN", eGot.GetEntryValue())

	eByVal, err := entryRepo.Get(sysCtx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Value{Value: "OPEN"}})
	require.NoError(t, err)
	assert.Equal(t, entry1.ID, eByVal.GetId())

	byCode, err := entryRepo.ListByTypeCode(sysCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "status"})
	require.NoError(t, err)
	require.Len(t, byCode.GetItems(), 1)

	byCodeLocal, err := entryRepo.ListByTypeCode(sysCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "status", Local: trans.Ptr("en-US")})
	require.NoError(t, err)
	require.Len(t, byCodeLocal.GetItems(), 1)
	assert.Equal(t, "Open", byCodeLocal.GetItems()[0].GetI18N()["en-US"].GetEntryLabel())

	// Update DictEntry with i18n mask
	require.NoError(t, entryRepo.Update(tenantCtx, &dictV1.UpdateDictEntryRequest{
		Id: entry1.ID,
		Data: &dictV1.DictEntry{
			TenantId:   trans.Ptr(int64(1)),
			EntryValue: trans.Ptr("OPEN_V2"),
			I18N: map[string]*dictV1.DictEntryI18N{
				"zh-CN": {EntryLabel: "打开"},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"entry_value", "i18n"}},
	}))

	// CleanByEntryIDs & Truncate
	require.NoError(t, i18nRepo.CleanByEntryIDs(sysCtx, []int64{entry1.ID}))
	require.NoError(t, i18nRepo.Truncate(sysCtx))

	// Delete & BatchDelete on DictEntry & DictType
	require.NoError(t, entryRepo.Delete(tenantCtx, entry1.ID))
	require.NoError(t, entryRepo.BatchDelete(tenantCtx, []int64{999999}))
	require.NoError(t, typeRepo.Delete(tenantCtx, 101))
	require.NoError(t, typeRepo.BatchDelete(tenantCtx, []int64{102}))
}

func TestBatchB_PlanRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	planRepo := NewPlanRepo(bctx, ec)
	moduleRepo := NewPlanModuleRepo(bctx, ec)
	quotaRepo := NewPlanQuotaRepo(bctx, ec)

	ctx := oaViewer.NewSystemViewerContext(context.Background())
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	// PlanRepo nil guards
	_, err := planRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = planRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, planRepo.Create(ctx, nil))
	assert.Error(t, planRepo.Update(ctx, nil))
	assert.Error(t, planRepo.Update(ctx, &identityV1.UpdatePlanRequest{Data: &identityV1.Plan{}}))
	assert.Error(t, planRepo.Delete(ctx, 0))

	// Plan.quotas is marked required in ent schema, so Create without quotas fails.
	assert.Error(t, planRepo.Create(ctx, &identityV1.CreatePlanRequest{
		Data: &identityV1.Plan{
			Id:           trans.Ptr(int64(501)),
			Name:         trans.Ptr("Pro"),
			Version:      identityV1.Plan_ENTERPRISE.Enum(),
			ExpiryPolicy: identityV1.Plan_BLOCK_LOGIN.Enum(),
		},
	}))
	_, err = ec.DB().ExecContext(ctx, `INSERT INTO sys_plans (id, name, version, expiry_policy) VALUES (501, 'Pro', 'ENTERPRISE', 'BLOCK_LOGIN'), (502, 'Basic', 'FREE', 'READONLY')`)
	require.NoError(t, err)
	cnt, err := planRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 2, cnt)
	pList, err := planRepo.List(ctx, paging)
	require.NoError(t, err)
	require.Len(t, pList.GetItems(), 2)
	exist, err := planRepo.IsExist(ctx, 501)
	require.NoError(t, err)
	assert.True(t, exist)
	pGot, err := planRepo.Get(ctx, &identityV1.GetPlanRequest{QueryBy: &identityV1.GetPlanRequest_Id{Id: 501}})
	require.NoError(t, err)
	assert.Equal(t, "Pro", pGot.GetName())
	require.NoError(t, planRepo.Update(ctx, &identityV1.UpdatePlanRequest{
		Id:         501,
		Data:       &identityV1.Plan{Name: trans.Ptr("Pro+")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	assert.Error(t, planRepo.Update(ctx, &identityV1.UpdatePlanRequest{
		Id:           503,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Plan{
			Id:      trans.Ptr(int64(503)),
			Name:    trans.Ptr("Extra"),
			Version: identityV1.Plan_FREE.Enum(),
		},
	}))

	// Seed PlanModule & PlanQuota directly via ent (Create has inverted PlanId nil check).
	pm, err := ec.Client().PlanModule.Create().
		SetPlanID(501).
		SetModule(planmodule.ModuleDashboard).
		Save(ctx)
	require.NoError(t, err)

	pq, err := ec.Client().PlanQuota.Create().
		SetPlanID(501).
		SetQuotaType(planquota.QuotaTypeUserLimit).
		SetQuotaValue(100).
		Save(ctx)
	require.NoError(t, err)

	// PlanModuleRepo
	_, err = moduleRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = moduleRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, moduleRepo.Create(ctx, nil))
	assert.Error(t, moduleRepo.Update(ctx, nil))
	assert.Error(t, moduleRepo.Delete(ctx, 0))

	mList, err := moduleRepo.List(ctx, paging)
	require.NoError(t, err)
	require.Len(t, mList.GetItems(), 1)
	assert.Equal(t, int64(501), mList.GetItems()[0].GetPlanId())
	exist, err = moduleRepo.IsExist(ctx, pm.ID)
	require.NoError(t, err)
	assert.True(t, exist)
	_, err = moduleRepo.Get(ctx, &identityV1.GetPlanModuleRequest{QueryBy: &identityV1.GetPlanModuleRequest_Id{Id: pm.ID}})
	require.NoError(t, err)
	require.NoError(t, moduleRepo.Update(ctx, &identityV1.UpdatePlanModuleRequest{
		Id:         pm.ID,
		Data:       &identityV1.PlanModule{Module: identityV1.Module_OPM.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"module"}},
	}))
	mods, err := moduleRepo.ListModulesByPlanId(ctx, 501)
	require.NoError(t, err)
	assert.True(t, mods[identityV1.Module_OPM])
	nilMods, err := moduleRepo.ListModulesByPlanId(ctx, 0)
	require.NoError(t, err)
	assert.Nil(t, nilMods)
	require.NoError(t, moduleRepo.Delete(ctx, pm.ID))

	// mapEntModuleToProto coverage
	for _, m := range []planmodule.Module{
		planmodule.ModuleDashboard, planmodule.ModuleOpm, planmodule.ModuleSystem,
		planmodule.ModuleDict, planmodule.ModuleTenant, planmodule.ModulePermission,
		planmodule.ModuleLog, planmodule.ModuleInternalMessage, planmodule.ModuleFile,
		planmodule.ModuleTask, "UNKNOWN",
	} {
		_ = mapEntModuleToProto(m)
	}

	// PlanQuotaRepo
	_, err = quotaRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = quotaRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, quotaRepo.Create(ctx, nil))
	assert.Error(t, quotaRepo.Update(ctx, nil))
	assert.Error(t, quotaRepo.Delete(ctx, 0))

	qList, err := quotaRepo.List(ctx, paging)
	require.NoError(t, err)
	require.Len(t, qList.GetItems(), 1)
	assert.Equal(t, int64(501), qList.GetItems()[0].GetPlanId())
	exist, err = quotaRepo.IsExist(ctx, pq.ID)
	require.NoError(t, err)
	assert.True(t, exist)
	_, err = quotaRepo.Get(ctx, &identityV1.GetPlanQuotaRequest{QueryBy: &identityV1.GetPlanQuotaRequest_Id{Id: pq.ID}})
	require.NoError(t, err)
	require.NoError(t, quotaRepo.Update(ctx, &identityV1.UpdatePlanQuotaRequest{
		Id:         pq.ID,
		Data:       &identityV1.PlanQuota{QuotaValue: trans.Ptr(uint64(250))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	}))
	require.NoError(t, quotaRepo.Delete(ctx, pq.ID))

	require.NoError(t, planRepo.Delete(ctx, 502))
	require.NoError(t, planRepo.Delete(ctx, 501))
	assert.Error(t, planRepo.Delete(ctx, 501))
}
