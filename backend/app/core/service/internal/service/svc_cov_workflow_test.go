package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/go-wind-flow/flow"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func newCovWorkflowBundle(t *testing.T) (
	*WorkflowService,
	*WorkflowTimeoutScheduler,
	*WorkflowEventRegistry,
	*covCoreRepos,
	*data.FlowStore,
	*data.WorkflowDefinitionRepo,
	*data.WorkflowTaskRepo,
	*data.WorkflowInstanceRepo,
	*data.WorkflowResolverRepo,
) {
	t.Helper()
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)

	defRepo := data.NewWorkflowDefinitionRepo(bCtx, ec)
	instRepo := data.NewWorkflowInstanceRepo(bCtx, ec)
	taskRepo := data.NewWorkflowTaskRepo(bCtx, ec)
	logRepo := data.NewWorkflowLogRepo(bCtx, ec)
	resolverRepo := data.NewWorkflowResolverRepo(bCtx, ec)
	delRepo := data.NewWorkflowDelegationRepo(bCtx, ec)
	flowStore := data.NewFlowStore(bCtx, ec)
	registry := NewWorkflowEventRegistry()

	recRepo := data.NewInternalMessageRecipientRepo(bCtx, ec)
	msgRepo := data.NewInternalMessageRepo(bCtx, ec, recRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, ec)
	msgSvc := NewInternalMessageService(bCtx, msgRepo, catRepo, recRepo, r.userRepo, nil, nil)
	notifier := NewWorkflowNotifier(bCtx, nil)

	engine := NewWorkflowEngine(bCtx, flowStore, resolverRepo, delRepo, registry, notifier)
	wfSvc := NewWorkflowService(bCtx, defRepo, instRepo, taskRepo, logRepo, resolverRepo, delRepo, flowStore, engine, notifier)
	scheduler := NewWorkflowTimeoutScheduler(bCtx, taskRepo, instRepo, resolverRepo, logRepo, msgSvc, flowStore, engine)

	return wfSvc, scheduler, registry, r, flowStore, defRepo, taskRepo, instRepo, resolverRepo
}

func TestCov_WorkflowService_EndToEnd(t *testing.T) {
	wfSvc, scheduler, registry, r, flowStore, _, taskRepo, _, resolverRepo := newCovWorkflowBundle(t)
	sysCtx := newCovSystemCtx()

	// Create tenant & 3 active users
	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("WfT"), Code: trans.Ptr("wft"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	uStarter, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("starter"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	uApprover1, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("approver1"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	uApprover2, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("approver2"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)

	starterCtx := newCovUserCtx(uStarter.GetId(), tid)
	app1Ctx := newCovUserCtx(uApprover1.GetId(), tid)
	_ = uApprover2

	// Missing viewer guards
	_, err = wfSvc.CreateWorkflowDefinition(context.Background(), &oaV1.CreateWorkflowDefinitionRequest{})
	require.Error(t, err)
	_, err = wfSvc.SubmitApply(context.Background(), &oaV1.SubmitApplyRequest{})
	require.Error(t, err)
	_, err = wfSvc.AuditTask(context.Background(), &oaV1.AuditTaskRequest{})
	require.Error(t, err)
	_, err = wfSvc.WithdrawApply(context.Background(), &oaV1.WithdrawApplyRequest{})
	require.Error(t, err)
	_, err = wfSvc.GetApplyForm(context.Background(), &oaV1.GetApplyFormRequest{})
	require.Error(t, err)
	_, err = wfSvc.GetMyTasks(context.Background(), &oaV1.GetMyTasksRequest{})
	require.Error(t, err)
	_, err = wfSvc.GetTask(context.Background(), &oaV1.GetTaskRequest{})
	require.Error(t, err)
	_, err = wfSvc.RemindTask(context.Background(), &oaV1.RemindTaskRequest{})
	require.Error(t, err)
	_, err = wfSvc.ListReturnableNodes(context.Background(), &oaV1.ListReturnableNodesRequest{})
	require.Error(t, err)
	_, err = wfSvc.ReturnTask(context.Background(), &oaV1.ReturnTaskRequest{})
	require.Error(t, err)
	_, err = wfSvc.ExportWorkflowDefinition(context.Background(), &oaV1.GetWorkflowDefinitionRequest{})
	require.Error(t, err)
	_, err = wfSvc.ImportWorkflowDefinition(context.Background(), &oaV1.ImportWorkflowDefinitionRequest{})
	require.Error(t, err)
	_, err = wfSvc.SetWorkflowDelegation(context.Background(), &oaV1.SetWorkflowDelegationRequest{})
	require.Error(t, err)
	_, err = wfSvc.ListWorkflowDelegation(context.Background(), nil)
	require.Error(t, err)
	_, err = wfSvc.DeleteWorkflowDelegation(context.Background(), &oaV1.DeleteWorkflowDelegationRequest{})
	require.Error(t, err)

	// Register terminal hook
	var hookedStatus oaV1.WorkflowInstance_InstanceStatus
	registry.Register("COV_BIZ", func(_ context.Context, _, _, _ int64, status oaV1.WorkflowInstance_InstanceStatus) {
		hookedStatus = status
	})

	require.NoError(t, covLinkOrgLeader(r.ec, tid, uStarter.GetId(), uApprover1.GetId()))
	require.NoError(t, covLinkOrgLeader(r.ec, tid, uApprover1.GetId(), uApprover2.GetId()))

	// Build two-step workflow definition JSON (LEADER -> LEADER of approver1)
	nodeCfgBytes, err := json.Marshal([]map[string]any{
		{
			"approvers": []map[string]any{{"type": "LEADER"}},
			"strategy":  "ALL",
		},
		{
			"approvers": []map[string]any{{"type": "LEADER"}},
			"strategy":  "ALL",
		},
	})
	require.NoError(t, err)

	// ImportWorkflowDefinition validation & success
	_, err = wfSvc.ImportWorkflowDefinition(starterCtx, &oaV1.ImportWorkflowDefinitionRequest{Content: "bad json"})
	require.Error(t, err)
	importContent, _ := json.Marshal(map[string]any{
		"code":       "COV_WF",
		"version":    1,
		"nodeConfig": string(nodeCfgBytes),
		"formSchema": `{"type":"object"}`,
		"remark":     "cov test",
	})
	def, err := wfSvc.ImportWorkflowDefinition(starterCtx, &oaV1.ImportWorkflowDefinitionRequest{Content: string(importContent)})
	require.NoError(t, err)
	require.NotZero(t, def.GetId())

	// ExportWorkflowDefinition
	expResp, err := wfSvc.ExportWorkflowDefinition(starterCtx, &oaV1.GetWorkflowDefinitionRequest{
		QueryBy: &oaV1.GetWorkflowDefinitionRequest_Id{Id: def.GetId()},
	})
	require.NoError(t, err)
	assert.Contains(t, expResp.GetContent(), "COV_WF")

	// List & Get definitions
	defs, err := wfSvc.ListWorkflowDefinition(starterCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.NotEmpty(t, defs.GetItems())

	gotDef, err := wfSvc.GetWorkflowDefinition(starterCtx, &oaV1.GetWorkflowDefinitionRequest{QueryBy: &oaV1.GetWorkflowDefinitionRequest_Id{Id: def.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, oaV1.WorkflowDefinition_DRAFT, gotDef.GetDefinitionStatus())

	// Cannot submit DRAFT definition
	_, err = wfSvc.SubmitApply(starterCtx, &oaV1.SubmitApplyRequest{Code: "COV_WF", Version: 1})
	require.Error(t, err)

	// UpdateWorkflowDefinition validation & enable
	_, err = wfSvc.UpdateWorkflowDefinition(starterCtx, nil)
	require.Error(t, err)
	_, err = wfSvc.UpdateWorkflowDefinition(starterCtx, &oaV1.UpdateWorkflowDefinitionRequest{
		Id:         def.GetId(),
		Data:       &oaV1.WorkflowDefinition{DefinitionStatus: oaV1.WorkflowDefinition_ENABLED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.Error(t, err)
	_, err = wfSvc.UpdateWorkflowDefinition(starterCtx, &oaV1.UpdateWorkflowDefinitionRequest{
		Id:         def.GetId(),
		Data:       &oaV1.WorkflowDefinition{DefinitionStatus: oaV1.WorkflowDefinition_ENABLED.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
	})
	require.NoError(t, err)

	// GetApplyForm
	_, err = wfSvc.GetApplyForm(starterCtx, &oaV1.GetApplyFormRequest{})
	require.Error(t, err)
	formResp, err := wfSvc.GetApplyForm(starterCtx, &oaV1.GetApplyFormRequest{Code: "COV_WF", Version: 1})
	require.NoError(t, err)
	assert.Contains(t, formResp.GetFormSchema(), "object")

	// SubmitApply invalid JSON
	_, err = wfSvc.SubmitApply(starterCtx, &oaV1.SubmitApplyRequest{Code: "COV_WF", Version: 1, FormData: "{bad"})
	require.Error(t, err)

	// SubmitApply succeeds
	subResp, err := wfSvc.SubmitApply(starterCtx, &oaV1.SubmitApplyRequest{
		Code:         "COV_WF",
		Version:      1,
		FormData:     `{"reason":"cov"}`,
		BusinessType: trans.Ptr("COV_BIZ"),
		BusinessId:   trans.Ptr(int64(101)),
	})
	require.NoError(t, err)
	require.NotZero(t, subResp.GetInstanceId())

	// GetMyTasks: PENDING for approver1, SUBMITTED for starter, invalid list type
	_, err = wfSvc.GetMyTasks(starterCtx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType(99)})
	require.Error(t, err)
	subTasks, err := wfSvc.GetMyTasks(starterCtx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_SUBMITTED})
	require.NoError(t, err)
	assert.NotEmpty(t, subTasks.GetItems())

	pending1, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_PENDING})
	require.NoError(t, err)
	require.Len(t, pending1.GetItems(), 1)
	task1ID := pending1.GetItems()[0].GetTaskId()

	// GetTask detail
	detail1, err := wfSvc.GetTask(app1Ctx, &oaV1.GetTaskRequest{QueryBy: &oaV1.GetTaskRequest_Id{Id: task1ID}})
	require.NoError(t, err)
	assert.Contains(t, detail1.GetFormData(), "cov")

	// RemindTask
	_, err = wfSvc.RemindTask(starterCtx, &oaV1.RemindTaskRequest{TaskId: task1ID})
	require.NoError(t, err)

	// AuditTask invalid action
	_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{TaskId: task1ID, Action: oaV1.AuditAction(99)})
	require.Error(t, err)

	// AuditTask APPROVE step 1 -> creates step 2 task for approver2
	_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{
		TaskId:  task1ID,
		Action:  oaV1.AuditAction_APPROVE,
		Comment: "ok 1",
	})
	require.NoError(t, err)

	// DONE list for approver1
	done1, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_DONE})
	require.NoError(t, err)
	assert.NotEmpty(t, done1.GetItems())

	// Step 2: LEADER resolves relative to StarterID so approver1 receives step 2 as well
	pending2, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_PENDING})
	require.NoError(t, err)
	require.Len(t, pending2.GetItems(), 1)
	task2ID := pending2.GetItems()[0].GetTaskId()

	retNodes, err := wfSvc.ListReturnableNodes(app1Ctx, &oaV1.ListReturnableNodesRequest{TaskId: task2ID})
	require.NoError(t, err)
	if len(retNodes.GetItems()) > 0 {
		// ReturnTask validation
		_, err = wfSvc.ReturnTask(app1Ctx, &oaV1.ReturnTaskRequest{TaskId: task2ID})
		require.Error(t, err)
		_, err = wfSvc.ReturnTask(app1Ctx, &oaV1.ReturnTaskRequest{
			TaskId:       task2ID,
			TargetNodeId: retNodes.GetItems()[0].GetNodeId(),
			Comment:      trans.Ptr("fix it"),
		})
		require.NoError(t, err)
		// Approve step 1 again
		p1Again, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_PENDING})
		require.NoError(t, err)
		require.NotEmpty(t, p1Again.GetItems())
		_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{
			TaskId: p1Again.GetItems()[0].GetTaskId(),
			Action: oaV1.AuditAction_APPROVE,
		})
		require.NoError(t, err)
		p2Again, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_PENDING})
		require.NoError(t, err)
		require.NotEmpty(t, p2Again.GetItems())
		task2ID = p2Again.GetItems()[0].GetTaskId()
	}

	// Approve step 2 -> instance APPROVED & hook fired
	_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{
		TaskId:  task2ID,
		Action:  oaV1.AuditAction_APPROVE,
		Comment: "ok 2",
	})
	require.NoError(t, err)
	assert.Equal(t, oaV1.WorkflowInstance_APPROVED, hookedStatus)

	// Start a second instance to test FORWARD, ADD_APPROVER, TimeoutScheduler, and WithdrawApply
	sub2, err := wfSvc.SubmitApply(starterCtx, &oaV1.SubmitApplyRequest{
		Code:         "COV_WF",
		Version:      1,
		BusinessType: trans.Ptr("COV_BIZ"),
		BusinessId:   trans.Ptr(int64(102)),
	})
	require.NoError(t, err)

	p2, err := wfSvc.GetMyTasks(app1Ctx, &oaV1.GetMyTasksRequest{ListType: oaV1.ListType_PENDING})
	require.NoError(t, err)
	require.NotEmpty(t, p2.GetItems())
	t2ID := p2.GetItems()[0].GetTaskId()

	// Forward validation & success
	_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{TaskId: t2ID, Action: oaV1.AuditAction_FORWARD})
	require.Error(t, err)
	_, err = wfSvc.AuditTask(app1Ctx, &oaV1.AuditTaskRequest{
		TaskId:    t2ID,
		Action:    oaV1.AuditAction_FORWARD,
		ForwardTo: uint32(uApprover2.GetId()),
	})
	require.NoError(t, err)

	// Run TimeoutScheduler scan (exercises remindTask / escalateTask / driveEngineTimers)
	scheduler.scanTimeouts(time.Now().Add(80 * time.Hour))
	err = scheduler.AsyncTimeoutScan("oa:workflow:timeout-scan", nil)
	require.NoError(t, err)
	_ = taskRepo
	_ = flowStore
	_ = resolverRepo

	// WithdrawApply
	_, err = wfSvc.WithdrawApply(starterCtx, &oaV1.WithdrawApplyRequest{InstanceId: 0})
	require.Error(t, err)
	_, err = wfSvc.WithdrawApply(starterCtx, &oaV1.WithdrawApplyRequest{InstanceId: sub2.GetInstanceId()})
	require.NoError(t, err)

	// Delegation CRUD & validation
	_, err = wfSvc.SetWorkflowDelegation(starterCtx, &oaV1.SetWorkflowDelegationRequest{})
	require.Error(t, err)
	_, err = wfSvc.SetWorkflowDelegation(starterCtx, &oaV1.SetWorkflowDelegationRequest{
		Data: &oaV1.WorkflowDelegation{
			DelegatorUserId: uStarter.Id,
			DelegateUserId:  uStarter.Id,
		},
	})
	require.Error(t, err)
	_, err = wfSvc.SetWorkflowDelegation(starterCtx, &oaV1.SetWorkflowDelegationRequest{
		Data: &oaV1.WorkflowDelegation{
			DelegatorUserId: uApprover1.Id,
			DelegateUserId:  uApprover2.Id,
		},
	})
	require.Error(t, err)
	delResp, err := wfSvc.SetWorkflowDelegation(starterCtx, &oaV1.SetWorkflowDelegationRequest{
		Data: &oaV1.WorkflowDelegation{
			DelegatorUserId: uStarter.Id,
			DelegateUserId:  uApprover1.Id,
		},
	})
	require.NoError(t, err)
	require.NotZero(t, delResp.GetId())

	delList, err := wfSvc.ListWorkflowDelegation(starterCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.NotEmpty(t, delList.GetItems())

	_, err = wfSvc.DeleteWorkflowDelegation(starterCtx, &oaV1.DeleteWorkflowDelegationRequest{Id: delResp.GetId()})
	require.NoError(t, err)

	// mapFlowError branches
	assert.Nil(t, wfSvc.mapFlowError(nil))
	assert.Error(t, wfSvc.mapFlowError(flow.ErrNotFound))
	assert.Error(t, wfSvc.mapFlowError(flow.ErrInvalidState))
	assert.Error(t, wfSvc.mapFlowError(flow.ErrForbidden))
	assert.Error(t, wfSvc.mapFlowError(flow.ErrInvalidDefinition))
	assert.Error(t, wfSvc.mapFlowError(flow.ErrExpression))
}
