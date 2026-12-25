package service

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	dashboardV1 "go-wind-oa/api/gen/go/dashboard/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	appViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestDashboardService_EndToEnd(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	repo := data.NewDashboardRepo(bCtx, ec)
	svc := &DashboardService{
		log:           log.NewHelper(log.DefaultLogger),
		dashboardRepo: repo,
	}
	ctx := appViewer.NewSystemViewerContext(context.Background())

	ov, err := svc.GetOverview(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, uint32(0), ov.GetWorkflowInstanceCount())
	assert.Equal(t, uint32(0), ov.GetPendingTaskCount())

	trend, err := svc.GetOaTrend(ctx, &dashboardV1.GetOaTrendRequest{Days: trans.Ptr(uint32(7))})
	require.NoError(t, err)
	assert.Len(t, trend.GetPoints(), 7)

	statusDist, err := svc.GetOaInstanceStatusDistribution(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Empty(t, statusDist.GetItems())

	attDist, err := svc.GetOaAttendanceDayResultDistribution(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Empty(t, attDist.GetItems())
}

func TestLeaveService_TypeBalanceAndCarryOver(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	typeRepo := data.NewLeaveTypeRepo(bCtx, ec)
	balRepo := data.NewLeaveBalanceRepo(bCtx, ec)
	appRepo := data.NewLeaveApplicationRepo(bCtx, ec)

	svc := &LeaveService{
		log:         log.NewHelper(log.DefaultLogger),
		typeRepo:    typeRepo,
		balanceRepo: balRepo,
		appRepo:     appRepo,
	}

	const tid = int64(500)
	const uid = int64(10)
	userCtx := newUserCtx(uid, tid)

	// 无 viewer 拒绝
	_, err := svc.CreateLeaveType(context.Background(), &oaV1.CreateLeaveTypeRequest{})
	require.Error(t, err)

	// 创建请假类型（允许结转 5 天）
	lt, err := svc.CreateLeaveType(userCtx, &oaV1.CreateLeaveTypeRequest{
		Data: &oaV1.LeaveType{
			Code:          trans.Ptr("ANNUAL"),
			Name:          trans.Ptr("年假"),
			CarryoverDays: trans.Ptr(float64(5)),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "ANNUAL", lt.GetCode())

	// 更新请假类型
	ltUpd, err := svc.UpdateLeaveType(userCtx, &oaV1.UpdateLeaveTypeRequest{
		Id: lt.GetId(),
		Data: &oaV1.LeaveType{
			Name:          trans.Ptr("带薪年假"),
			CarryoverDays: trans.Ptr(float64(3)),
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "带薪年假", ltUpd.GetName())

	// 列表查询
	typesResp, err := svc.ListLeaveTypes(userCtx, nil)
	require.NoError(t, err)
	assert.Len(t, typesResp.GetItems(), 1)

	// 授予 2025 年额度 10 天，已用 2 天（剩余 8 天，结转上限 3 天 -> 应结转 3 天到 2026）
	_, err = svc.GrantLeaveBalance(userCtx, &oaV1.GrantLeaveBalanceRequest{
		UserId:      uid,
		LeaveTypeId: lt.GetId(),
		Year:        2025,
		TotalDays:   10,
	})
	require.NoError(t, err)
	require.NoError(t, balRepo.AddUsedDays(userCtx, tid, uid, lt.GetId(), 2025, 2))

	carried, err := svc.CarryOverLeaveBalances(userCtx, tid, uid, 2026)
	require.NoError(t, err)
	assert.Equal(t, 1, carried)

	// 幂等：重复结转返回 0
	carried2, err := svc.CarryOverLeaveBalances(userCtx, tid, uid, 2026)
	require.NoError(t, err)
	assert.Equal(t, 0, carried2)

	bal2026, err := balRepo.Get(userCtx, tid, uid, lt.GetId(), 2026)
	require.NoError(t, err)
	require.NotNil(t, bal2026)
	assert.Equal(t, float64(3), bal2026.GetTotalDays())

	// onInstanceTerminal：APPROVED 扣减额度，伪造 instanceID 忽略，幂等
	start := time.Date(2026, 3, 2, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 3, 3, 0, 0, 0, 0, time.Local)
	appID, err := appRepo.Create(userCtx, tid, uid, lt.GetId(), start, end, 2, "休息", 0, 1)
	require.NoError(t, err)
	require.NoError(t, appRepo.SetInstanceID(userCtx, tid, appID, 888))

	// 错误 instanceID -> 忽略
	svc.onInstanceTerminal(userCtx, tid, 999, appID, oaV1.WorkflowInstance_APPROVED)
	entApp, err := appRepo.GetEntity(userCtx, tid, appID)
	require.NoError(t, err)
	assert.Equal(t, "PENDING", string(*entApp.LeaveStatus))

	// 正确 instanceID -> APPROVED + 扣减 2 天
	svc.onInstanceTerminal(userCtx, tid, 888, appID, oaV1.WorkflowInstance_APPROVED)
	entApp, err = appRepo.GetEntity(userCtx, tid, appID)
	require.NoError(t, err)
	assert.Equal(t, "APPROVED", string(*entApp.LeaveStatus))

	balAfter, err := balRepo.Get(userCtx, tid, uid, lt.GetId(), 2026)
	require.NoError(t, err)
	assert.Equal(t, float64(2), balAfter.GetUsedDays())

	// 再次回调 -> 幂等不重复扣减
	svc.onInstanceTerminal(userCtx, tid, 888, appID, oaV1.WorkflowInstance_APPROVED)
	balAfter2, err := balRepo.Get(userCtx, tid, uid, lt.GetId(), 2026)
	require.NoError(t, err)
	assert.Equal(t, float64(2), balAfter2.GetUsedDays())
}

func TestExpenseAndOtherOAServices_HooksAndValidation(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newServiceTestBootstrapCtx()
	const tid = int64(600)
	const uid = int64(20)
	userCtx := newUserCtx(uid, tid)

	// ---- ExpenseService ----
	expRepo := data.NewExpenseApplicationRepo(bCtx, ec)
	expSvc := &ExpenseService{log: log.NewHelper(log.DefaultLogger), appRepo: expRepo}
	_, err := expSvc.SubmitExpenseApplication(userCtx, &oaV1.SubmitExpenseApplicationRequest{
		Title: "差旅",
		Items: []*oaV1.ExpenseItem{{Amount: trans.Ptr(float64(0)), Category: trans.Ptr("交通")}},
	})
	require.Error(t, err)
	expID, _, err := expRepo.CreateWithItems(userCtx, tid, uid, "报销单", []*oaV1.ExpenseItem{{Amount: trans.Ptr(float64(100)), Category: trans.Ptr("餐饮")}})
	require.NoError(t, err)
	require.NoError(t, expRepo.SetInstanceID(userCtx, tid, expID, 701))
	expSvc.onInstanceTerminal(userCtx, tid, 701, expID, oaV1.WorkflowInstance_APPROVED)
	expEnt, err := expRepo.GetEntity(userCtx, tid, expID)
	require.NoError(t, err)
	assert.Equal(t, "APPROVED", string(*expEnt.ExpenseStatus))

	// ---- BusinessTripService ----
	btRepo := data.NewBusinessTripApplicationRepo(bCtx, ec)
	btSvc := &BusinessTripService{log: log.NewHelper(log.DefaultLogger), appRepo: btRepo}
	now := time.Now()
	_, err = btSvc.SubmitBusinessTripApplication(userCtx, &oaV1.SubmitBusinessTripApplicationRequest{
		Title:       "出差",
		Destination: "上海",
		StartDate:   timestamppb.New(now.Add(24 * time.Hour)),
		EndDate:     timestamppb.New(now),
	})
	require.Error(t, err)
	btID, err := btRepo.Create(userCtx, tid, uid, "出差", "上海", now, now.Add(24*time.Hour), "拜访客户")
	require.NoError(t, err)
	require.NoError(t, btRepo.SetInstanceID(userCtx, tid, btID, 702))
	btSvc.onInstanceTerminal(userCtx, tid, 702, btID, oaV1.WorkflowInstance_REJECTED)
	btEnt, err := btRepo.GetEntity(userCtx, tid, btID)
	require.NoError(t, err)
	assert.Equal(t, "REJECTED", string(*btEnt.TripStatus))

	// ---- OutingService ----
	outRepo := data.NewOutingApplicationRepo(bCtx, ec)
	outSvc := &OutingService{log: log.NewHelper(log.DefaultLogger), appRepo: outRepo}
	_, err = outSvc.SubmitOutingApplication(userCtx, &oaV1.SubmitOutingApplicationRequest{
		Reason:      "外出",
		Destination: "客户现场",
		StartTime:   timestamppb.New(now.Add(time.Hour)),
		EndTime:     timestamppb.New(now),
	})
	require.Error(t, err)
	outID, err := outRepo.Create(userCtx, tid, uid, "外出", "客户现场", now, now.Add(2*time.Hour))
	require.NoError(t, err)
	require.NoError(t, outRepo.SetInstanceID(userCtx, tid, outID, 703))
	outSvc.onInstanceTerminal(userCtx, tid, 703, outID, oaV1.WorkflowInstance_WITHDRAWN)
	outEnt, err := outRepo.GetEntity(userCtx, tid, outID)
	require.NoError(t, err)
	assert.Equal(t, "WITHDRAWN", string(*outEnt.OutingStatus))

	// ---- OvertimeService ----
	otRepo := data.NewOvertimeApplicationRepo(bCtx, ec)
	otSvc := &OvertimeService{log: log.NewHelper(log.DefaultLogger), appRepo: otRepo}
	_, err = otSvc.SubmitOvertimeApplication(userCtx, &oaV1.SubmitOvertimeApplicationRequest{
		Reason:    "上线保障",
		StartTime: timestamppb.New(now.Add(time.Hour)),
		EndTime:   timestamppb.New(now),
	})
	require.Error(t, err)
	otID, err := otRepo.Create(userCtx, tid, uid, "上线保障", now, now.Add(3*time.Hour), oaV1.OvertimeApplication_COMP_LEAVE)
	require.NoError(t, err)
	require.NoError(t, otRepo.SetInstanceID(userCtx, tid, otID, 704))
	otSvc.onInstanceTerminal(userCtx, tid, 704, otID, oaV1.WorkflowInstance_APPROVED)
	otEnt, err := otRepo.GetEntity(userCtx, tid, otID)
	require.NoError(t, err)
	assert.Equal(t, "APPROVED", string(*otEnt.OvertimeStatus))

	// ---- SealApplicationService ----
	sealRepo := data.NewSealApplicationRepo(bCtx, ec)
	sealSvc := &SealApplicationService{log: log.NewHelper(log.DefaultLogger), appRepo: sealRepo}
	sealID, err := sealRepo.Create(userCtx, tid, uid, "合同盖章", oaV1.SealApplication_OFFICIAL_SEAL, 2, "某公司")
	require.NoError(t, err)
	require.NoError(t, sealRepo.SetInstanceID(userCtx, tid, sealID, 705))
	sealSvc.onInstanceTerminal(userCtx, tid, 705, sealID, oaV1.WorkflowInstance_APPROVED)
	sealEnt, err := sealRepo.GetEntity(userCtx, tid, sealID)
	require.NoError(t, err)
	assert.Equal(t, "APPROVED", string(*sealEnt.SealStatus))
}
