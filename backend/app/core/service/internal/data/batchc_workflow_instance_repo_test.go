package data

import (
	"context"
	"errors"
	"testing"

	"github.com/tx7do/go-utils/mapper"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent"
	"go-wind-oa/app/core/service/internal/data/ent/workflowinstance"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func newBatchCWorkflowInstanceRepo(t *testing.T) (*WorkflowInstanceRepo, *ent.Client) {
	t.Helper()
	ec := newPagingTestClient(t)
	repo := &WorkflowInstanceRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
		mapper:    mapper.NewCopierMapper[oaV1.WorkflowInstance, ent.WorkflowInstance](),
		instanceStatusConverter: mapper.NewEnumTypeConverter[oaV1.WorkflowInstance_InstanceStatus, workflowinstance.InstanceStatus](
			oaV1.WorkflowInstance_InstanceStatus_name, oaV1.WorkflowInstance_InstanceStatus_value,
		),
	}
	repo.init()
	return repo, ec.Client()
}

func TestBatchCWorkflowInstanceRepoHelpers(t *testing.T) {
	if got := stripFlowReservedKeys(`{"a":1}`); got != `{"a":1}` {
		t.Fatalf("stripFlowReservedKeys no prefix = %q", got)
	}
	if got := stripFlowReservedKeys(`not-json flow:x`); got != `not-json flow:x` {
		t.Fatalf("stripFlowReservedKeys invalid json = %q", got)
	}
	if got := stripFlowReservedKeys(`{"a":"flow:in_val"}`); got != `{"a":"flow:in_val"}` {
		t.Fatalf("stripFlowReservedKeys value only = %q", got)
	}
	if got := stripFlowReservedKeys(`{"a":1,"flow:join":2}`); got != `{"a":1}` {
		t.Fatalf("stripFlowReservedKeys stripped = %q", got)
	}

	if instanceStatusLabel(nil) != "" {
		t.Fatalf("instanceStatusLabel(nil) should be empty")
	}
	p := workflowinstance.InstanceStatusPending
	a := workflowinstance.InstanceStatusApproved
	r := workflowinstance.InstanceStatusRejected
	w := workflowinstance.InstanceStatusWithdrawn
	s := workflowinstance.InstanceStatusSuspended
	if instanceStatusLabel(&p) != "进行中" ||
		instanceStatusLabel(&a) != "已通过" ||
		instanceStatusLabel(&r) != "已驳回" ||
		instanceStatusLabel(&w) != "已撤回" ||
		instanceStatusLabel(&s) != "" {
		t.Fatalf("instanceStatusLabel mismatch")
	}
}

func TestBatchCWorkflowInstanceRepoCRUDAndTxn(t *testing.T) {
	repo, client := newBatchCWorkflowInstanceRepo(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	const tid = int64(8301)

	def, err := client.WorkflowDefinition.Create().
		SetTenantID(tid).SetCode("inst_wf").SetVersion(1).SetNodeConfig(batchCV2NodeConfig).Save(ctx)
	if err != nil {
		t.Fatalf("seed def: %v", err)
	}

	// Missing errors
	if _, err := repo.GetState(ctx, 99999, tid); err == nil {
		t.Fatalf("expected error for missing GetState")
	}
	if _, _, _, err := repo.GetMeta(ctx, 99999, tid); err == nil {
		t.Fatalf("expected error for missing GetMeta")
	}
	if _, err := repo.GetFormData(ctx, 99999, tid); err == nil {
		t.Fatalf("expected error for missing GetFormData")
	}

	// Create
	instID, err := repo.Create(ctx, tid, 10, def.ID, `{"days":3,"flow:tmp":1}`, "LEAVE", 701)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	active, err := repo.GetState(ctx, instID, tid)
	if err != nil || !active {
		t.Fatalf("GetState active = %v, %v", active, err)
	}
	creator, btype, bid, err := repo.GetMeta(ctx, instID, tid)
	if err != nil || creator != 10 || btype != "LEAVE" || bid != 701 {
		t.Fatalf("GetMeta mismatch: creator=%d btype=%s bid=%d err=%v", creator, btype, bid, err)
	}
	fd, err := repo.GetFormData(ctx, instID, tid)
	if err != nil || fd != `{"days":3}` {
		t.Fatalf("GetFormData = %q, %v", fd, err)
	}

	// Seed a suspended token on instID to exercise suspended inference in ListByCreator
	if _, err := client.WorkflowToken.Create().
		SetInstanceID(instID).SetNodeID("call1").SetChildInstanceID(999).Save(ctx); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	// CreateWithTx via Txn (commit)
	var txInstID int64
	if err := repo.Txn(ctx, func(tx *ent.Tx) error {
		var cerr error
		txInstID, cerr = repo.CreateWithTx(ctx, tx, tid, 10, def.ID, `{}`, "LEAVE", 702)
		if cerr != nil {
			return cerr
		}
		approved := oaV1.WorkflowInstance_APPROVED
		return repo.UpdateStatusWithTx(ctx, tx, txInstID, tid, &approved)
	}); err != nil {
		t.Fatalf("Txn commit: %v", err)
	}

	// Txn rollback
	sentinel := errors.New("abort tx")
	if err := repo.Txn(ctx, func(tx *ent.Tx) error {
		if _, err := repo.CreateWithTx(ctx, tx, tid, 10, def.ID, `{}`, "LEAVE", 703); err != nil {
			return err
		}
		return sentinel
	}); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel err, got %v", err)
	}

	// ListByCreator (no paging and paged with page<1)
	items, total, err := repo.ListByCreator(ctx, tid, 10, 0, 0)
	if err != nil || total != 2 || len(items) != 2 {
		t.Fatalf("ListByCreator no-paging: total=%d len=%d err=%v", total, len(items), err)
	}
	foundSuspended := false
	for _, it := range items {
		if it.GetInstanceId() == instID && it.GetInstanceStatus() == oaV1.WorkflowInstance_SUSPENDED {
			foundSuspended = true
		}
	}
	if !foundSuspended {
		t.Fatalf("expected instID %d inferred as SUSPENDED", instID)
	}
	items, total, err = repo.ListByCreator(ctx, tid, 10, 0, 1)
	if err != nil || total != 2 || len(items) != 1 {
		t.Fatalf("ListByCreator paged: total=%d len=%d err=%v", total, len(items), err)
	}

	// UpdateStatus
	rejected := oaV1.WorkflowInstance_REJECTED
	if err := repo.UpdateStatus(ctx, instID, tid, &rejected); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	active, err = repo.GetState(ctx, instID, tid)
	if err != nil || active {
		t.Fatalf("expected inactive after REJECTED, got %v, %v", active, err)
	}
}
