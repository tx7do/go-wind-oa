package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/attendancerecord"
	"go-wind-oa/app/core/service/internal/data/ent/workflowinstance"
	"go-wind-oa/app/core/service/internal/data/ent/workflowlog"
	"go-wind-oa/app/core/service/internal/data/ent/workflowtask"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestBatchB_AuditLogRepos(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	paging := &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)}

	t.Run("ApiAuditLogRepo", func(t *testing.T) {
		repo := NewApiAuditLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &auditV1.CreateApiAuditLogRequest{
			Data: &auditV1.ApiAuditLog{
				TenantId:   trans.Ptr(int64(1)),
				UserId:     trans.Ptr(int64(10)),
				Username:   trans.Ptr("alice"),
				HttpMethod: trans.Ptr("GET"),
				Path:       trans.Ptr("/api/v1/users"),
				Success:    trans.Ptr(true),
				StatusCode: trans.Ptr(uint32(200)),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "/api/v1/users", got.GetPath())
	})

	t.Run("DataAccessAuditLogRepo", func(t *testing.T) {
		repo := NewDataAccessAuditLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{
			Data: &auditV1.DataAccessAuditLog{
				TenantId:       trans.Ptr(int64(1)),
				UserId:         trans.Ptr(int64(10)),
				Username:       trans.Ptr("alice"),
				TableName:      trans.Ptr("sys_users"),
				AccessType:     auditV1.DataAccessAuditLog_SELECT.Enum(),
				SensitiveLevel: auditV1.SensitiveLevel_INTERNAL.Enum(),
				Success:        trans.Ptr(true),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "sys_users", got.GetTableName())
	})

	t.Run("LoginAuditLogRepo", func(t *testing.T) {
		repo := NewLoginAuditLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &auditV1.CreateLoginAuditLogRequest{
			Data: &auditV1.LoginAuditLog{
				TenantId:    trans.Ptr(int64(1)),
				UserId:      trans.Ptr(int64(10)),
				Username:    trans.Ptr("alice"),
				ActionType:  auditV1.LoginAuditLog_LOGIN.Enum(),
				Status:      auditV1.LoginAuditLog_SUCCESS.Enum(),
				LoginMethod: auditV1.LoginAuditLog_PASSWORD.Enum(),
				RiskLevel:   auditV1.LoginAuditLog_LOW.Enum(),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &auditV1.GetLoginAuditLogRequest{QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "alice", got.GetUsername())
	})

	t.Run("OperationAuditLogRepo", func(t *testing.T) {
		repo := NewOperationAuditLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &auditV1.CreateOperationAuditLogRequest{
			Data: &auditV1.OperationAuditLog{
				TenantId:       trans.Ptr(int64(1)),
				UserId:         trans.Ptr(int64(10)),
				Username:       trans.Ptr("alice"),
				ResourceType:   trans.Ptr("user"),
				RequestId:      trans.Ptr("req-1"),
				Action:         auditV1.OperationAuditLog_CREATE.Enum(),
				SensitiveLevel: auditV1.SensitiveLevel_INTERNAL.Enum(),
				Success:        trans.Ptr(true),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &auditV1.GetOperationAuditLogRequest{QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "user", got.GetResourceType())
	})

	t.Run("PermissionAuditLogRepo", func(t *testing.T) {
		repo := NewPermissionAuditLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{
			Data: &auditV1.PermissionAuditLog{
				TenantId:   trans.Ptr(int64(1)),
				OperatorId: trans.Ptr(int64(10)),
				TargetId:   trans.Ptr("20"),
				TargetType: trans.Ptr("role"),
				Action:     auditV1.PermissionAuditLog_GRANT.Enum(),
				IpAddress:  trans.Ptr("127.0.0.1"),
				RequestId:  trans.Ptr("req-p1"),
				Reason:     trans.Ptr("grant"),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &auditV1.GetPermissionAuditLogRequest{QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "role", got.GetTargetType())
	})

	t.Run("PolicyEvaluationLogRepo", func(t *testing.T) {
		repo := NewPolicyEvaluationLogRepo(bctx, ec)
		_, err := repo.List(ctx, nil)
		assert.Error(t, err)
		_, err = repo.Get(ctx, nil)
		assert.Error(t, err)
		assert.Error(t, repo.Create(ctx, nil))

		require.NoError(t, repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
			Data: &permissionV1.PolicyEvaluationLog{
				TenantId:      trans.Ptr(int64(1)),
				UserId:        trans.Ptr(int64(10)),
				MembershipId:  trans.Ptr(int64(100)),
				PermissionId:  trans.Ptr(int64(200)),
				RequestPath:   trans.Ptr("/api/v1/x"),
				RequestMethod: trans.Ptr("POST"),
				Result:        trans.Ptr(true),
			},
		}))
		cnt, err := repo.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, cnt)
		resp, err := repo.List(ctx, paging)
		require.NoError(t, err)
		require.Len(t, resp.GetItems(), 1)
		id := resp.GetItems()[0].GetId()
		exist, err := repo.IsExist(ctx, id)
		require.NoError(t, err)
		assert.True(t, exist)
		got, err := repo.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: id}})
		require.NoError(t, err)
		assert.Equal(t, "/api/v1/x", got.GetRequestPath())
	})
}

func TestBatchB_DashboardRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	repo := NewDashboardRepo(bctx, ec)
	ctx := oaViewer.NewSystemViewerContext(context.Background())

	now := time.Now()
	def, err := ec.Client().WorkflowDefinition.Create().
		SetTenantID(1).
		SetCode("leave").
		SetVersion(1).
		Save(ctx)
	require.NoError(t, err)

	inst, err := ec.Client().WorkflowInstance.Create().
		SetTenantID(1).
		SetDefinitionID(def.ID).
		SetBusinessType("leave").
		SetBusinessID(1).
		SetCreatedBy(10).
		SetInstanceStatus(workflowinstance.InstanceStatusPending).
		SetCreatedAt(now).
		Save(ctx)
	require.NoError(t, err)

	_, err = ec.Client().WorkflowInstance.Create().
		SetTenantID(1).
		SetDefinitionID(def.ID).
		SetBusinessType("leave").
		SetBusinessID(2).
		SetCreatedBy(10).
		SetInstanceStatus(workflowinstance.InstanceStatusApproved).
		SetCreatedAt(now.AddDate(0, 0, -2)).
		Save(ctx)
	require.NoError(t, err)

	_, err = ec.Client().WorkflowTask.Create().
		SetTenantID(1).
		SetInstanceID(inst.ID).
		SetNodeID("n1").
		SetAssigneeUserID(20).
		SetTaskStatus(workflowtask.TaskStatusPending).
		Save(ctx)
	require.NoError(t, err)

	_, err = ec.Client().WorkflowLog.Create().
		SetTenantID(1).
		SetInstanceID(inst.ID).
		SetNodeID("n1").
		SetLogAction(workflowlog.LogActionApprove).
		SetCreatedBy(10).
		SetCreatedAt(now).
		Save(ctx)
	require.NoError(t, err)

	_, err = ec.Client().AttendanceRecord.Create().
		SetTenantID(1).
		SetUserID(10).
		SetWorkDate(now).
		SetDayResult(attendancerecord.DayResultNormal).
		Save(ctx)
	require.NoError(t, err)

	n, err := repo.CountWorkflowInstances(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	n, err = repo.CountPendingTasks(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	n, err = repo.CountTodayNewInstances(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	n, err = repo.CountTodayWorkflowActions(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	trend, err := repo.InstanceCreationTrend(ctx, 0) // defaults to 7
	require.NoError(t, err)
	assert.Len(t, trend, 7)

	statusDist, err := repo.InstanceStatusDistribution(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, statusDist)

	attDist, err := repo.AttendanceDayResultDistribution(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, attDist)
}

func TestBatchB_RedisCacheMonitorRepo(t *testing.T) {
	ctx := context.Background()

	// nil receiver / nil rdb
	var nilRepo *RedisCacheMonitorRepo
	info, err := nilRepo.GetInfo(ctx)
	require.NoError(t, err)
	assert.NotNil(t, info)

	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	require.NoError(t, mr.Set("k1", "v1"))

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	bctx := newBatchBBootstrapCtx(t, mr.Addr())
	repo := NewRedisCacheMonitorRepo(bctx, rdb)

	info, err = repo.GetInfo(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), info.GetDbSize())

	// parseInfoSections edge cases
	raw := "orphan:val\r\n\r\n# \r\n# Server\r\nredis_version:7.0\r\nno_colon\r\n# Keyspace\r\ndb0:keys=1\r\n"
	sections := parseInfoSections(raw)
	require.Len(t, sections, 2)
	assert.Equal(t, "Server", sections[0].GetName())
	require.Len(t, sections[0].GetEntries(), 1)
	assert.Equal(t, "redis_version", sections[0].GetEntries()[0].GetKey())

	// sanitizeUTF8 invalid bytes
	assert.Equal(t, "ok", sanitizeUTF8("ok"))
	assert.Contains(t, sanitizeUTF8("bad\xffbyte"), "\ufffd")

	// mapSlowLogEntries
	assert.Nil(t, mapSlowLogEntries(nil))
	mapped := mapSlowLogEntries([]redis.SlowLog{{
		ID:         1,
		Time:       time.Now(),
		Duration:   5 * time.Millisecond,
		Args:       []string{"GET", "a\xffb"},
		ClientAddr: "127.0.0.1:1234",
		ClientName: "cli",
	}})
	require.Len(t, mapped, 1)
	assert.Equal(t, int64(5000), mapped[0].GetDurationUsec())
	assert.Contains(t, mapped[0].GetArgs()[1], "\ufffd")
}
