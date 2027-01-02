package authorizer

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	authzEngine "github.com/tx7do/kratos-authz/engine"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

type stubUnknownEngine struct {
	authzEngine.Engine
}

func (s *stubUnknownEngine) Name() string { return "unknown-engine" }

func TestNewAuthorizer_WithBootstrapConfig(t *testing.T) {
	newCtx := func(cfg *conf.Bootstrap) *bootstrap.Context {
		return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	}

	// No authz config -> nil engine
	a := NewAuthorizer(newCtx(&conf.Bootstrap{}), &fakeProvider{})
	require.NotNil(t, a)
	assert.Nil(t, a.Engine())

	// noop config
	aNoop := NewAuthorizer(newCtx(&conf.Bootstrap{
		Authz: &conf.Authorization{Type: "noop"},
	}), &fakeProvider{})
	require.NotNil(t, aNoop.Engine())
	assert.Equal(t, "noop", aNoop.Engine().Name())

	// casbin config
	aCasbin := NewAuthorizer(newCtx(&conf.Bootstrap{
		Authz: &conf.Authorization{Type: "casbin"},
	}), &fakeProvider{
		data: PermissionDataMap{
			"admin": {{Path: "/api/v1/users", Method: "GET", Domain: "1"}},
		},
	})
	require.NotNil(t, aCasbin.Engine())
	assert.Equal(t, "casbin", aCasbin.Engine().Name())
	require.NoError(t, aCasbin.ResetPolicies(context.Background()))

	// zanzibar (unimplemented -> nil)
	aZan := NewAuthorizer(newCtx(&conf.Bootstrap{
		Authz: &conf.Authorization{Type: "zanzibar"},
	}), &fakeProvider{})
	assert.Nil(t, aZan.Engine())

	// unknown type falls through to noop
	aDef := NewAuthorizer(newCtx(&conf.Bootstrap{
		Authz: &conf.Authorization{Type: "something-else"},
	}), &fakeProvider{})
	require.NotNil(t, aDef.Engine())
	assert.Equal(t, "noop", aDef.Engine().Name())
}

func TestAuthorizer_NewEngine_NilConfig(t *testing.T) {
	a := &Authorizer{log: log.NewHelper(log.DefaultLogger), provider: &fakeProvider{}}
	assert.Nil(t, a.newEngine(context.Background(), nil))
}

func TestAuthorizer_OPAEngineAndResetPolicies(t *testing.T) {
	// Missing model returns nil
	aMissing := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: &fakeProvider{},
	}
	assert.Nil(t, aMissing.newEngineOPA(context.Background()))

	// Valid minimal rego model
	regoProvider := &modelProvider{
		models: ModelDataMap{
			"rbac.rego": []byte("package authz.rbac\ndefault allow := false\n"),
		},
		data: PermissionDataMap{
			"admin": {{Path: "/api/v1/users", Method: "GET"}},
		},
	}
	aOPA := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: regoProvider,
	}
	aOPA.engine = aOPA.newEngine(context.Background(), &conf.Authorization{Type: "opa"})
	require.NotNil(t, aOPA.engine)
	assert.Equal(t, "opa", aOPA.engine.Name())
	_ = aOPA.ResetPolicies(context.Background())

	// Invalid rego model still logs init error without panicking
	badProvider := &modelProvider{
		models: ModelDataMap{
			"rbac.rego": []byte("this is not valid rego {{{"),
		},
	}
	aBad := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: badProvider,
	}
	assert.NotNil(t, aBad.newEngineOPA(context.Background()))
}

func TestAuthorizer_ResetPolicies_Errors(t *testing.T) {
	// Provider error
	a := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: &fakeProvider{err: errors.New("boom")},
	}
	a.engine = a.newEngineNoop(context.Background())
	require.Error(t, a.ResetPolicies(context.Background()))

	// Unknown engine
	aUnknown := &Authorizer{
		log:      log.NewHelper(log.DefaultLogger),
		provider: &fakeProvider{data: PermissionDataMap{}},
		engine:   &stubUnknownEngine{},
	}
	require.Error(t, aUnknown.ResetPolicies(context.Background()))
}

type modelProvider struct {
	models ModelDataMap
	data   PermissionDataMap
	err    error
}

func (m *modelProvider) ProvideModels(_ string) ModelDataMap {
	return m.models
}

func (m *modelProvider) ProvidePolicies(_ context.Context) (PermissionDataMap, error) {
	return m.data, m.err
}
