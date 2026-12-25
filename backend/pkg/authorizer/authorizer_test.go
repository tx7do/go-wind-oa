package authorizer

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	authzEngine "github.com/tx7do/kratos-authz/engine"
	"github.com/tx7do/kratos-authz/engine/casbin"
)

type fakeProvider struct {
	data PermissionDataMap
	err  error
}

func (f *fakeProvider) ProvideModels(_ string) ModelDataMap {
	return nil
}

func (f *fakeProvider) ProvidePolicies(_ context.Context) (PermissionDataMap, error) {
	return f.data, f.err
}

// 回归 Bug #8：NewAuthorizer(nil, ...) 不得 panic；ResetPolicies 在 engine==nil 时返回错误
func TestNewAuthorizer_NilContextAndNilEngine(t *testing.T) {
	a := NewAuthorizer(nil, &fakeProvider{})
	if a == nil {
		t.Fatal("expected non-nil Authorizer")
	}
	if a.Engine() != nil {
		t.Fatalf("expected nil engine, got %v", a.Engine())
	}
	if err := a.ResetPolicies(context.Background()); err == nil {
		t.Fatal("expected error when resetting policies with nil engine")
	}
}

func TestAuthorizer_GeneratePolicies(t *testing.T) {
	a := &Authorizer{log: log.NewHelper(log.DefaultLogger)}
	data := PermissionDataMap{
		"admin": {
			{Path: "/admin/v1/users", Method: "GET", Domain: "1"},
			{Path: "/admin/v1/roles", Method: "POST", Domain: "1"},
		},
	}

	casbinPolicies, err := a.generateCasbinPolicies(data)
	if err != nil {
		t.Fatalf("generateCasbinPolicies failed: %v", err)
	}
	rules, ok := casbinPolicies["policies"].([]casbin.PolicyRule)
	if !ok || len(rules) != 2 {
		t.Fatalf("unexpected casbin rules: %+v", casbinPolicies["policies"])
	}
	if rules[0].V0 != "admin" || rules[0].V3 != "1" {
		t.Fatalf("unexpected first rule: %+v", rules[0])
	}

	opaPolicies, err := a.generateOpaPolicies(data)
	if err != nil {
		t.Fatalf("generateOpaPolicies failed: %v", err)
	}
	if _, exists := opaPolicies["admin"]; !exists {
		t.Fatalf("missing admin key in OPA policies: %+v", opaPolicies)
	}
	var _ authzEngine.PolicyMap = opaPolicies
}

func TestAuthorizer_ResetPoliciesNoop(t *testing.T) {
	a := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: &fakeProvider{data: PermissionDataMap{}},
	}
	a.engine = a.newEngineNoop(context.Background())
	if a.engine == nil {
		t.Fatal("expected noop engine")
	}
	if err := a.ResetPolicies(context.Background()); err != nil {
		t.Fatalf("noop ResetPolicies failed: %v", err)
	}
}
