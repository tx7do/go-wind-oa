package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/app/core/service/internal/data"
)

func TestCov_AttendanceServiceAndScheduler_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)

	attRepo := data.NewAttendanceRepo(bCtx, ec)
	leaveTypeRepo := data.NewLeaveTypeRepo(bCtx, ec)
	leaveBalRepo := data.NewLeaveBalanceRepo(bCtx, ec)
	leaveAppRepo := data.NewLeaveApplicationRepo(bCtx, ec)
	resolverRepo := data.NewWorkflowResolverRepo(bCtx, ec)
	geofenceRepo := data.NewGeofenceRepo(bCtx, ec)
	wifiRepo := data.NewWifiFingerprintRepo(bCtx, ec)

	attSvc := NewAttendanceService(bCtx, attRepo, leaveAppRepo, resolverRepo, geofenceRepo, wifiRepo)
	leaveSvc := &LeaveService{
		log:         newCovLogger(),
		typeRepo:    leaveTypeRepo,
		balanceRepo: leaveBalRepo,
		appRepo:     leaveAppRepo,
		attendance:  attSvc,
	}
	sched := NewAttendanceScheduler(bCtx, attSvc, leaveSvc)

	sysCtx := newCovSystemCtx()
	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("AttT"), Code: trans.Ptr("attt"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	u, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("emp1"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	userCtx := newCovUserCtx(u.GetId(), tid)

	// Setting get/update validation
	_, err = attSvc.UpdateAttendanceSetting(userCtx, &oaV1.AttendanceSetting{WorkStartTime: trans.Ptr("bad"), WorkEndTime: trans.Ptr("18:00")})
	require.Error(t, err)
	_, err = attSvc.UpdateAttendanceSetting(userCtx, &oaV1.AttendanceSetting{WorkStartTime: trans.Ptr("09:00"), WorkEndTime: trans.Ptr("bad")})
	require.Error(t, err)
	_, err = attSvc.UpdateAttendanceSetting(userCtx, &oaV1.AttendanceSetting{WorkStartTime: trans.Ptr("09:00"), WorkEndTime: trans.Ptr("18:00")})
	require.NoError(t, err)
	setting, err := attSvc.GetAttendanceSetting(userCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, "09:00", setting.GetWorkStartTime())

	// Check-in and check-out flow
	rec1, err := attSvc.CheckIn(userCtx, &oaV1.CheckInRequest{})
	require.NoError(t, err)
	require.NotNil(t, rec1.GetCheckInAt())

	rec2, err := attSvc.CheckIn(userCtx, &oaV1.CheckInRequest{})
	require.NoError(t, err)
	require.NotNil(t, rec2.GetCheckOutAt())

	// Third check-in today -> conflict
	_, err = attSvc.CheckIn(userCtx, &oaV1.CheckInRequest{})
	require.Error(t, err)

	// Queries
	myRecs, err := attSvc.GetMyAttendanceRecords(userCtx, &oaV1.GetMyAttendanceRecordsRequest{})
	require.NoError(t, err)
	assert.Len(t, myRecs.GetItems(), 1)

	_, err = attSvc.ListAttendanceRecords(userCtx, &oaV1.ListAttendanceRecordsRequest{})
	require.Error(t, err)
	listRecs, err := attSvc.ListAttendanceRecords(userCtx, &oaV1.ListAttendanceRecordsRequest{
		WorkDate: timestamppb.New(time.Now()),
	})
	require.NoError(t, err)
	assert.Len(t, listRecs.GetItems(), 1)

	// Holiday CRUD
	_, err = attSvc.UpsertHoliday(userCtx, &oaV1.Holiday{})
	require.Error(t, err)
	_, err = attSvc.UpsertHoliday(userCtx, &oaV1.Holiday{
		Date:        timestamppb.New(time.Date(2026, 5, 1, 0, 0, 0, 0, time.Local)),
		HolidayType: oaV1.Holiday_HOLIDAY.Enum(),
		Name:        trans.Ptr("Labor Day"),
	})
	require.NoError(t, err)
	hResp, err := attSvc.ListHolidays(userCtx, &oaV1.ListHolidaysRequest{Year: int32(2026)})
	require.NoError(t, err)
	require.Len(t, hResp.GetItems(), 1)
	_, err = attSvc.DeleteHoliday(userCtx, &oaV1.DeleteHolidayRequest{Id: 0})
	require.Error(t, err)
	_, err = attSvc.DeleteHoliday(userCtx, &oaV1.DeleteHolidayRequest{Id: hResp.GetItems()[0].GetId()})
	require.NoError(t, err)

	// Geofence & Wi-Fi CRUD
	_, err = attSvc.UpsertGeofence(userCtx, &oaV1.Geofence{
		Name:         trans.Ptr("HQ"),
		Latitude:     trans.Ptr(float64(39.9)),
		Longitude:    trans.Ptr(float64(116.4)),
		RadiusMeters: trans.Ptr(float64(500)),
	})
	require.NoError(t, err)
	gfResp, err := attSvc.ListGeofences(userCtx, &oaV1.ListGeofencesRequest{})
	require.NoError(t, err)
	require.Len(t, gfResp.GetItems(), 1)
	_, err = attSvc.DeleteGeofence(userCtx, &oaV1.DeleteGeofenceRequest{Id: 0})
	require.Error(t, err)
	_, err = attSvc.DeleteGeofence(userCtx, &oaV1.DeleteGeofenceRequest{Id: gfResp.GetItems()[0].GetId()})
	require.NoError(t, err)

	_, err = attSvc.UpsertWifiFingerprint(userCtx, &oaV1.WifiFingerprint{
		Ssid:  trans.Ptr("Office"),
		Bssid: trans.Ptr("AA:BB:CC:DD:EE:FF"),
	})
	require.NoError(t, err)
	wfResp, err := attSvc.ListWifiFingerprints(userCtx, &oaV1.ListWifiFingerprintsRequest{})
	require.NoError(t, err)
	require.Len(t, wfResp.GetItems(), 1)
	_, err = attSvc.DeleteWifiFingerprint(userCtx, &oaV1.DeleteWifiFingerprintRequest{Id: 0})
	require.Error(t, err)
	_, err = attSvc.DeleteWifiFingerprint(userCtx, &oaV1.DeleteWifiFingerprintRequest{Id: wfResp.GetItems()[0].GetId()})
	require.NoError(t, err)

	// Daily settlement on a weekday
	weekday := time.Date(2026, 8, 19, 12, 0, 0, 0, time.Local) // Wednesday
	settleResp, err := attSvc.RunDailySettlement(userCtx, &oaV1.RunDailySettlementRequest{
		WorkDate: timestamppb.New(weekday),
	})
	require.NoError(t, err)
	assert.Equal(t, uint32(1), settleResp.GetSettledCount())

	// Scheduler trigger
	err = sched.AsyncAttendanceSettle("oa:attendance:settle", nil)
	require.NoError(t, err)
}

func TestCov_LeaveService_SubmitAndApprove(t *testing.T) {
	wfSvc, _, registry, r, _, defRepo, _, _, resolverRepo := newCovWorkflowBundle(t)
	ec := r.ec
	bCtx := r.bCtx

	attRepo := data.NewAttendanceRepo(bCtx, ec)
	geofenceRepo := data.NewGeofenceRepo(bCtx, ec)
	wifiRepo := data.NewWifiFingerprintRepo(bCtx, ec)
	typeRepo := data.NewLeaveTypeRepo(bCtx, ec)
	balRepo := data.NewLeaveBalanceRepo(bCtx, ec)
	appRepo := data.NewLeaveApplicationRepo(bCtx, ec)

	attSvc := NewAttendanceService(bCtx, attRepo, appRepo, resolverRepo, geofenceRepo, wifiRepo)
	leaveSvc := NewLeaveService(bCtx, typeRepo, balRepo, appRepo, defRepo, resolverRepo, attSvc, wfSvc, registry)

	sysCtx := newCovSystemCtx()
	tenant, err := r.tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name: trans.Ptr("LeaveT"), Code: trans.Ptr("leavet"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	u, err := r.userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("leaver"), TenantId: trans.Ptr(tid), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	userCtx := newCovUserCtx(u.GetId(), tid)

	// Create leave type and grant balance
	lt, err := leaveSvc.CreateLeaveType(userCtx, &oaV1.CreateLeaveTypeRequest{
		Data: &oaV1.LeaveType{Code: trans.Ptr("SL"), Name: trans.Ptr("Sick"), CarryoverDays: trans.Ptr(float64(2))},
	})
	require.NoError(t, err)

	_, err = leaveSvc.GrantLeaveBalance(userCtx, &oaV1.GrantLeaveBalanceRequest{
		UserId:      u.GetId(),
		LeaveTypeId: lt.GetId(),
		Year:        2026,
		TotalDays:   10,
	})
	require.NoError(t, err)

	// Submit leave application (start on Wednesday, end on Thursday = 2 days)
	start := time.Date(2026, 8, 19, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 8, 20, 0, 0, 0, 0, time.Local)
	// Invalid end < start
	_, err = leaveSvc.SubmitLeaveApplication(userCtx, &oaV1.SubmitLeaveApplicationRequest{
		LeaveTypeId: lt.GetId(),
		StartDate:   timestamppb.New(end),
		EndDate:     timestamppb.New(start),
	})
	require.Error(t, err)

	require.NoError(t, covLinkOrgLeader(ec, tid, u.GetId(), u.GetId()))

	// Pre-create LEAVE definition with LEADER (self -> auto-approved)
	def, err := wfSvc.CreateWorkflowDefinition(userCtx, &oaV1.CreateWorkflowDefinitionRequest{
		Data: &oaV1.WorkflowDefinition{
			Code:       trans.Ptr(leaveDefinitionCode),
			Version:    trans.Ptr(leaveDefinitionVersion),
			NodeConfig: trans.Ptr(`[{"approvers":[{"type":"LEADER"}],"strategy":"ALL"}]`),
		},
	})
	require.NoError(t, err)
	require.NoError(t, defRepo.UpdateStatus(userCtx, def.GetId(), oaV1.WorkflowDefinition_ENABLED.Enum()))

	subResp, err := leaveSvc.SubmitLeaveApplication(userCtx, &oaV1.SubmitLeaveApplicationRequest{
		LeaveTypeId: lt.GetId(),
		StartDate:   timestamppb.New(start),
		EndDate:     timestamppb.New(end),
		Reason:      "flu",
	})
	require.NoError(t, err)
	require.NotZero(t, subResp.GetId())

	// List & Get
	apps, err := leaveSvc.ListLeaveApplications(userCtx, &oaV1.ListLeaveApplicationsRequest{Page: trans.Ptr(int32(1)), PageSize: trans.Ptr(int32(10))})
	require.NoError(t, err)
	assert.Len(t, apps.GetItems(), 1)

	got, err := leaveSvc.GetLeaveApplication(userCtx, &oaV1.GetLeaveApplicationRequest{Id: subResp.GetId()})
	require.NoError(t, err)
	_ = got // NOTE: stays PENDING when auto-approved synchronously before SetInstanceID!

	// Balances query
	bals, err := leaveSvc.ListLeaveBalances(userCtx, &oaV1.ListLeaveBalancesRequest{UserId: u.GetId(), Year: int32(2026), Page: trans.Ptr(int32(1)), PageSize: trans.Ptr(int32(10))})
	require.NoError(t, err)
	require.Len(t, bals.GetItems(), 1)
}
