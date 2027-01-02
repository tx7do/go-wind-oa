package data

import (
	"context"
	"testing"

	"github.com/tx7do/go-utils/mapper"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/workflowtask"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func newBatchCWorkflowTaskRepo(t *testing.T) (*WorkflowTaskRepo, *ent.Client) {
	t.Helper()
	ec := newPagingTestClient(t)
	repo := &WorkflowTaskRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
		mapper:    mapper.NewCopierMapper[oaV1.WorkflowTask, ent.WorkflowTask](),
		taskStatusConverter: mapper.NewEnumTypeConverter[oaV1.WorkflowTask_TaskStatus, workflowtask.TaskStatus](
			oaV1.WorkflowTask_TaskStatus_name, oaV1.WorkflowTask_TaskStatus_value,
		),
	}
	repo.init()
	return repo, ec.Client()
}

func seedBatchCWorkflowDefAndInst(t *testing.T, ctx context.Context, c *ent.Client, tid int64) (int64, int64) {
	t.Helper()
	def, err := c.WorkflowDefinition.Create().
		SetTenantID(tid).
		SetCode("wf_code").
		SetVersion(1).
		SetNodeConfig(batchCV2NodeConfig).
		Save(ctx)
	if err != nil {
		t.Fatalf("seed def: %v", err)
	}
	inst, err := c.WorkflowInstance.Create().
		SetTenantID(tid).
		SetDefinitionID(def.ID).
		SetCreatedBy(1).
		Save(ctx)
	if err != nil {
		t.Fatalf("seed inst: %v", err)
	}
	return def.ID, inst.ID
}

func TestBatchCWorkflowTaskRepoCRUDAndQueries(t *testing.T) {
	repo, client := newBatchCWorkflowTaskRepo(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	const tid = int64(8101)
	_, instID := seedBatchCWorkflowDefAndInst(t, ctx, client, tid)

	// GetState not found
	if _, _, _, _, err := repo.GetState(ctx, 99999, tid); err == nil {
		t.Fatalf("expected error for missing task GetState")
	}

	// Create tasks
	t1, err := repo.Create(ctx, tid, 1, instID, "n1", 10)
	if err != nil {
		t.Fatalf("Create t1: %v", err)
	}
	t2, err := repo.Create(ctx, tid, 1, instID, "n1", 10)
	if err != nil {
		t.Fatalf("Create t2: %v", err)
	}
	t3, err := repo.Create(ctx, tid, 1, instID, "n2", 20)
	if err != nil {
		t.Fatalf("Create t3: %v", err)
	}

	// GetState
	assignee, pending, gotInstID, nodeID, err := repo.GetState(ctx, t1, tid)
	if err != nil {
		t.Fatalf("GetState: %v", err)
	}
	if assignee != 10 || !pending || gotInstID != instID || nodeID != "n1" {
		t.Fatalf("GetState mismatch: assignee=%d pending=%v inst=%d node=%s", assignee, pending, gotInstID, nodeID)
	}

	// ListPendingByAssignee (with and without paging, page < 1)
	items, total, err := repo.ListPendingByAssignee(ctx, tid, 10, 0, 0)
	if err != nil || total != 2 || len(items) != 2 {
		t.Fatalf("ListPendingByAssignee no-paging: total=%d len=%d err=%v", total, len(items), err)
	}
	items, total, err = repo.ListPendingByAssignee(ctx, tid, 10, 0, 1)
	if err != nil || total != 2 || len(items) != 1 {
		t.Fatalf("ListPendingByAssignee paged: total=%d len=%d err=%v", total, len(items), err)
	}

	// GetDetailByAssignee
	dto, detailInstID, err := repo.GetDetailByAssignee(ctx, t1, tid, 10)
	if err != nil || dto == nil || detailInstID != instID {
		t.Fatalf("GetDetailByAssignee: dto=%v inst=%d err=%v", dto, detailInstID, err)
	}
	if _, _, err := repo.GetDetailByAssignee(ctx, t1, tid, 999); err == nil {
		t.Fatalf("expected not found for wrong assignee")
	}

	// ListPendingAssigneesByInstance & HasPendingByInstance
	assignees, err := repo.ListPendingAssigneesByInstance(ctx, tid, instID)
	if err != nil || len(assignees) != 3 {
		t.Fatalf("ListPendingAssigneesByInstance: %v err=%v", assignees, err)
	}
	has, err := repo.HasPendingByInstance(ctx, tid, instID)
	if err != nil || !has {
		t.Fatalf("HasPendingByInstance = %v err=%v", has, err)
	}

	// ListAllPendingWithAge
	allPending, err := repo.ListAllPendingWithAge(ctx)
	if err != nil || len(allPending) != 3 {
		t.Fatalf("ListAllPendingWithAge = %d err=%v", len(allPending), err)
	}

	// UpdateAssignee, MarkReminded, MarkEscalated
	if err := repo.UpdateAssignee(ctx, t3, tid, 30); err != nil {
		t.Fatalf("UpdateAssignee: %v", err)
	}
	if err := repo.MarkReminded(ctx, t3, tid); err != nil {
		t.Fatalf("MarkReminded: %v", err)
	}
	if err := repo.MarkEscalated(ctx, t3, tid); err != nil {
		t.Fatalf("MarkEscalated: %v", err)
	}

	// UpdateStatus
	approved := oaV1.WorkflowTask_APPROVED
	if err := repo.UpdateStatus(ctx, t1, tid, &approved); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}

	// ListNodeTaskStatuses
	statuses, err := repo.ListNodeTaskStatuses(ctx, tid, instID, "n1")
	if err != nil || len(statuses) != 2 {
		t.Fatalf("ListNodeTaskStatuses = %v err=%v", statuses, err)
	}

	// CancelPendingByInstanceNode (with excludeTaskID)
	if err := repo.CancelPendingByInstanceNode(ctx, tid, instID, "n1", t2); err != nil {
		t.Fatalf("CancelPendingByInstanceNode exclude: %v", err)
	}
	if err := repo.CancelPendingByInstanceNode(ctx, tid, instID, "n1", 0); err != nil {
		t.Fatalf("CancelPendingByInstanceNode all: %v", err)
	}

	// CancelAllPendingByInstance
	if err := repo.CancelAllPendingByInstance(ctx, tid, instID); err != nil {
		t.Fatalf("CancelAllPendingByInstance: %v", err)
	}
	has, err = repo.HasPendingByInstance(ctx, tid, instID)
	if err != nil || has {
		t.Fatalf("expected no pending after CancelAllPendingByInstance, got %v err=%v", has, err)
	}

	// CancelAllByInstanceNode
	if err := repo.CancelAllByInstanceNode(ctx, tid, instID, "n1"); err != nil {
		t.Fatalf("CancelAllByInstanceNode: %v", err)
	}
}

func TestBatchCWorkflowTaskRepoTxMethods(t *testing.T) {
	repo, client := newBatchCWorkflowTaskRepo(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	const tid = int64(8102)
	_, instID := seedBatchCWorkflowDefAndInst(t, ctx, client, tid)

	tx, err := client.Tx(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}

	t1, err := repo.CreateWithTx(ctx, tx, tid, 1, instID, "n1", 10)
	if err != nil {
		t.Fatalf("CreateWithTx t1: %v", err)
	}
	t2, err := repo.CreateWithTx(ctx, tx, tid, 1, instID, "n1", 11)
	if err != nil {
		t.Fatalf("CreateWithTx t2: %v", err)
	}
	if err := repo.UpdateAssigneeWithTx(ctx, tx, t1, tid, 12); err != nil {
		t.Fatalf("UpdateAssigneeWithTx: %v", err)
	}
	approved := oaV1.WorkflowTask_APPROVED
	if err := repo.UpdateStatusWithTx(ctx, tx, t1, tid, &approved); err != nil {
		t.Fatalf("UpdateStatusWithTx: %v", err)
	}
	if err := repo.CancelPendingByInstanceNodeWithTx(ctx, tx, tid, instID, "n1", t2); err != nil {
		t.Fatalf("CancelPendingByInstanceNodeWithTx: %v", err)
	}
	if err := repo.CancelAllPendingByInstanceWithTx(ctx, tx, tid, instID); err != nil {
		t.Fatalf("CancelAllPendingByInstanceWithTx: %v", err)
	}
	if err := repo.CancelAllByInstanceNodeWithTx(ctx, tx, tid, instID, "n1"); err != nil {
		t.Fatalf("CancelAllByInstanceNodeWithTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit tx: %v", err)
	}
}
