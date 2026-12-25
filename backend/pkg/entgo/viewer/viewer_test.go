package viewer

import (
	"context"
	"testing"

	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
)

func TestSystemViewer(t *testing.T) {
	ctx := NewSystemViewerContext(context.Background())
	vc, ok := viewer.FromContext(ctx)
	if !ok || vc == nil {
		t.Fatal("expected viewer in context")
	}
	if !vc.IsSystemContext() || !vc.IsPlatformContext() || vc.IsTenantContext() {
		t.Fatalf("unexpected system viewer flags: sys=%v plat=%v tenant=%v",
			vc.IsSystemContext(), vc.IsPlatformContext(), vc.IsTenantContext())
	}
	if vc.UserID() != 0 || vc.TenantID() != 0 || vc.OrgUnitID() != 0 {
		t.Fatalf("expected zero IDs")
	}
	if !vc.HasPermission("read", "user") || vc.ShouldAudit() {
		t.Fatal("unexpected permission/audit flags")
	}
	if vc.TraceID() != "" || len(vc.Permissions()) != 0 || len(vc.Roles()) != 0 || len(vc.DataScope()) != 0 {
		t.Fatal("expected empty slices/trace")
	}
}

func TestUserViewer(t *testing.T) {
	uv := NewUserViewer(10, 2, 5, "trace-1", identityV1.DataScope_ALL)
	if uv.UserID() != 10 || uv.TenantID() != 2 || uv.OrgUnitID() != 5 || uv.TraceID() != "trace-1" {
		t.Fatalf("unexpected user viewer fields")
	}
	if !uv.IsTenantContext() || uv.IsPlatformContext() || uv.IsSystemContext() {
		t.Fatalf("unexpected tenant viewer flags")
	}
	if uv.HasPermission("read", "user") || uv.ShouldAudit() {
		t.Fatal("unexpected user viewer permission/audit")
	}

	plat := NewUserViewerWithDataScopes(1, 0, 0, "", []viewer.DataScope{{ScopeType: viewer.ScopeTypeAll}})
	if !plat.IsPlatformContext() || plat.IsTenantContext() {
		t.Fatal("tenant_id=0 should be platform context")
	}
}

func TestConvertDataScope(t *testing.T) {
	if got := ConvertDataScope(identityV1.DataScope_ALL); got.ScopeType != viewer.ScopeTypeAll {
		t.Fatalf("ALL -> %v", got)
	}
	if got := ConvertDataScope(identityV1.DataScope_SELF); got.ScopeType != viewer.ScopeTypeSelf {
		t.Fatalf("SELF -> %v", got)
	}
	if got := ConvertDataScope(identityV1.DataScope_UNIT_ONLY); got.ScopeType != viewer.ScopeTypeUnit {
		t.Fatalf("UNIT_ONLY -> %v", got)
	}
}
