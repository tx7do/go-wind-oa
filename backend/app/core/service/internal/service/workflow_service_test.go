package service

import (
	"context"
	"errors"
	"testing"

	kratosErrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-wind-flow/flow"


	appViewer "go-wind-oa/pkg/entgo/viewer"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"

	"github.com/tx7do/go-crud/viewer"
)

// ===================== 可退回节点计算（反向 BFS） =====================

func node(id, name string, typ flow.NodeType) *flow.Node {
	return &flow.Node{ID: id, Name: name, Type: typ}
}

func defWith(nodes []*flow.Node, edges [][2]string) *flow.Definition {
	d := &flow.Definition{Nodes: make(map[string]*flow.Node, len(nodes))}
	for _, n := range nodes {
		d.Nodes[n.ID] = n
	}
	for _, e := range edges {
		d.Edges = append(d.Edges, &flow.Edge{From: e[0], To: e[1]})
	}
	return d
}

func ids(items []*oaV1.ReturnableNode) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.NodeId)
	}
	return out
}

func sameSet(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	set := make(map[string]int, len(want))
	for _, w := range want {
		set[w]++
	}
	for _, g := range got {
		if set[g] == 0 {
			return false
		}
		set[g]--
	}
	return true
}

func TestReturnableUserTasksLinear(t *testing.T) {
	// start → t1 → t2 → end：t2 的可退回集只有 t1。
	def := defWith(
		[]*flow.Node{
			node("start", "开始", flow.NodeStartEvent),
			node("t1", "一级审批", flow.NodeUserTask),
			node("t2", "二级审批", flow.NodeUserTask),
			node("end", "结束", flow.NodeEndEvent),
		},
		[][2]string{{"start", "t1"}, {"t1", "t2"}, {"t2", "end"}},
	)
	got := ids(returnableUserTasks(def, "t2"))
	if !sameSet(got, "t1") {
		t.Fatalf("linear t2 = %v, want [t1]", got)
	}
	if got := ids(returnableUserTasks(def, "t1")); len(got) != 0 {
		t.Fatalf("linear t1 = %v, want empty", got)
	}
}

func TestReturnableUserTasksThroughGateway(t *testing.T) {
	// start → t1 → gw →(t2 / t3)→ end：网关不是 userTask，
	// 两条支路的可退回集都应穿透网关只含 t1。
	gw := node("gw", "条件网关", flow.NodeExclusiveGateway)
	def := defWith(
		[]*flow.Node{
			node("start", "开始", flow.NodeStartEvent),
			node("t1", "初审", flow.NodeUserTask),
			gw,
			node("t2", "分支A审批", flow.NodeUserTask),
			node("t3", "分支B审批", flow.NodeUserTask),
			node("end", "结束", flow.NodeEndEvent),
		},
		[][2]string{
			{"start", "t1"}, {"t1", "gw"},
			{"gw", "t2"}, {"gw", "t3"},
			{"t2", "end"}, {"t3", "end"},
		},
	)
	for _, cur := range []string{"t2", "t3"} {
		got := ids(returnableUserTasks(def, cur))
		if !sameSet(got, "t1") {
			t.Fatalf("%s = %v, want [t1]", cur, got)
		}
	}
}

func TestReturnableUserTasksDiamond(t *testing.T) {
	// t0 → t1 → t2 → t3 串联多级：t3 的可退回集含全部上游 userTask。
	def := defWith(
		[]*flow.Node{
			node("t0", "发起", flow.NodeUserTask),
			node("t1", "一级", flow.NodeUserTask),
			node("t2", "二级", flow.NodeUserTask),
			node("t3", "三级", flow.NodeUserTask),
		},
		[][2]string{{"t0", "t1"}, {"t1", "t2"}, {"t2", "t3"}},
	)
	got := ids(returnableUserTasks(def, "t3"))
	if !sameSet(got, "t0", "t1", "t2") {
		t.Fatalf("diamond t3 = %v, want [t0 t1 t2]", got)
	}
	// 自身不可作为退回目标。
	for _, g := range got {
		if g == "t3" {
			t.Fatal("current node must not be its own returnable target")
		}
	}
}

func TestReturnableUserTasksCycleSafe(t *testing.T)	{
	// 环形边（t1→t2→t1）不应死循环；seen 集合剪枝。
	def := defWith(
		[]*flow.Node{
			node("t1", "A", flow.NodeUserTask),
			node("t2", "B", flow.NodeUserTask),
		},
		[][2]string{{"t1", "t2"}, {"t2", "t1"}},
	)
	got := ids(returnableUserTasks(def, "t2"))
	if !sameSet(got, "t1") {
		t.Fatalf("cycle t2 = %v, want [t1]", got)
	}
}

func TestReturnableUserTasksToleratesDanglingEdge(t *testing.T) {
	// 边指向不存在的节点：只跳过，不 panic、不影响其余结果。
	def := defWith(
		[]*flow.Node{
			node("t1", "一级", flow.NodeUserTask),
			node("t2", "二级", flow.NodeUserTask),
		},
		[][2]string{{"t1", "t2"}, {"ghost", "t2"}, {"t1", "ghost"}},
	)
	got := ids(returnableUserTasks(def, "t2"))
	if !sameSet(got, "t1") {
		t.Fatalf("dangling = %v, want [t1]", got)
	}
}

func TestReturnableUserTasksEmptyEdges(t *testing.T) {
	def := defWith([]*flow.Node{node("t1", "仅有的", flow.NodeUserTask)}, nil)
	if got := returnableUserTasks(def, "t1"); len(got) != 0 {
		t.Fatalf("no edges = %v, want empty", got)
	}
}

func TestReturnableNodeCarriesName(t *testing.T) {
	def := defWith(
		[]*flow.Node{
			node("t1", "总监审批", flow.NodeUserTask),
			node("t2", "二级", flow.NodeUserTask),
		},
		[][2]string{{"t1", "t2"}},
	)
	got := returnableUserTasks(def, "t2")
	if len(got) != 1 || got[0].NodeName != "总监审批" {
		t.Fatalf("got = %+v, want name 总监审批", got)
	}
}

// ===================== 引擎错误映射 =====================

func newWorkflowServiceForTest() *WorkflowService {
	return &WorkflowService{log: log.NewHelper(log.DefaultLogger)}
}

func TestMapFlowError(t *testing.T) {
	s := newWorkflowServiceForTest()

	cases := []struct {
		name string
		in   error
		want *kratosErrors.Error
	}{
		{"not found", flow.ErrNotFound, oaV1.ErrorNotFound("x")},
		{"invalid state", flow.ErrInvalidState, oaV1.ErrorConflict("x")},
		{"forbidden", flow.ErrForbidden, oaV1.ErrorForbidden("x")},
		{"invalid definition", flow.ErrInvalidDefinition, oaV1.ErrorBadRequest("x")},
		{"expression", flow.ErrExpression, oaV1.ErrorBadRequest("x")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := s.mapFlowError(c.in)
			if !errors.Is(got, c.want) {
				t.Fatalf("mapFlowError(%v) = %v (%T), want reason %s", c.in, got, got, c.want.Reason)
			}
		})
	}

	if got := s.mapFlowError(nil); got != nil {
		t.Fatalf("mapFlowError(nil) = %v, want nil", got)
	}
	// 未知错误原样透传。
	sentinel := errors.New("boom")
	if got := s.mapFlowError(sentinel); !errors.Is(got, sentinel) {
		t.Fatalf("mapFlowError(unknown) = %v, want passthrough", got)
	}
	// 包裹的哨兵错误也能识别（%w 链）。
	wrapped := errors.Join(context.Canceled, flow.ErrNotFound)
	if !errors.Is(s.mapFlowError(wrapped), oaV1.ErrorNotFound("x")) {
		t.Fatal("wrapped ErrNotFound should map to NotFound")
	}
}

// ===================== viewer 上下文提取 =====================

func TestCallerFromContext(t *testing.T) {
	// 正常：带租户与用户的 viewer。
	ctx := viewer.WithContext(context.Background(),
		appViewer.NewUserViewer(7, 3, 0, "", identityV1.DataScope_ALL))
	tid, uid, ok := callerFromContext(ctx)
	if !ok || tid != 3 || uid != 7 {
		t.Fatalf("callerFromContext = (%d,%d,%v), want (3,7,true)", tid, uid, ok)
	}

	// 无 viewer：fail-closed。
	if _, _, ok := callerFromContext(context.Background()); ok {
		t.Fatal("no viewer should fail-closed")
	}

	// uid=0（SystemViewer）：fail-closed（发起/审批类操作必须真实用户）。
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	if _, uid, ok := callerFromContext(sysCtx); ok || uid != 0 {
		t.Fatalf("system viewer = uid %d ok %v, want uid=0 fail-closed", uid, ok)
	}
}

// ===================== 定义导入校验（错误路径不触仓储） =====================

func TestImportWorkflowDefinitionRejectsInvalidInput(t *testing.T) {
	s := newWorkflowServiceForTest() // 仓储为 nil：合法输入才会触仓储，本表全部应在校验层被拒
	validGraph := `{"version":2,"nodes":[{"id":"start","type":"startEvent"},{"id":"end","type":"endEvent"}],"edges":[{"from":"start","to":"end"}]}`

	cases := []struct {
		name    string
		content string
	}{
		{"非 JSON", `not-json`},
		{"缺 code", `{"version":1,"nodeConfig":"` + validGraph + `"}`},
		{"版本为 0", `{"code":"LEAVE","version":0,"nodeConfig":"` + validGraph + `"}`},
		{"版本为负", `{"code":"LEAVE","version":-1,"nodeConfig":"` + validGraph + `"}`},
		{"缺 nodeConfig", `{"code":"LEAVE","version":2}`},
		{"nodeConfig 非法图", `{"code":"LEAVE","version":2,"nodeConfig":"not-a-graph"}`},
		{"nodeConfig 空对象", `{"code":"LEAVE","version":2,"nodeConfig":"{}"}`},
	}
	// 带租户上下文：通过 viewer 门禁后，非法载荷应在校验层被拒（不触 nil 仓储）。
	ctx := viewer.WithContext(context.Background(),
		appViewer.NewUserViewer(7, 3, 0, "", identityV1.DataScope_ALL))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.ImportWorkflowDefinition(ctx,
				&oaV1.ImportWorkflowDefinitionRequest{Content: c.content})
			if err == nil {
				t.Fatal("expected rejection, got nil error")
			}
			if !errors.Is(err, oaV1.ErrorBadRequest("x")) {
				t.Fatalf("err = %v, want BadRequest", err)
			}
		})
	}
}

func TestExportWorkflowDefinitionRequiresViewer(t *testing.T) {
	s := newWorkflowServiceForTest()
	_, err := s.ExportWorkflowDefinition(context.Background(), &oaV1.GetWorkflowDefinitionRequest{QueryBy: &oaV1.GetWorkflowDefinitionRequest_Id{Id: 1}})
	if err == nil || !errors.Is(err, oaV1.ErrorForbidden("x")) {
		t.Fatalf("err = %v, want Forbidden (missing viewer)", err)
	}
}
