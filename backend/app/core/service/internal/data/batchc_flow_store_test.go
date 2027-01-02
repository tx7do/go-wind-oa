package data

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tx7do/go-wind-flow/flow"

	"go-wind-oa/app/core/service/internal/data/ent/workflowinstance"
	"go-wind-oa/app/core/service/internal/data/ent/workflowlog"
	"go-wind-oa/app/core/service/internal/data/ent/workflowtask"
	"go-wind-oa/app/core/service/internal/data/ent/workflowtoken"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func newBatchCFlowStore(t *testing.T) *FlowStore {
	t.Helper()
	return &FlowStore{
		entClient: newPagingTestClient(t),
		log:       newPagingTestLogger(),
	}
}

const batchCV2NodeConfig = `{
	"version": 2,
	"nodes": [
		{"id": "start", "type": "START"},
		{"id": "approve1", "type": "TASK", "approvers": [{"type": "POSITION", "id": 77}, {"type": "USER", "id": 10}], "strategy": "ALL"},
		{"id": "end", "type": "END"}
	],
	"edges": [
		{"from": "start", "to": "approve1"},
		{"from": "approve1", "to": "end"}
	]
}`

const batchCLegacyNodeConfig = `[
	{"id": "n0", "name": "Step 0", "type": "TASK", "approvers": [{"type": "POSITION", "id": 88}]}
]`

func TestBatchCFlowStoreHelpers(t *testing.T) {
	if got := FlowIDOf(42); got != "42" {
		t.Fatalf("FlowIDOf(42) = %q", got)
	}
	if got := FlowIDPtrOf(nil); got != "" {
		t.Fatalf("FlowIDPtrOf(nil) = %q", got)
	}
	v := int64(99)
	if got := FlowIDPtrOf(&v); got != "99" {
		t.Fatalf("FlowIDPtrOf(99) = %q", got)
	}

	if _, err := FromFlowID(""); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("FromFlowID empty err = %v", err)
	}
	if _, err := FromFlowID("abc"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("FromFlowID invalid err = %v", err)
	}
	if id, err := FromFlowID("123"); err != nil || id != 123 {
		t.Fatalf("FromFlowID(123) = %d, %v", id, err)
	}
	if got := FromFlowIDOrZero("bad"); got != 0 {
		t.Fatalf("FromFlowIDOrZero(bad) = %d", got)
	}
	if got := nillableID(""); got != nil {
		t.Fatalf("nillableID empty = %v", got)
	}
	if got := nillableID("0"); got != nil {
		t.Fatalf("nillableID 0 = %v", got)
	}
	if got := nillableID("55"); got == nil || *got != 55 {
		t.Fatalf("nillableID 55 = %v", got)
	}

	if got := marshalVars(nil); got != "" {
		t.Fatalf("marshalVars(nil) = %q", got)
	}
	mv := marshalVars(flow.Vars{"k": "v"})
	uv := unmarshalVars(mv)
	if uv["k"] != "v" {
		t.Fatalf("unmarshalVars = %v", uv)
	}
	if unmarshalVars("") != nil || unmarshalVars("{bad") != nil {
		t.Fatalf("unmarshalVars invalid should be nil")
	}

	if got := marshalStrings(nil); got != "" {
		t.Fatalf("marshalStrings(nil) = %q", got)
	}
	ms := marshalStrings([]string{"a", "b"})
	us := unmarshalStrings(ms)
	if len(us) != 2 || us[0] != "a" || us[1] != "b" {
		t.Fatalf("unmarshalStrings = %v", us)
	}
	if unmarshalStrings("") != nil || unmarshalStrings("[bad") != nil {
		t.Fatalf("unmarshalStrings invalid should be nil")
	}

	// Status conversion helpers
	if instanceStatusToEnt(flow.InstanceApproved) != workflowinstance.InstanceStatusApproved ||
		instanceStatusToEnt(flow.InstanceRejected) != workflowinstance.InstanceStatusRejected ||
		instanceStatusToEnt(flow.InstanceAborted) != workflowinstance.InstanceStatusRejected ||
		instanceStatusToEnt(flow.InstanceWithdrawn) != workflowinstance.InstanceStatusWithdrawn ||
		instanceStatusToEnt(flow.InstanceRunning) != workflowinstance.InstanceStatusPending {
		t.Fatalf("instanceStatusToEnt mismatch")
	}
	if instanceStatusToFlow(workflowinstance.InstanceStatusApproved) != flow.InstanceApproved ||
		instanceStatusToFlow(workflowinstance.InstanceStatusRejected) != flow.InstanceRejected ||
		instanceStatusToFlow(workflowinstance.InstanceStatusWithdrawn) != flow.InstanceWithdrawn ||
		instanceStatusToFlow(workflowinstance.InstanceStatusSuspended) != flow.InstanceRunning ||
		instanceStatusToFlow(workflowinstance.InstanceStatusPending) != flow.InstanceRunning {
		t.Fatalf("instanceStatusToFlow mismatch")
	}

	if tokenStatusToEnt(flow.TokenWaiting) != workflowtoken.TokenStatusWaiting ||
		tokenStatusToEnt(flow.TokenEnded) != workflowtoken.TokenStatusEnded ||
		tokenStatusToEnt(flow.TokenRunning) != workflowtoken.TokenStatusRunning {
		t.Fatalf("tokenStatusToEnt mismatch")
	}
	if tokenStatusToFlow(workflowtoken.TokenStatusWaiting) != flow.TokenWaiting ||
		tokenStatusToFlow(workflowtoken.TokenStatusEnded) != flow.TokenEnded ||
		tokenStatusToFlow(workflowtoken.TokenStatusRunning) != flow.TokenRunning {
		t.Fatalf("tokenStatusToFlow mismatch")
	}

	if taskStatusToEnt(flow.TaskApproved) != workflowtask.TaskStatusApproved ||
		taskStatusToEnt(flow.TaskRejected) != workflowtask.TaskStatusRejected ||
		taskStatusToEnt(flow.TaskCancelled) != workflowtask.TaskStatusCancelled ||
		taskStatusToEnt(flow.TaskPending) != workflowtask.TaskStatusPending {
		t.Fatalf("taskStatusToEnt mismatch")
	}
	if taskStatusToFlow(workflowtask.TaskStatusApproved) != flow.TaskApproved ||
		taskStatusToFlow(workflowtask.TaskStatusRejected) != flow.TaskRejected ||
		taskStatusToFlow(workflowtask.TaskStatusCancelled) != flow.TaskCancelled ||
		taskStatusToFlow(workflowtask.TaskStatusPending) != flow.TaskPending {
		t.Fatalf("taskStatusToFlow mismatch")
	}
}

func TestBatchCFlowStoreWithTx(t *testing.T) {
	s := newBatchCFlowStore(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	// Commit + nested reuse
	err := s.WithTx(ctx, func(txCtx context.Context) error {
		return s.WithTx(txCtx, func(innerCtx context.Context) error {
			return s.Definitions().Save(innerCtx, &flow.Definition{
				TenantID:  "100",
				Key:       "tx_def",
				Version:   1,
				Source:    []byte(batchCV2NodeConfig),
				CreatedAt: time.Now(),
			})
		})
	})
	if err != nil {
		t.Fatalf("WithTx commit: %v", err)
	}
	if _, err := s.Definitions().Get(ctx, "100", "tx_def", 1); err != nil {
		t.Fatalf("expected committed def: %v", err)
	}

	// Rollback on error
	sentinel := errors.New("rollback me")
	err = s.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.Definitions().Save(txCtx, &flow.Definition{
			TenantID:  "100",
			Key:       "tx_def_rb",
			Version:   1,
			Source:    []byte(batchCV2NodeConfig),
			CreatedAt: time.Now(),
		}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel err, got %v", err)
	}
	if _, err := s.Definitions().Get(ctx, "100", "tx_def_rb", 1); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("expected rolled back def not found, got %v", err)
	}

	// Rollback on panic
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic to propagate")
			}
		}()
		_ = s.WithTx(ctx, func(txCtx context.Context) error {
			_ = s.Definitions().Save(txCtx, &flow.Definition{
				TenantID:  "100",
				Key:       "tx_def_panic",
				Version:   1,
				Source:    []byte(batchCV2NodeConfig),
				CreatedAt: time.Now(),
			})
			panic("boom")
		})
	}()
	if _, err := s.Definitions().Get(ctx, "100", "tx_def_panic", 1); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("expected panicked def not found, got %v", err)
	}
}

func TestBatchCFlowStoreDefinitions(t *testing.T) {
	s := newBatchCFlowStore(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	now := time.Now().Truncate(time.Second)

	// MaxVersion when empty
	mv, err := s.Definitions().MaxVersion(ctx, "200", "leave")
	if err != nil || mv != 0 {
		t.Fatalf("MaxVersion empty = %d, %v", mv, err)
	}
	if _, err := s.Definitions().Get(ctx, "200", "leave", 0); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("Get missing err = %v", err)
	}

	// Save v1 (v2 graph format) & update v1 & save v2 (legacy format)
	if err := s.Definitions().Save(ctx, &flow.Definition{
		TenantID: "200", Key: "leave", Version: 1, Source: []byte(batchCLegacyNodeConfig), CreatedAt: now,
	}); err != nil {
		t.Fatalf("save v1: %v", err)
	}
	if err := s.Definitions().Save(ctx, &flow.Definition{
		TenantID: "200", Key: "leave", Version: 1, Source: []byte(batchCV2NodeConfig), CreatedAt: now,
	}); err != nil {
		t.Fatalf("update v1: %v", err)
	}
	if err := s.Definitions().Save(ctx, &flow.Definition{
		TenantID: "200", Key: "leave", Version: 2, Source: []byte(batchCLegacyNodeConfig), CreatedAt: now,
	}); err != nil {
		t.Fatalf("save v2: %v", err)
	}

	// MaxVersion
	mv, err = s.Definitions().MaxVersion(ctx, "200", "leave")
	if err != nil || mv != 2 {
		t.Fatalf("MaxVersion = %d, %v", mv, err)
	}

	// Get specific version (v2 graph) + verify POSITION patch
	def1, err := s.Definitions().Get(ctx, "200", "leave", 1)
	if err != nil {
		t.Fatalf("get v1: %v", err)
	}
	if def1.Key != "leave" || def1.Version != 1 || def1.TenantID != "200" {
		t.Fatalf("def1 meta mismatch: %+v", def1)
	}
	if n := def1.Nodes["approve1"]; n == nil || n.Approver == nil {
		t.Fatalf("expected approve1 node with approver")
	} else {
		found := false
		for _, r := range n.Approver.Rules {
			if r.Kind == flow.ApproverPosition && r.Value == "77" {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected POSITION approver patched to 77, got %+v", n.Approver.Rules)
		}
	}

	// Get latest (version=0 -> v2 legacy format)
	def2, err := s.Definitions().Get(ctx, "200", "leave", 0)
	if err != nil || def2.Version != 2 {
		t.Fatalf("get latest = %v, %v", def2, err)
	}

	// List all and filtered
	all, err := s.Definitions().List(ctx, "200", "")
	if err != nil || len(all) != 2 {
		t.Fatalf("list all = %d, %v", len(all), err)
	}
	filtered, err := s.Definitions().List(ctx, "200", "leave")
	if err != nil || len(filtered) != 2 {
		t.Fatalf("list filtered = %d, %v", len(filtered), err)
	}

	// definitionToFlow missing node_config
	row, err := s.entClient.Client().WorkflowDefinition.Create().
		SetTenantID(200).SetCode("bad").SetVersion(1).Save(ctx)
	if err != nil {
		t.Fatalf("seed bad def: %v", err)
	}
	if _, err := s.definitionToFlow(row); !errors.Is(err, flow.ErrInvalidDefinition) {
		t.Fatalf("expected ErrInvalidDefinition, got %v", err)
	}
}

func TestBatchCFlowStoreInstancesTokensTasksHistory(t *testing.T) {
	s := newBatchCFlowStore(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	now := time.Now().Truncate(time.Second)
	past := now.Add(-10 * time.Minute)
	future := now.Add(10 * time.Minute)

	// Seed definition
	if err := s.Definitions().Save(ctx, &flow.Definition{
		TenantID: "300", Key: "expense", Version: 1, Source: []byte(batchCV2NodeConfig), CreatedAt: now,
	}); err != nil {
		t.Fatalf("save def: %v", err)
	}

	// Instance error paths
	if _, err := s.Instances().Get(ctx, "bad"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("get bad id: %v", err)
	}
	if _, err := s.Instances().Get(ctx, "99999"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("get missing inst: %v", err)
	}
	if err := s.Instances().Update(ctx, &flow.Instance{ID: "bad"}); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("update bad id: %v", err)
	}
	if err := s.Instances().Save(ctx, &flow.Instance{
		TenantID: "300", DefinitionKey: "missing", DefinitionVersion: 1, CreatedAt: now,
	}); err == nil {
		t.Fatalf("expected error for missing definition")
	}

	// Save instance
	inst := &flow.Instance{
		TenantID:          "300",
		DefinitionKey:     "expense",
		DefinitionVersion: 1,
		BusinessType:      "EXPENSE",
		BusinessKey:       "501",
		StarterID:         "10",
		ParentInstanceID:  "1",
		ParentTokenID:     "2",
		Status:            flow.InstanceRunning,
		Variables:         flow.Vars{"amount": float64(100)},
		CreatedAt:         now,
		EndedAt:           &now,
	}
	if err := s.Instances().Save(ctx, inst); err != nil {
		t.Fatalf("save inst: %v", err)
	}
	if inst.ID == "" {
		t.Fatalf("expected inst.ID populated")
	}

	gotInst, err := s.Instances().Get(ctx, inst.ID)
	if err != nil {
		t.Fatalf("get inst: %v", err)
	}
	if gotInst.BusinessType != "EXPENSE" || gotInst.BusinessKey != "501" || gotInst.StarterID != "10" ||
		gotInst.ParentInstanceID != "1" || gotInst.ParentTokenID != "2" || gotInst.Variables["amount"] != float64(100) {
		t.Fatalf("gotInst mismatch: %+v", gotInst)
	}

	// ListByStatus RUNNING (should include PENDING & SUSPENDED)
	running, err := s.Instances().ListByStatus(ctx, flow.InstanceRunning)
	if err != nil || len(running) != 1 {
		t.Fatalf("ListByStatus RUNNING = %d, %v", len(running), err)
	}
	// List by tenant
	byTenant, err := s.Instances().List(ctx, "300")
	if err != nil || len(byTenant) != 1 {
		t.Fatalf("Instances List = %d, %v", len(byTenant), err)
	}

	// Update instance: clear EndedAt, then set Approved with EndedAt
	inst.EndedAt = nil
	inst.Variables = flow.Vars{"amount": float64(200)}
	if err := s.Instances().Update(ctx, inst); err != nil {
		t.Fatalf("update inst clear ended: %v", err)
	}
	inst.Status = flow.InstanceApproved
	inst.EndedAt = &now
	if err := s.Instances().Update(ctx, inst); err != nil {
		t.Fatalf("update inst approved: %v", err)
	}
	approvedList, err := s.Instances().ListByStatus(ctx, flow.InstanceApproved)
	if err != nil || len(approvedList) != 1 {
		t.Fatalf("ListByStatus APPROVED = %d, %v", len(approvedList), err)
	}

	// ===================== Tokens =====================
	if _, err := s.Tokens().Get(ctx, "bad"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("token get bad: %v", err)
	}
	if _, err := s.Tokens().Get(ctx, "99999"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("token get missing: %v", err)
	}
	if err := s.Tokens().Update(ctx, &flow.Token{ID: "bad"}); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("token update bad: %v", err)
	}
	if err := s.Tokens().Delete(ctx, "bad"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("token delete bad: %v", err)
	}

	tk := &flow.Token{
		InstanceID:  inst.ID,
		NodeID:      "approve1",
		Status:      flow.TokenWaiting,
		ParentID:    "11",
		ChildInstID: "22",
		DueAt:       &past,
		Locals:      flow.Vars{"x": "y"},
		CreatedAt:   now,
	}
	if err := s.Tokens().Save(ctx, tk); err != nil {
		t.Fatalf("save token: %v", err)
	}
	gotTk, err := s.Tokens().Get(ctx, tk.ID)
	if err != nil {
		t.Fatalf("get token: %v", err)
	}
	if gotTk.InstanceID != inst.ID || gotTk.NodeID != "approve1" || gotTk.ParentID != "11" ||
		gotTk.ChildInstID != "22" || gotTk.Locals["x"] != "y" {
		t.Fatalf("gotTk mismatch: %+v", gotTk)
	}

	// SuspendedInstanceIDs
	iidInt, _ := FromFlowID(inst.ID)
	emptySusp, err := s.SuspendedInstanceIDs(ctx, nil)
	if err != nil || len(emptySusp) != 0 {
		t.Fatalf("SuspendedInstanceIDs empty: %v, %v", emptySusp, err)
	}
	susp, err := s.SuspendedInstanceIDs(ctx, []int64{iidInt})
	if err != nil || !susp[iidInt] {
		t.Fatalf("expected instance %d suspended, got %v, %v", iidInt, susp, err)
	}

	byInst, err := s.Tokens().ListByInstance(ctx, inst.ID)
	if err != nil || len(byInst) != 1 {
		t.Fatalf("tokens ListByInstance = %d, %v", len(byInst), err)
	}
	due, err := s.Tokens().ListDueTimers(ctx, now)
	if err != nil || len(due) != 1 {
		t.Fatalf("tokens ListDueTimers = %d, %v", len(due), err)
	}

	// Update token (clear optional fields, then set again)
	tk.ParentID = ""
	tk.ChildInstID = ""
	tk.DueAt = nil
	tk.Locals = nil
	tk.Status = flow.TokenRunning
	if err := s.Tokens().Update(ctx, tk); err != nil {
		t.Fatalf("update token clear: %v", err)
	}
	tk.ParentID = "12"
	tk.ChildInstID = "23"
	tk.DueAt = &future
	tk.Locals = flow.Vars{"z": "w"}
	if err := s.Tokens().Update(ctx, tk); err != nil {
		t.Fatalf("update token set: %v", err)
	}

	// ===================== Tasks =====================
	if _, err := s.Tasks().Get(ctx, "bad"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("task get bad: %v", err)
	}
	if _, err := s.Tasks().Get(ctx, "99999"); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("task get missing: %v", err)
	}
	if err := s.Tasks().Update(ctx, &flow.Task{ID: "bad"}); !errors.Is(err, flow.ErrNotFound) {
		t.Fatalf("task update bad: %v", err)
	}

	task1 := &flow.Task{
		InstanceID:      inst.ID,
		NodeID:          "approve1",
		TokenID:         tk.ID,
		Name:            "Approve Expense",
		Assignee:        "10",
		TenantID:        "300",
		CandidateGroups: []string{"finance", "hr"},
		Status:          flow.TaskPending,
		DueAt:           &past,
		CreatedAt:       now,
	}
	if err := s.Tasks().Save(ctx, task1); err != nil {
		t.Fatalf("save task1: %v", err)
	}
	gotTask, err := s.Tasks().Get(ctx, task1.ID)
	if err != nil {
		t.Fatalf("get task1: %v", err)
	}
	if gotTask.InstanceID != inst.ID || gotTask.Name != "Approve Expense" || len(gotTask.CandidateGroups) != 2 {
		t.Fatalf("gotTask mismatch: %+v", gotTask)
	}

	// Unclaimed group task
	task2 := &flow.Task{
		InstanceID:      inst.ID,
		NodeID:          "approve1",
		TokenID:         tk.ID,
		Name:            "Claim Me",
		TenantID:        "300",
		CandidateGroups: []string{"finance"},
		Status:          flow.TaskPending,
		CreatedAt:       now,
	}
	if err := s.Tasks().Save(ctx, task2); err != nil {
		t.Fatalf("save task2: %v", err)
	}

	if list, err := s.Tasks().ListByInstance(ctx, inst.ID); err != nil || len(list) != 2 {
		t.Fatalf("tasks ListByInstance = %d, %v", len(list), err)
	}
	if list, err := s.Tasks().ListByToken(ctx, tk.ID); err != nil || len(list) != 2 {
		t.Fatalf("tasks ListByToken = %d, %v", len(list), err)
	}
	if list, err := s.Tasks().ListPendingByAssignee(ctx, "300", "10"); err != nil || len(list) != 1 {
		t.Fatalf("tasks ListPendingByAssignee = %d, %v", len(list), err)
	}
	if list, err := s.Tasks().ListUnclaimedByGroups(ctx, "300", []string{"finance"}); err != nil || len(list) != 1 {
		t.Fatalf("tasks ListUnclaimedByGroups = %d, %v", len(list), err)
	}
	if list, err := s.Tasks().ListDue(ctx, now); err != nil || len(list) != 1 {
		t.Fatalf("tasks ListDue = %d, %v", len(list), err)
	}

	// Update task1: set fields, then clear optional fields
	task1.Status = flow.TaskApproved
	task1.Outcome = flow.OutcomeApprove
	task1.Comment = "ok"
	task1.EndedAt = &now
	if err := s.Tasks().Update(ctx, task1); err != nil {
		t.Fatalf("update task1 set: %v", err)
	}
	task1.Assignee = ""
	task1.Outcome = ""
	task1.Comment = ""
	task1.CandidateGroups = nil
	task1.DueAt = nil
	task1.EndedAt = nil
	if err := s.Tasks().Update(ctx, task1); err != nil {
		t.Fatalf("update task1 clear: %v", err)
	}

	// Delete token
	if err := s.Tokens().Delete(ctx, tk.ID); err != nil {
		t.Fatalf("delete token: %v", err)
	}

	// ===================== History =====================
	if err := s.History().Append(ctx, &flow.HistoryEvent{
		InstanceID: "99999", Type: flow.EventProcessStarted, CreatedAt: now,
	}); err == nil {
		t.Fatalf("expected history append error for missing instance")
	}
	events := []*flow.HistoryEvent{
		{InstanceID: inst.ID, Type: flow.EventProcessStarted, ActorID: "10", CreatedAt: now},
		{InstanceID: inst.ID, NodeID: "approve1", Type: flow.EventTaskCompleted, ActorID: "11", Payload: flow.Vars{"outcome": flow.OutcomeApprove, "comment": "lgtm"}, CreatedAt: now},
		{InstanceID: inst.ID, NodeID: "approve1", Type: flow.EventTaskCompleted, ActorID: "12", Payload: flow.Vars{"outcome": flow.OutcomeReject, "comment": "no"}, CreatedAt: now},
		{InstanceID: inst.ID, NodeID: "approve1", Type: flow.EventTaskCompleted, ActorID: "12", Payload: flow.Vars{"outcome": "other"}, CreatedAt: now},
		{InstanceID: inst.ID, Type: flow.EventProcessEnded, CreatedAt: now},
		{InstanceID: inst.ID, Type: flow.EventTokenMoved, CreatedAt: now},
	}
	for _, ev := range events {
		if err := s.History().Append(ctx, ev); err != nil {
			t.Fatalf("history append %s: %v", ev.Type, err)
		}
	}
	if err := s.AppendAuditLog(ctx, 300, 10, iidInt, "approve1", workflowlog.LogActionForward, "fwd"); err != nil {
		t.Fatalf("AppendAuditLog forward: %v", err)
	}
	if err := s.AppendAuditLog(ctx, 300, 10, iidInt, "", workflowlog.LogActionWithdraw, "withdraw"); err != nil {
		t.Fatalf("AppendAuditLog withdraw: %v", err)
	}

	hist, err := s.History().ListByInstance(ctx, inst.ID)
	if err != nil {
		t.Fatalf("history ListByInstance: %v", err)
	}
	if len(hist) != 5 {
		t.Fatalf("expected 5 history events, got %d", len(hist))
	}
}
