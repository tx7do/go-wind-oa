package service

import (
	"context"
	stdsql "database/sql"
	"path/filepath"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	_ "modernc.org/sqlite"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	taskV1 "go-wind-oa/api/gen/go/task/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	"go-wind-oa/app/core/service/internal/data/ent"
	entMigrate "go-wind-oa/app/core/service/internal/data/ent/migrate"
	_ "go-wind-oa/app/core/service/internal/data/ent/runtime"
	"go-wind-oa/app/core/service/internal/data/ent/workflowtask"
	appViewer "go-wind-oa/pkg/entgo/viewer"
)

func newServiceTestEntClient(t *testing.T) *entgo.EntClient[*ent.Client] {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "svc_test.db")
	db, err := stdsql.Open("sqlite", dsn+"?_fk=1")
	require.NoError(t, err)
	drv := entsql.OpenDB("sqlite3", db)
	client := ent.NewClient(ent.Driver(drv))
	ctx := appViewer.NewSystemViewerContext(context.Background())
	require.NoError(t, client.Schema.Create(ctx, entMigrate.WithForeignKeys(true)))
	t.Cleanup(func() { _ = client.Close() })
	return entgo.NewEntClient[*ent.Client](client, drv)
}

func newServiceTestBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContext(context.Background(), nil)
}

// 回归 Bug #5：用印申请未校验 file_count <= 0
func TestSealApplicationService_RejectsNonPositiveFileCount(t *testing.T) {
	svc := &SealApplicationService{log: log.NewHelper(log.DefaultLogger)}
	ctx := appViewer.NewUserViewer(1, 10, 0, "", identityV1.DataScope_SELF)
	vc := ctx
	userCtx := newUserCtx(vc.UserID(), vc.TenantID())

	for _, count := range []int32{0, -1, -100} {
		_, err := svc.SubmitSealApplication(userCtx, &oaV1.SubmitSealApplicationRequest{
			Purpose:   "合同用印",
			Recipient: "合作方",
			FileCount: count,
		})
		require.Error(t, err, "file_count=%d should be rejected", count)
		assert.Contains(t, err.Error(), "file count")
	}
}

func newUserCtx(uid, tid int64) context.Context {
	vc := appViewer.NewUserViewer(uid, tid, 0, "", identityV1.DataScope_SELF)
	return viewer.WithContext(context.Background(), vc)
}

type fakeUserRepo struct {
	data.UserRepo
}

func (f *fakeUserRepo) Get(_ context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(req.GetId()), TenantId: trans.Ptr(int64(300))}, nil
}

// 回归 Bug #7：跨年边界下 UTC 零点时间在本地时区应归属正确的年度
func TestLeaveApplicationYear_UTCMidnightInLocalTZ(t *testing.T) {
	origLocal := time.Local
	cst := time.FixedZone("CST", 8*3600)
	time.Local = cst
	defer func() { time.Local = origLocal }()

	// 2026-01-01 00:00:00+08:00 在 UTC 下为 2025-12-31 16:00:00Z
	utcStart := time.Date(2025, 12, 31, 16, 0, 0, 0, time.UTC)
	assert.Equal(t, 2025, utcStart.Year(), "raw UTC year is 2025")
	assert.Equal(t, 2026, leaveApplicationYear(utcStart), "local TZ year must be 2026")

	// 普通本地时间保持不变
	localStart := time.Date(2026, 5, 10, 0, 0, 0, 0, cst)
	assert.Equal(t, 2026, leaveApplicationYear(localStart))
}

// 回归 Bug #6：Wi-Fi BSSID 校验忽略大小写
func TestAttendanceService_ValidateLocationCaseInsensitiveBSSID(t *testing.T) {
	ec := newServiceTestEntClient(t)
	ctx := appViewer.NewSystemViewerContext(context.Background())
	bCtx := newServiceTestBootstrapCtx()

	const tid = int64(200)
	wifiRepo := data.NewWifiFingerprintRepo(bCtx, ec)
	geofenceRepo := data.NewGeofenceRepo(bCtx, ec)
	require.NoError(t, wifiRepo.Upsert(ctx, tid, 1, 0, "OfficeWiFi", "AA:BB:CC:DD:EE:FF"))

	svc := &AttendanceService{
		log:          log.NewHelper(log.DefaultLogger),
		geofenceRepo: geofenceRepo,
		wifiRepo:     wifiRepo,
	}

	assert.NoError(t, svc.validateLocation(ctx, tid, 0, 0, "aa:bb:cc:dd:ee:ff"))
	assert.NoError(t, svc.validateLocation(ctx, tid, 0, 0, "Aa:Bb:Cc:Dd:Ee:Ff"))
	assert.Error(t, svc.validateLocation(ctx, tid, 0, 0, "11:22:33:44:55:66"))
	assert.Error(t, svc.validateLocation(ctx, tid, 0, 0, ""))
}

// 覆盖地理围栏校验（未定位、围栏内、围栏外）
func TestAttendanceService_ValidateLocationGeofence(t *testing.T) {
	ec := newServiceTestEntClient(t)
	ctx := appViewer.NewSystemViewerContext(context.Background())
	bCtx := newServiceTestBootstrapCtx()

	const tid = int64(201)
	wifiRepo := data.NewWifiFingerprintRepo(bCtx, ec)
	geofenceRepo := data.NewGeofenceRepo(bCtx, ec)

	// 围栏设在 WGS-84 (39.9042, 116.4074) 对应的 GCJ-02 点，半径 200m
	gLat, gLon := wgs84ToGcj02(39.9042, 116.4074)
	require.NoError(t, geofenceRepo.Upsert(ctx, tid, 1, 0, "HQ", gLat, gLon, 200))

	svc := &AttendanceService{
		log:          log.NewHelper(log.DefaultLogger),
		geofenceRepo: geofenceRepo,
		wifiRepo:     wifiRepo,
	}

	assert.Error(t, svc.validateLocation(ctx, tid, 0, 0, ""))
	assert.NoError(t, svc.validateLocation(ctx, tid, 39.9042, 116.4074, ""))
	assert.Error(t, svc.validateLocation(ctx, tid, 39.9500, 116.4500, ""))
}

// 回归 Bug #3：InternalMessageService.SendMessage 应允许系统上下文（如超时定时任务）
func TestInternalMessageService_SendMessageAllowsSystemContext(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()

	rcpRepo := data.NewInternalMessageRecipientRepo(bCtx, ec)
	msgRepo := data.NewInternalMessageRepo(bCtx, ec, rcpRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, ec)

	svc := NewInternalMessageService(bCtx, msgRepo, catRepo, rcpRepo, nil, nil, nil)

	// 无 viewer 上下文仍必须被拒绝
	_, err := svc.SendMessage(context.Background(), &internalMessageV1.SendMessageRequest{
		Type:    internalMessageV1.InternalMessage_NOTIFICATION,
		Title:   trans.Ptr("no viewer"),
		Content: "should fail",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sender identity is required")

	// 系统上下文应被允许
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	resp, err := svc.SendMessage(sysCtx, &internalMessageV1.SendMessageRequest{
		Type:    internalMessageV1.InternalMessage_NOTIFICATION,
		Title:   trans.Ptr("system notify"),
		Content: "ok",
	})
	require.NoError(t, err)
	assert.Greater(t, resp.GetMessageId(), int64(0))
}

// 回归 Bug #2 & #3：无上级的严重超时待办应记录 escalated_at，避免每小时重复发送通知
func TestWorkflowTimeoutScheduler_EscalateWithoutLeaderMarksEscalated(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	const tid = int64(300)
	const assignee = int64(50)

	// 创建一条已超时 80h 且未 escalated 的待办任务（无组织/无上级）
	def, err := ec.Client().WorkflowDefinition.Create().
		SetTenantID(tid).
		SetCode("TEST_DEF").
		SetVersion(1).
		SetNodeConfig("[]").
		Save(sysCtx)
	require.NoError(t, err)

	inst, err := ec.Client().WorkflowInstance.Create().
		SetTenantID(tid).
		SetDefinitionID(def.ID).
		SetInstanceStatus("PENDING").
		SetFormData("{}").
		SetCreatedBy(assignee).
		Save(sysCtx)
	require.NoError(t, err)

	oldTime := time.Now().Add(-80 * time.Hour)
	taskEntity, err := ec.Client().WorkflowTask.Create().
		SetTenantID(tid).
		SetInstanceID(inst.ID).
		SetNodeID("node_0").
		SetAssigneeUserID(assignee).
		SetTaskStatus(workflowtask.TaskStatusPending).
		SetCreatedAt(oldTime).
		Save(sysCtx)
	require.NoError(t, err)

	taskRepo := data.NewWorkflowTaskRepo(bCtx, ec)
	instRepo := data.NewWorkflowInstanceRepo(bCtx, ec)
	resolverRepo := data.NewWorkflowResolverRepo(bCtx, ec)
	logRepo := data.NewWorkflowLogRepo(bCtx, ec)

	rcpRepo := data.NewInternalMessageRecipientRepo(bCtx, ec)
	msgRepo := data.NewInternalMessageRepo(bCtx, ec, rcpRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bCtx, ec)
	msgSvc := NewInternalMessageService(bCtx, msgRepo, catRepo, rcpRepo, &fakeUserRepo{}, nil, nil)

	sched := &WorkflowTimeoutScheduler{
		log:                 log.NewHelper(log.DefaultLogger),
		taskRepo:            taskRepo,
		instanceRepo:        instRepo,
		resolverRepo:        resolverRepo,
		logRepo:             logRepo,
		notificationService: msgSvc,
	}

	sched.escalateTask(sysCtx, data.PendingTaskInfo{
		TaskID:     taskEntity.ID,
		InstanceID: inst.ID,
		TenantID:   tid,
		Assignee:   assignee,
		NodeID:     "node_0",
		CreatedAt:  oldTime,
	})

	reloaded, err := ec.Client().WorkflowTask.Get(sysCtx, taskEntity.ID)
	require.NoError(t, err)
	assert.NotNil(t, reloaded.RemindedAt, "should mark reminded_at")
	assert.NotNil(t, reloaded.EscalatedAt, "should mark escalated_at so hourly scan stops spamming")

	// 系统通知应已成功落库（证明 Bug #3 已修复）
	msgs, err := ec.Client().InternalMessage.Query().All(sysCtx)
	require.NoError(t, err)
	assert.Len(t, msgs, 1)
}

// 回归 Bug #4：TaskService.Update 在 taskScheduler == nil 时更新定时任务不 panic
func TestTaskService_UpdateNilSchedulerNoPanic(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	taskRepo := data.NewTaskRepo(bCtx, ec)
	svc := NewTaskService(bCtx, taskRepo, nil) // taskScheduler intentionally nil
	svc.log = log.NewHelper(log.DefaultLogger)

	created, err := taskRepo.Create(sysCtx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:     taskV1.Task_PERIODIC.Enum(),
			TypeName: trans.Ptr("oa:test:periodic"),
			CronSpec: trans.Ptr("0 * * * *"),
			Enable:   trans.Ptr(false),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	assert.NotPanics(t, func() {
		_, uErr := svc.Update(sysCtx, &taskV1.UpdateTaskRequest{
			Id: created.GetId(),
			Data: &taskV1.Task{
				Type:     taskV1.Task_PERIODIC.Enum(),
				TypeName: trans.Ptr("oa:test:periodic"),
				CronSpec: trans.Ptr("30 * * * *"),
				Enable:   trans.Ptr(false),
			},
		})
		assert.NoError(t, uErr)
	})
}

func TestWorkflowEventRegistry(t *testing.T) {
	reg := NewWorkflowEventRegistry()
	calls := 0
	var gotStatus oaV1.WorkflowInstance_InstanceStatus
	reg.Register("LEAVE", func(_ context.Context, _, _, _ int64, status oaV1.WorkflowInstance_InstanceStatus) {
		calls++
		gotStatus = status
	})

	// 空 businessType / 零 businessID / 未注册类型均静默跳过
	reg.Fire(context.Background(), 1, 10, 100, "", oaV1.WorkflowInstance_APPROVED)
	reg.Fire(context.Background(), 1, 10, 0, "LEAVE", oaV1.WorkflowInstance_APPROVED)
	reg.Fire(context.Background(), 1, 10, 100, "UNKNOWN", oaV1.WorkflowInstance_APPROVED)
	assert.Equal(t, 0, calls)

	// 正常触发
	reg.Fire(context.Background(), 1, 10, 100, "LEAVE", oaV1.WorkflowInstance_APPROVED)
	assert.Equal(t, 1, calls)
	assert.Equal(t, oaV1.WorkflowInstance_APPROVED, gotStatus)

	// 覆盖注册
	reg.Register("LEAVE", func(_ context.Context, _, _, _ int64, status oaV1.WorkflowInstance_InstanceStatus) {
		calls += 10
		gotStatus = status
	})
	reg.Fire(context.Background(), 1, 10, 100, "LEAVE", oaV1.WorkflowInstance_REJECTED)
	assert.Equal(t, 11, calls)
	assert.Equal(t, oaV1.WorkflowInstance_REJECTED, gotStatus)
}
