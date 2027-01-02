package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchB_WorkflowDefinitionAndInstanceAndTaskRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	sysCtx := oaViewer.NewSystemViewerContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(10, 1, 0, "", 0))
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	defRepo := NewWorkflowDefinitionRepo(bctx, ec)
	instRepo := NewWorkflowInstanceRepo(bctx, ec)
	taskRepo := NewWorkflowTaskRepo(bctx, ec)

	// Definition guards
	_, err := defRepo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = defRepo.Get(sysCtx, nil)
	assert.Error(t, err)
	_, err = defRepo.Create(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, defRepo.UpdateStatus(sysCtx, 0, nil))
	_, err = defRepo.GetByCodeVersion(sysCtx, "", 1)
	assert.Error(t, err)
	_, err = defRepo.GetByCodeVersion(sysCtx, "leave", 1) // no tenant scope
	assert.Error(t, err)

	def, err := defRepo.Create(sysCtx, &oaV1.CreateWorkflowDefinitionRequest{
		Data: &oaV1.WorkflowDefinition{
			TenantId:         trans.Ptr(int64(1)),
			Code:             trans.Ptr("leave"),
			Version:          trans.Ptr(int32(1)),
			NodeConfig:       trans.Ptr(`{"nodes":[]}`),
			DefinitionStatus: oaV1.WorkflowDefinition_ENABLED.Enum(),
			CreatedBy:        trans.Ptr(int64(10)),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, oaV1.WorkflowDefinition_ENABLED, def.GetDefinitionStatus())

	dList, err := defRepo.List(tenantCtx, paging)
	require.NoError(t, err)
	require.Len(t, dList.GetItems(), 1)

	dGot, err := defRepo.Get(tenantCtx, &oaV1.GetWorkflowDefinitionRequest{QueryBy: &oaV1.GetWorkflowDefinitionRequest_Id{Id: def.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, "leave", dGot.GetCode())

	byCV, err := defRepo.GetByCodeVersion(tenantCtx, "leave", 1)
	require.NoError(t, err)
	assert.Equal(t, def.GetId(), byCV.GetId())

	disabled := oaV1.WorkflowDefinition_DISABLED
	require.NoError(t, defRepo.UpdateStatus(tenantCtx, def.GetId(), &disabled))

	// Instance CRUD & helpers
	instID, err := instRepo.Create(sysCtx, 1, 10, def.GetId(), `{"days":2,"flow:x":1}`, "leave", 101)
	require.NoError(t, err)
	active, err := instRepo.GetState(sysCtx, instID, 1)
	require.NoError(t, err)
	assert.True(t, active)

	creator, bType, bID, err := instRepo.GetMeta(sysCtx, instID, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(10), creator)
	assert.Equal(t, "leave", bType)
	assert.Equal(t, int64(101), bID)

	formData, err := instRepo.GetFormData(sysCtx, instID, 1)
	require.NoError(t, err)
	assert.NotContains(t, formData, "flow:x")
	assert.Equal(t, "plain", stripFlowReservedKeys("plain"))

	require.NoError(t, instRepo.Txn(sysCtx, func(tx *ent.Tx) error {
		approved := oaV1.WorkflowInstance_APPROVED
		return instRepo.UpdateStatusWithTx(sysCtx, tx, instID, 1, &approved)
	}))
	active, err = instRepo.GetState(sysCtx, instID, 1)
	require.NoError(t, err)
	assert.False(t, active)

	pending := oaV1.WorkflowInstance_PENDING
	require.NoError(t, instRepo.UpdateStatus(sysCtx, instID, 1, &pending))

	// Task CRUD & GetState & UpdateStatus
	tid, err := taskRepo.Create(sysCtx, 1, 10, instID, "n1", 20)
	require.NoError(t, err)
	assignee, isPending, gotInstID, nodeID, err := taskRepo.GetState(sysCtx, tid, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(20), assignee)
	assert.True(t, isPending)
	assert.Equal(t, instID, gotInstID)
	assert.Equal(t, "n1", nodeID)

	done := oaV1.WorkflowTask_APPROVED
	require.NoError(t, taskRepo.UpdateStatus(sysCtx, tid, 1, &done))
	_, isPending, _, _, err = taskRepo.GetState(sysCtx, tid, 1)
	require.NoError(t, err)
	assert.False(t, isPending)
}

func TestBatchB_LeaveApplicationRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	typeRepo := &LeaveTypeRepo{entClient: ec, log: newPagingTestLogger()}
	appRepo := NewLeaveApplicationRepo(bctx, ec)

	lt, err := ec.Client().LeaveType.Create().SetTenantID(1).SetCode("AL").SetName("Annual").Save(ctx)
	require.NoError(t, err)

	start := time.Date(2026, 6, 10, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 6, 12, 0, 0, 0, 0, time.Local)

	id, err := appRepo.Create(ctx, 1, 10, lt.ID, start, end, 2.5, "vacation", 0, 1)
	require.NoError(t, err)

	got, err := appRepo.Get(ctx, 1, id, typeRepo)
	require.NoError(t, err)
	assert.Equal(t, "Annual", got.GetLeaveTypeName())
	assert.Equal(t, 2.5, got.GetDays())

	require.NoError(t, appRepo.SetInstanceID(ctx, 1, id, 888))
	entRow, err := appRepo.GetEntity(ctx, 1, id)
	require.NoError(t, err)
	require.NotNil(t, entRow.InstanceID)
	assert.Equal(t, int64(888), *entRow.InstanceID)

	nilEnt, err := appRepo.GetEntity(ctx, 1, 999999)
	require.NoError(t, err)
	assert.Nil(t, nilEnt)

	pendingDays, err := appRepo.SumPendingDays(ctx, 1, 10, lt.ID, 2026)
	require.NoError(t, err)
	assert.Equal(t, 2.5, pendingDays)

	covered, err := appRepo.HasApprovedLeaveCovering(ctx, 1, 10, start.AddDate(0, 0, 1))
	require.NoError(t, err)
	assert.False(t, covered)

	require.NoError(t, appRepo.UpdateStatus(ctx, 1, id, oaV1.LeaveApplication_APPROVED))
	covered, err = appRepo.HasApprovedLeaveCovering(ctx, 1, 10, start.AddDate(0, 0, 1))
	require.NoError(t, err)
	assert.True(t, covered)

	st := oaV1.LeaveApplication_APPROVED
	items, total, err := appRepo.List(ctx, 1, 10, &st, typeRepo, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, items, 1)
	assert.Nil(t, leaveApplicationToDTO(nil, ""))
}
