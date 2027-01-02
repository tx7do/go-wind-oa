package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	dashboardV1 "go-wind-oa/api/gen/go/dashboard/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	redisCacheV1 "go-wind-oa/api/gen/go/redis_cache/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

func adminTestBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, nil, log.DefaultLogger)
}

func adminAuthedCtx(userID, tenantID int64, username string, isPlatformAdmin bool, roles ...string) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          userID,
		TenantId:        &tenantID,
		Username:        &username,
		IsPlatformAdmin: &isPlatformAdmin,
		Roles:           roles,
	})
}

// --- Stubs ---

type stubAdminAttendanceClient struct {
	oaV1.AttendanceServiceClient
	err error
}

func (s *stubAdminAttendanceClient) ListAttendanceRecords(context.Context, *oaV1.ListAttendanceRecordsRequest, ...grpc.CallOption) (*oaV1.ListAttendanceRecordsResponse, error) {
	return &oaV1.ListAttendanceRecordsResponse{}, s.err
}
func (s *stubAdminAttendanceClient) GetAttendanceSetting(context.Context, *emptypb.Empty, ...grpc.CallOption) (*oaV1.AttendanceSetting, error) {
	return &oaV1.AttendanceSetting{}, s.err
}
func (s *stubAdminAttendanceClient) UpdateAttendanceSetting(context.Context, *oaV1.AttendanceSetting, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) RunDailySettlement(context.Context, *oaV1.RunDailySettlementRequest, ...grpc.CallOption) (*oaV1.RunDailySettlementResponse, error) {
	return &oaV1.RunDailySettlementResponse{}, s.err
}
func (s *stubAdminAttendanceClient) UpsertHoliday(context.Context, *oaV1.Holiday, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) DeleteHoliday(context.Context, *oaV1.DeleteHolidayRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) ListHolidays(context.Context, *oaV1.ListHolidaysRequest, ...grpc.CallOption) (*oaV1.ListHolidaysResponse, error) {
	return &oaV1.ListHolidaysResponse{}, s.err
}
func (s *stubAdminAttendanceClient) UpsertGeofence(context.Context, *oaV1.Geofence, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) DeleteGeofence(context.Context, *oaV1.DeleteGeofenceRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) ListGeofences(context.Context, *oaV1.ListGeofencesRequest, ...grpc.CallOption) (*oaV1.ListGeofencesResponse, error) {
	return &oaV1.ListGeofencesResponse{}, s.err
}
func (s *stubAdminAttendanceClient) UpsertWifiFingerprint(context.Context, *oaV1.WifiFingerprint, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) DeleteWifiFingerprint(context.Context, *oaV1.DeleteWifiFingerprintRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAttendanceClient) ListWifiFingerprints(context.Context, *oaV1.ListWifiFingerprintsRequest, ...grpc.CallOption) (*oaV1.ListWifiFingerprintsResponse, error) {
	return &oaV1.ListWifiFingerprintsResponse{}, s.err
}

type stubAdminBusinessTripClient struct {
	oaV1.BusinessTripServiceClient
	err error
}

func (s *stubAdminBusinessTripClient) SubmitBusinessTripApplication(context.Context, *oaV1.SubmitBusinessTripApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitBusinessTripApplicationResponse, error) {
	return &oaV1.SubmitBusinessTripApplicationResponse{}, s.err
}
func (s *stubAdminBusinessTripClient) ListBusinessTripApplications(context.Context, *oaV1.ListBusinessTripApplicationsRequest, ...grpc.CallOption) (*oaV1.ListBusinessTripApplicationsResponse, error) {
	return &oaV1.ListBusinessTripApplicationsResponse{}, s.err
}
func (s *stubAdminBusinessTripClient) GetBusinessTripApplication(context.Context, *oaV1.GetBusinessTripApplicationRequest, ...grpc.CallOption) (*oaV1.BusinessTripApplication, error) {
	return &oaV1.BusinessTripApplication{}, s.err
}

type stubAdminExpenseClient struct {
	oaV1.ExpenseServiceClient
	err error
}

func (s *stubAdminExpenseClient) SubmitExpenseApplication(context.Context, *oaV1.SubmitExpenseApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitExpenseApplicationResponse, error) {
	return &oaV1.SubmitExpenseApplicationResponse{}, s.err
}
func (s *stubAdminExpenseClient) ListExpenseApplications(context.Context, *oaV1.ListExpenseApplicationsRequest, ...grpc.CallOption) (*oaV1.ListExpenseApplicationsResponse, error) {
	return &oaV1.ListExpenseApplicationsResponse{}, s.err
}
func (s *stubAdminExpenseClient) GetExpenseApplication(context.Context, *oaV1.GetExpenseApplicationRequest, ...grpc.CallOption) (*oaV1.ExpenseApplication, error) {
	return &oaV1.ExpenseApplication{}, s.err
}

type stubAdminLeaveClient struct {
	oaV1.LeaveServiceClient
	err error
}

func (s *stubAdminLeaveClient) CreateLeaveType(context.Context, *oaV1.CreateLeaveTypeRequest, ...grpc.CallOption) (*oaV1.LeaveType, error) {
	return &oaV1.LeaveType{}, s.err
}
func (s *stubAdminLeaveClient) UpdateLeaveType(context.Context, *oaV1.UpdateLeaveTypeRequest, ...grpc.CallOption) (*oaV1.LeaveType, error) {
	return &oaV1.LeaveType{}, s.err
}
func (s *stubAdminLeaveClient) ListLeaveTypes(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*oaV1.ListLeaveTypesResponse, error) {
	return &oaV1.ListLeaveTypesResponse{}, s.err
}
func (s *stubAdminLeaveClient) GrantLeaveBalance(context.Context, *oaV1.GrantLeaveBalanceRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminLeaveClient) ListLeaveBalances(context.Context, *oaV1.ListLeaveBalancesRequest, ...grpc.CallOption) (*oaV1.ListLeaveBalancesResponse, error) {
	return &oaV1.ListLeaveBalancesResponse{}, s.err
}
func (s *stubAdminLeaveClient) SubmitLeaveApplication(context.Context, *oaV1.SubmitLeaveApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitLeaveApplicationResponse, error) {
	return &oaV1.SubmitLeaveApplicationResponse{}, s.err
}
func (s *stubAdminLeaveClient) ListLeaveApplications(context.Context, *oaV1.ListLeaveApplicationsRequest, ...grpc.CallOption) (*oaV1.ListLeaveApplicationsResponse, error) {
	return &oaV1.ListLeaveApplicationsResponse{}, s.err
}
func (s *stubAdminLeaveClient) GetLeaveApplication(context.Context, *oaV1.GetLeaveApplicationRequest, ...grpc.CallOption) (*oaV1.LeaveApplication, error) {
	return &oaV1.LeaveApplication{}, s.err
}

type stubAdminOutingClient struct {
	oaV1.OutingServiceClient
	err error
}

func (s *stubAdminOutingClient) SubmitOutingApplication(context.Context, *oaV1.SubmitOutingApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitOutingApplicationResponse, error) {
	return &oaV1.SubmitOutingApplicationResponse{}, s.err
}
func (s *stubAdminOutingClient) ListOutingApplications(context.Context, *oaV1.ListOutingApplicationsRequest, ...grpc.CallOption) (*oaV1.ListOutingApplicationsResponse, error) {
	return &oaV1.ListOutingApplicationsResponse{}, s.err
}
func (s *stubAdminOutingClient) GetOutingApplication(context.Context, *oaV1.GetOutingApplicationRequest, ...grpc.CallOption) (*oaV1.OutingApplication, error) {
	return &oaV1.OutingApplication{}, s.err
}

type stubAdminOvertimeClient struct {
	oaV1.OvertimeServiceClient
	err error
}

func (s *stubAdminOvertimeClient) SubmitOvertimeApplication(context.Context, *oaV1.SubmitOvertimeApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitOvertimeApplicationResponse, error) {
	return &oaV1.SubmitOvertimeApplicationResponse{}, s.err
}
func (s *stubAdminOvertimeClient) ListOvertimeApplications(context.Context, *oaV1.ListOvertimeApplicationsRequest, ...grpc.CallOption) (*oaV1.ListOvertimeApplicationsResponse, error) {
	return &oaV1.ListOvertimeApplicationsResponse{}, s.err
}
func (s *stubAdminOvertimeClient) GetOvertimeApplication(context.Context, *oaV1.GetOvertimeApplicationRequest, ...grpc.CallOption) (*oaV1.OvertimeApplication, error) {
	return &oaV1.OvertimeApplication{}, s.err
}

type stubAdminSealClient struct {
	oaV1.SealApplicationServiceClient
	err error
}

func (s *stubAdminSealClient) SubmitSealApplication(context.Context, *oaV1.SubmitSealApplicationRequest, ...grpc.CallOption) (*oaV1.SubmitSealApplicationResponse, error) {
	return &oaV1.SubmitSealApplicationResponse{}, s.err
}
func (s *stubAdminSealClient) ListSealApplications(context.Context, *oaV1.ListSealApplicationsRequest, ...grpc.CallOption) (*oaV1.ListSealApplicationsResponse, error) {
	return &oaV1.ListSealApplicationsResponse{}, s.err
}
func (s *stubAdminSealClient) GetSealApplication(context.Context, *oaV1.GetSealApplicationRequest, ...grpc.CallOption) (*oaV1.SealApplication, error) {
	return &oaV1.SealApplication{}, s.err
}

type stubAdminWorkflowClient struct {
	oaV1.WorkflowServiceClient
	err error
}

func (s *stubAdminWorkflowClient) SubmitApply(context.Context, *oaV1.SubmitApplyRequest, ...grpc.CallOption) (*oaV1.SubmitApplyResponse, error) {
	return &oaV1.SubmitApplyResponse{}, s.err
}
func (s *stubAdminWorkflowClient) WithdrawApply(context.Context, *oaV1.WithdrawApplyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminWorkflowClient) GetApplyForm(context.Context, *oaV1.GetApplyFormRequest, ...grpc.CallOption) (*oaV1.GetApplyFormResponse, error) {
	return &oaV1.GetApplyFormResponse{}, s.err
}
func (s *stubAdminWorkflowClient) ListWorkflowDefinition(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*oaV1.ListWorkflowDefinitionResponse, error) {
	return &oaV1.ListWorkflowDefinitionResponse{}, s.err
}
func (s *stubAdminWorkflowClient) GetWorkflowDefinition(context.Context, *oaV1.GetWorkflowDefinitionRequest, ...grpc.CallOption) (*oaV1.WorkflowDefinition, error) {
	return &oaV1.WorkflowDefinition{}, s.err
}
func (s *stubAdminWorkflowClient) CreateWorkflowDefinition(context.Context, *oaV1.CreateWorkflowDefinitionRequest, ...grpc.CallOption) (*oaV1.WorkflowDefinition, error) {
	return &oaV1.WorkflowDefinition{}, s.err
}
func (s *stubAdminWorkflowClient) UpdateWorkflowDefinition(context.Context, *oaV1.UpdateWorkflowDefinitionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminWorkflowClient) GetMyTasks(context.Context, *oaV1.GetMyTasksRequest, ...grpc.CallOption) (*oaV1.GetMyTasksResponse, error) {
	return &oaV1.GetMyTasksResponse{}, s.err
}
func (s *stubAdminWorkflowClient) GetTask(context.Context, *oaV1.GetTaskRequest, ...grpc.CallOption) (*oaV1.GetTaskResponse, error) {
	return &oaV1.GetTaskResponse{}, s.err
}
func (s *stubAdminWorkflowClient) AuditTask(context.Context, *oaV1.AuditTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminWorkflowClient) RemindTask(context.Context, *oaV1.RemindTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminWorkflowClient) ReturnTask(context.Context, *oaV1.ReturnTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminWorkflowClient) ListReturnableNodes(context.Context, *oaV1.ListReturnableNodesRequest, ...grpc.CallOption) (*oaV1.ListReturnableNodesResponse, error) {
	return &oaV1.ListReturnableNodesResponse{}, s.err
}
func (s *stubAdminWorkflowClient) ExportWorkflowDefinition(context.Context, *oaV1.GetWorkflowDefinitionRequest, ...grpc.CallOption) (*oaV1.ExportWorkflowDefinitionResponse, error) {
	return &oaV1.ExportWorkflowDefinitionResponse{}, s.err
}
func (s *stubAdminWorkflowClient) ImportWorkflowDefinition(context.Context, *oaV1.ImportWorkflowDefinitionRequest, ...grpc.CallOption) (*oaV1.WorkflowDefinition, error) {
	return &oaV1.WorkflowDefinition{}, s.err
}
func (s *stubAdminWorkflowClient) SetWorkflowDelegation(context.Context, *oaV1.SetWorkflowDelegationRequest, ...grpc.CallOption) (*oaV1.WorkflowDelegation, error) {
	return &oaV1.WorkflowDelegation{}, s.err
}
func (s *stubAdminWorkflowClient) ListWorkflowDelegation(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*oaV1.ListWorkflowDelegationResponse, error) {
	return &oaV1.ListWorkflowDelegationResponse{}, s.err
}
func (s *stubAdminWorkflowClient) DeleteWorkflowDelegation(context.Context, *oaV1.DeleteWorkflowDelegationRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminDashboardClient struct {
	dashboardV1.DashboardServiceClient
	err error
}

func (s *stubAdminDashboardClient) GetOverview(context.Context, *emptypb.Empty, ...grpc.CallOption) (*dashboardV1.OaDashboardOverviewResponse, error) {
	return &dashboardV1.OaDashboardOverviewResponse{}, s.err
}
func (s *stubAdminDashboardClient) GetOaTrend(context.Context, *dashboardV1.GetOaTrendRequest, ...grpc.CallOption) (*dashboardV1.OaTrendResponse, error) {
	return &dashboardV1.OaTrendResponse{}, s.err
}
func (s *stubAdminDashboardClient) GetOaInstanceStatusDistribution(context.Context, *emptypb.Empty, ...grpc.CallOption) (*dashboardV1.OaDistributionResponse, error) {
	return &dashboardV1.OaDistributionResponse{}, s.err
}
func (s *stubAdminDashboardClient) GetOaAttendanceDayResultDistribution(context.Context, *emptypb.Empty, ...grpc.CallOption) (*dashboardV1.OaDistributionResponse, error) {
	return &dashboardV1.OaDistributionResponse{}, s.err
}

type stubAdminRedisCacheMonitorClient struct {
	redisCacheV1.RedisCacheMonitorServiceClient
	resp *redisCacheV1.RedisCacheMonitorInfo
	err  error
}

func (s *stubAdminRedisCacheMonitorClient) Get(context.Context, *redisCacheV1.GetRedisCacheMonitorRequest, ...grpc.CallOption) (*redisCacheV1.RedisCacheMonitorInfo, error) {
	return s.resp, s.err
}

// --- Tests ---

func TestAdminAttendanceService(t *testing.T) {
	svc := NewAttendanceService(adminTestBootstrapCtx(), &stubAdminAttendanceClient{})
	ctx := context.Background()

	_, err := svc.ListAttendanceRecords(ctx, &oaV1.ListAttendanceRecordsRequest{})
	require.NoError(t, err)
	_, err = svc.GetAttendanceSetting(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.UpdateAttendanceSetting(ctx, &oaV1.AttendanceSetting{})
	require.NoError(t, err)
	_, err = svc.RunDailySettlement(ctx, &oaV1.RunDailySettlementRequest{})
	require.NoError(t, err)
	_, err = svc.UpsertHoliday(ctx, &oaV1.Holiday{})
	require.NoError(t, err)
	_, err = svc.DeleteHoliday(ctx, &oaV1.DeleteHolidayRequest{})
	require.NoError(t, err)
	_, err = svc.ListHolidays(ctx, &oaV1.ListHolidaysRequest{})
	require.NoError(t, err)
	_, err = svc.UpsertGeofence(ctx, &oaV1.Geofence{})
	require.NoError(t, err)
	_, err = svc.DeleteGeofence(ctx, &oaV1.DeleteGeofenceRequest{})
	require.NoError(t, err)
	_, err = svc.ListGeofences(ctx, &oaV1.ListGeofencesRequest{})
	require.NoError(t, err)
	_, err = svc.UpsertWifiFingerprint(ctx, &oaV1.WifiFingerprint{})
	require.NoError(t, err)
	_, err = svc.DeleteWifiFingerprint(ctx, &oaV1.DeleteWifiFingerprintRequest{})
	require.NoError(t, err)
	_, err = svc.ListWifiFingerprints(ctx, &oaV1.ListWifiFingerprintsRequest{})
	require.NoError(t, err)
}

func TestAdminOAApplicationAndSupportServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	ctx := context.Background()

	bt := NewBusinessTripService(bctx, &stubAdminBusinessTripClient{})
	_, err := bt.SubmitBusinessTripApplication(ctx, &oaV1.SubmitBusinessTripApplicationRequest{})
	require.NoError(t, err)
	_, err = bt.ListBusinessTripApplications(ctx, &oaV1.ListBusinessTripApplicationsRequest{})
	require.NoError(t, err)
	_, err = bt.GetBusinessTripApplication(ctx, &oaV1.GetBusinessTripApplicationRequest{})
	require.NoError(t, err)

	ex := NewExpenseService(bctx, &stubAdminExpenseClient{})
	_, err = ex.SubmitExpenseApplication(ctx, &oaV1.SubmitExpenseApplicationRequest{})
	require.NoError(t, err)
	_, err = ex.ListExpenseApplications(ctx, &oaV1.ListExpenseApplicationsRequest{})
	require.NoError(t, err)
	_, err = ex.GetExpenseApplication(ctx, &oaV1.GetExpenseApplicationRequest{})
	require.NoError(t, err)

	lv := NewLeaveService(bctx, &stubAdminLeaveClient{})
	_, err = lv.CreateLeaveType(ctx, &oaV1.CreateLeaveTypeRequest{})
	require.NoError(t, err)
	_, err = lv.UpdateLeaveType(ctx, &oaV1.UpdateLeaveTypeRequest{})
	require.NoError(t, err)
	_, err = lv.ListLeaveTypes(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lv.GrantLeaveBalance(ctx, &oaV1.GrantLeaveBalanceRequest{})
	require.NoError(t, err)
	_, err = lv.ListLeaveBalances(ctx, &oaV1.ListLeaveBalancesRequest{})
	require.NoError(t, err)
	_, err = lv.SubmitLeaveApplication(ctx, &oaV1.SubmitLeaveApplicationRequest{})
	require.NoError(t, err)
	_, err = lv.ListLeaveApplications(ctx, &oaV1.ListLeaveApplicationsRequest{})
	require.NoError(t, err)
	_, err = lv.GetLeaveApplication(ctx, &oaV1.GetLeaveApplicationRequest{})
	require.NoError(t, err)

	out := NewOutingService(bctx, &stubAdminOutingClient{})
	_, err = out.SubmitOutingApplication(ctx, &oaV1.SubmitOutingApplicationRequest{})
	require.NoError(t, err)
	_, err = out.ListOutingApplications(ctx, &oaV1.ListOutingApplicationsRequest{})
	require.NoError(t, err)
	_, err = out.GetOutingApplication(ctx, &oaV1.GetOutingApplicationRequest{})
	require.NoError(t, err)

	ot := NewOvertimeService(bctx, &stubAdminOvertimeClient{})
	_, err = ot.SubmitOvertimeApplication(ctx, &oaV1.SubmitOvertimeApplicationRequest{})
	require.NoError(t, err)
	_, err = ot.ListOvertimeApplications(ctx, &oaV1.ListOvertimeApplicationsRequest{})
	require.NoError(t, err)
	_, err = ot.GetOvertimeApplication(ctx, &oaV1.GetOvertimeApplicationRequest{})
	require.NoError(t, err)

	seal := NewSealApplicationService(bctx, &stubAdminSealClient{})
	_, err = seal.SubmitSealApplication(ctx, &oaV1.SubmitSealApplicationRequest{})
	require.NoError(t, err)
	_, err = seal.ListSealApplications(ctx, &oaV1.ListSealApplicationsRequest{})
	require.NoError(t, err)
	_, err = seal.GetSealApplication(ctx, &oaV1.GetSealApplicationRequest{})
	require.NoError(t, err)

	dash := NewDashboardService(bctx, &stubAdminDashboardClient{})
	_, err = dash.GetOverview(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = dash.GetOaTrend(ctx, &dashboardV1.GetOaTrendRequest{})
	require.NoError(t, err)
	_, err = dash.GetOaInstanceStatusDistribution(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = dash.GetOaAttendanceDayResultDistribution(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	rc := NewRedisCacheMonitorService(bctx, &stubAdminRedisCacheMonitorClient{resp: &redisCacheV1.RedisCacheMonitorInfo{}})
	got, err := rc.Get(ctx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err)
	assert.NotNil(t, got)
}

func TestAdminWorkflowService(t *testing.T) {
	client := &stubAdminWorkflowClient{}
	svc := NewWorkflowService(adminTestBootstrapCtx(), client)
	ctx := context.Background()

	runAll := func(expectErr bool) {
		check := func(err error) {
			if expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		}
		_, err := svc.SubmitApply(ctx, &oaV1.SubmitApplyRequest{})
		check(err)
		_, err = svc.WithdrawApply(ctx, &oaV1.WithdrawApplyRequest{})
		check(err)
		_, err = svc.GetApplyForm(ctx, &oaV1.GetApplyFormRequest{})
		check(err)
		_, err = svc.ListWorkflowDefinition(ctx, &paginationV1.PagingRequest{})
		check(err)
		_, err = svc.GetWorkflowDefinition(ctx, &oaV1.GetWorkflowDefinitionRequest{})
		check(err)
		_, err = svc.CreateWorkflowDefinition(ctx, &oaV1.CreateWorkflowDefinitionRequest{})
		check(err)
		_, err = svc.UpdateWorkflowDefinition(ctx, &oaV1.UpdateWorkflowDefinitionRequest{})
		check(err)
		_, err = svc.GetMyTasks(ctx, &oaV1.GetMyTasksRequest{})
		check(err)
		_, err = svc.GetTask(ctx, &oaV1.GetTaskRequest{})
		check(err)
		_, err = svc.AuditTask(ctx, &oaV1.AuditTaskRequest{})
		check(err)
		_, err = svc.RemindTask(ctx, &oaV1.RemindTaskRequest{})
		check(err)
		_, err = svc.ReturnTask(ctx, &oaV1.ReturnTaskRequest{})
		check(err)
		_, err = svc.ListReturnableNodes(ctx, &oaV1.ListReturnableNodesRequest{})
		check(err)
		_, err = svc.ExportWorkflowDefinition(ctx, &oaV1.GetWorkflowDefinitionRequest{})
		check(err)
		_, err = svc.ImportWorkflowDefinition(ctx, &oaV1.ImportWorkflowDefinitionRequest{})
		check(err)
		_, err = svc.SetWorkflowDelegation(ctx, &oaV1.SetWorkflowDelegationRequest{})
		check(err)
		_, err = svc.ListWorkflowDelegation(ctx, &paginationV1.PagingRequest{})
		check(err)
		_, err = svc.DeleteWorkflowDelegation(ctx, &oaV1.DeleteWorkflowDelegationRequest{})
		check(err)
	}

	runAll(false)
	client.err = errors.New("wf boom")
	runAll(true)
}
