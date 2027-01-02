package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
)

type stubDiscovery struct{}

func (s *stubDiscovery) GetService(context.Context, string) ([]*registry.ServiceInstance, error) {
	return nil, nil
}

func (s *stubDiscovery) Watch(context.Context, string) (registry.Watcher, error) {
	return &stubWatcher{done: make(chan struct{})}, nil
}

type stubWatcher struct {
	done chan struct{}
}

func (w *stubWatcher) Next() ([]*registry.ServiceInstance, error) {
	<-w.done
	return nil, context.Canceled
}
func (w *stubWatcher) Stop() error {
	select {
	case <-w.done:
	default:
		close(w.done)
	}
	return nil
}

func newTestCtx(cfg *conf.Bootstrap) *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, cfg, log.DefaultLogger)
}

func TestNewClientType(t *testing.T) {
	assert.Equal(t, authenticationV1.ClientType_admin, NewClientType())
}

func TestNewAuthorizer(t *testing.T) {
	assert.NotNil(t, NewAuthorizer())
}

func TestNewRedisClient_NilConfig(t *testing.T) {
	cli, cleanup, err := NewRedisClient(newTestCtx(nil))
	require.NoError(t, err)
	assert.Nil(t, cli)
	require.NotNil(t, cleanup)
	cleanup()
}

func TestNewRedisClient_Miniredis(t *testing.T) {
	mr := miniredis.RunT(t)
	cfg := &conf.Bootstrap{
		Data: &conf.Data{
			Redis: &conf.Data_Redis{
				Addr: mr.Addr(),
			},
		},
	}

	cli, cleanup, err := NewRedisClient(newTestCtx(cfg))
	require.NoError(t, err)
	require.NotNil(t, cli)
	require.NotNil(t, cleanup)

	assert.NoError(t, cli.Ping(context.Background()).Err())

	// Also verify NewCaptcha works with the miniredis client.
	assert.NotNil(t, NewCaptcha(cli))

	cleanup()
}

func TestNewDiscovery(t *testing.T) {
	assert.Nil(t, NewDiscovery(newTestCtx(nil)))

	// Empty registry config fails discovery creation and returns nil.
	assert.Nil(t, NewDiscovery(newTestCtx(&conf.Bootstrap{})))

	// Unknown registry type also returns nil.
	assert.Nil(t, NewDiscovery(newTestCtx(&conf.Bootstrap{
		Registry: &conf.Registry{Type: "unsupported-registry-type"},
	})))
}

func TestNewMinIoClient(t *testing.T) {
	assert.NotPanics(t, func() {
		_ = NewMinIoClient(newTestCtx(&conf.Bootstrap{
			Oss: &conf.OSS{
				Minio: &conf.OSS_MinIO{
					Endpoint:  "127.0.0.1:9000",
					AccessKey: "ak",
					SecretKey: "sk",
				},
			},
		}))
	})
}

func TestNewDtmDriver(t *testing.T) {
	assert.NotPanics(t, func() {
		NewDtmDriver(&stubDiscovery{})
	})
}

func TestNewServiceClients(t *testing.T) {
	ctx := newTestCtx(&conf.Bootstrap{})
	disc := &stubDiscovery{}

	// Call every client constructor with both a stub discovery and nil discovery
	// to exercise both normal construction and error handling paths offline.
	constructors := []struct {
		name string
		fn   func(*bootstrap.Context, registry.Discovery) any
	}{
		{"Authentication", func(c *bootstrap.Context, r registry.Discovery) any { return NewAuthenticationServiceClient(c, r) }},
		{"UserCredential", func(c *bootstrap.Context, r registry.Discovery) any { return NewUserCredentialServiceClient(c, r) }},
		{"LoginPolicy", func(c *bootstrap.Context, r registry.Discovery) any { return NewLoginPolicyServiceClient(c, r) }},
		{"User", func(c *bootstrap.Context, r registry.Discovery) any { return NewUserServiceClient(c, r) }},
		{"Tenant", func(c *bootstrap.Context, r registry.Discovery) any { return NewTenantServiceClient(c, r) }},
		{"Role", func(c *bootstrap.Context, r registry.Discovery) any { return NewRoleServiceClient(c, r) }},
		{"OrgUnit", func(c *bootstrap.Context, r registry.Discovery) any { return NewOrgUnitServiceClient(c, r) }},
		{"Position", func(c *bootstrap.Context, r registry.Discovery) any { return NewPositionServiceClient(c, r) }},
		{"InternalMessageCategory", func(c *bootstrap.Context, r registry.Discovery) any { return NewInternalMessageCategoryServiceClient(c, r) }},
		{"InternalMessage", func(c *bootstrap.Context, r registry.Discovery) any { return NewInternalMessageServiceClient(c, r) }},
		{"Workflow", func(c *bootstrap.Context, r registry.Discovery) any { return NewWorkflowServiceClient(c, r) }},
		{"Leave", func(c *bootstrap.Context, r registry.Discovery) any { return NewLeaveServiceClient(c, r) }},
		{"Expense", func(c *bootstrap.Context, r registry.Discovery) any { return NewExpenseServiceClient(c, r) }},
		{"BusinessTrip", func(c *bootstrap.Context, r registry.Discovery) any { return NewBusinessTripServiceClient(c, r) }},
		{"Overtime", func(c *bootstrap.Context, r registry.Discovery) any { return NewOvertimeServiceClient(c, r) }},
		{"SealApplication", func(c *bootstrap.Context, r registry.Discovery) any { return NewSealApplicationServiceClient(c, r) }},
		{"Outing", func(c *bootstrap.Context, r registry.Discovery) any { return NewOutingServiceClient(c, r) }},
		{"Attendance", func(c *bootstrap.Context, r registry.Discovery) any { return NewAttendanceServiceClient(c, r) }},
		{"InternalMessageRecipient", func(c *bootstrap.Context, r registry.Discovery) any { return NewInternalMessageRecipientServiceClient(c, r) }},
		{"File", func(c *bootstrap.Context, r registry.Discovery) any { return NewFileServiceClient(c, r) }},
		{"PermissionGroup", func(c *bootstrap.Context, r registry.Discovery) any { return NewPermissionGroupServiceClient(c, r) }},
		{"Permission", func(c *bootstrap.Context, r registry.Discovery) any { return NewPermissionServiceClient(c, r) }},
		{"Api", func(c *bootstrap.Context, r registry.Discovery) any { return NewApiServiceClient(c, r) }},
		{"Menu", func(c *bootstrap.Context, r registry.Discovery) any { return NewMenuServiceClient(c, r) }},
		{"PermissionAuditLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewPermissionAuditLogServiceClient(c, r) }},
		{"PolicyEvaluationLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewPolicyEvaluationLogServiceClient(c, r) }},
		{"ApiAuditLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewApiAuditLogServiceClient(c, r) }},
		{"DataAccessAuditLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewDataAccessAuditLogServiceClient(c, r) }},
		{"LoginAuditLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewLoginAuditLogServiceClient(c, r) }},
		{"Plan", func(c *bootstrap.Context, r registry.Discovery) any { return NewPlanServiceClient(c, r) }},
		{"PlanModule", func(c *bootstrap.Context, r registry.Discovery) any { return NewPlanModuleServiceClient(c, r) }},
		{"PlanQuota", func(c *bootstrap.Context, r registry.Discovery) any { return NewPlanQuotaServiceClient(c, r) }},
		{"Mfa", func(c *bootstrap.Context, r registry.Discovery) any { return NewMfaServiceClient(c, r) }},
		{"RedisCacheMonitor", func(c *bootstrap.Context, r registry.Discovery) any { return NewRedisCacheMonitorServiceClient(c, r) }},
		{"Dashboard", func(c *bootstrap.Context, r registry.Discovery) any { return NewDashboardServiceClient(c, r) }},
		{"OperationAuditLog", func(c *bootstrap.Context, r registry.Discovery) any { return NewOperationAuditLogServiceClient(c, r) }},
		{"DictEntry", func(c *bootstrap.Context, r registry.Discovery) any { return NewDictEntryServiceClient(c, r) }},
		{"DictType", func(c *bootstrap.Context, r registry.Discovery) any { return NewDictTypeServiceClient(c, r) }},
		{"Language", func(c *bootstrap.Context, r registry.Discovery) any { return NewLanguageServiceClient(c, r) }},
		{"Task", func(c *bootstrap.Context, r registry.Discovery) any { return NewTaskServiceClient(c, r) }},
	}

	for _, tc := range constructors {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				_ = tc.fn(ctx, disc)
				_ = tc.fn(ctx, nil)
			})
		})
	}
}
