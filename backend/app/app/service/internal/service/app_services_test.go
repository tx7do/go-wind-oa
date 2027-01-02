package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

func appTestBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContext(context.Background(), nil)
}

func appAuthedCtx(userID, tenantID int64, username string) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   userID,
		TenantId: trans.Ptr(tenantID),
		Username: trans.Ptr(username),
	})
}

// --- Stub gRPC Clients ---

type stubAppAttendanceClient struct {
	oaV1.AttendanceServiceClient
	checkInResp *oaV1.AttendanceRecord
	checkInErr  error
	myResp      *oaV1.ListAttendanceRecordsResponse
	myErr       error
}

func (s *stubAppAttendanceClient) CheckIn(_ context.Context, _ *oaV1.CheckInRequest, _ ...grpc.CallOption) (*oaV1.AttendanceRecord, error) {
	return s.checkInResp, s.checkInErr
}
func (s *stubAppAttendanceClient) GetMyAttendanceRecords(_ context.Context, _ *oaV1.GetMyAttendanceRecordsRequest, _ ...grpc.CallOption) (*oaV1.ListAttendanceRecordsResponse, error) {
	return s.myResp, s.myErr
}

type stubAppAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	lastLoginReq   *authenticationV1.LoginRequest
	lastLogoutReq  *authenticationV1.LogoutRequest
	lastRefreshReq *authenticationV1.LoginRequest
	loginResp      *authenticationV1.LoginResponse
	loginErr       error
	logoutErr      error
	refreshResp    *authenticationV1.LoginResponse
	refreshErr     error
}

func (s *stubAppAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.lastLoginReq = req
	return s.loginResp, s.loginErr
}
func (s *stubAppAuthClient) Logout(_ context.Context, req *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastLogoutReq = req
	if s.logoutErr != nil {
		return nil, s.logoutErr
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppAuthClient) RefreshToken(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.lastRefreshReq = req
	return s.refreshResp, s.refreshErr
}

type stubAppBusinessTripClient struct {
	oaV1.BusinessTripServiceClient
	lastListReq *oaV1.ListBusinessTripApplicationsRequest
	submitResp  *oaV1.SubmitBusinessTripApplicationResponse
	submitErr   error
	listResp    *oaV1.ListBusinessTripApplicationsResponse
	listErr     error
	getResp     *oaV1.BusinessTripApplication
	getErr      error
}

func (s *stubAppBusinessTripClient) SubmitBusinessTripApplication(_ context.Context, _ *oaV1.SubmitBusinessTripApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitBusinessTripApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppBusinessTripClient) ListBusinessTripApplications(_ context.Context, req *oaV1.ListBusinessTripApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListBusinessTripApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppBusinessTripClient) GetBusinessTripApplication(_ context.Context, _ *oaV1.GetBusinessTripApplicationRequest, _ ...grpc.CallOption) (*oaV1.BusinessTripApplication, error) {
	return s.getResp, s.getErr
}

type stubAppExpenseClient struct {
	oaV1.ExpenseServiceClient
	lastListReq *oaV1.ListExpenseApplicationsRequest
	submitResp  *oaV1.SubmitExpenseApplicationResponse
	submitErr   error
	listResp    *oaV1.ListExpenseApplicationsResponse
	listErr     error
	getResp     *oaV1.ExpenseApplication
	getErr      error
}

func (s *stubAppExpenseClient) SubmitExpenseApplication(_ context.Context, _ *oaV1.SubmitExpenseApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitExpenseApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppExpenseClient) ListExpenseApplications(_ context.Context, req *oaV1.ListExpenseApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListExpenseApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppExpenseClient) GetExpenseApplication(_ context.Context, _ *oaV1.GetExpenseApplicationRequest, _ ...grpc.CallOption) (*oaV1.ExpenseApplication, error) {
	return s.getResp, s.getErr
}

type stubAppInternalMessageClient struct {
	internalMessageV1.InternalMessageServiceClient
	resp *internalMessageV1.ListInternalMessageResponse
	err  error
}

func (s *stubAppInternalMessageClient) ListMyMessages(_ context.Context, _ *internalMessageV1.ListMyMessagesRequest, _ ...grpc.CallOption) (*internalMessageV1.ListInternalMessageResponse, error) {
	return s.resp, s.err
}

type stubAppSSEPublisher struct {
	streamID sse.StreamID
	event    *sse.Event
	calls    int
}

func (p *stubAppSSEPublisher) Publish(_ context.Context, streamId sse.StreamID, event *sse.Event) {
	p.streamID = streamId
	p.event = event
	p.calls++
}

type stubAppLeaveClient struct {
	oaV1.LeaveServiceClient
	lastListReq    *oaV1.ListLeaveApplicationsRequest
	lastBalanceReq *oaV1.ListLeaveBalancesRequest
	submitResp     *oaV1.SubmitLeaveApplicationResponse
	submitErr      error
	listResp       *oaV1.ListLeaveApplicationsResponse
	listErr        error
	getResp        *oaV1.LeaveApplication
	getErr         error
	typesResp      *oaV1.ListLeaveTypesResponse
	typesErr       error
	balanceResp    *oaV1.ListLeaveBalancesResponse
	balanceErr     error
}

func (s *stubAppLeaveClient) SubmitLeaveApplication(_ context.Context, _ *oaV1.SubmitLeaveApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitLeaveApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppLeaveClient) ListLeaveApplications(_ context.Context, req *oaV1.ListLeaveApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListLeaveApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppLeaveClient) GetLeaveApplication(_ context.Context, _ *oaV1.GetLeaveApplicationRequest, _ ...grpc.CallOption) (*oaV1.LeaveApplication, error) {
	return s.getResp, s.getErr
}
func (s *stubAppLeaveClient) ListLeaveTypes(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*oaV1.ListLeaveTypesResponse, error) {
	return s.typesResp, s.typesErr
}
func (s *stubAppLeaveClient) ListLeaveBalances(_ context.Context, req *oaV1.ListLeaveBalancesRequest, _ ...grpc.CallOption) (*oaV1.ListLeaveBalancesResponse, error) {
	s.lastBalanceReq = req
	return s.balanceResp, s.balanceErr
}

type stubAppOrgUnitClient struct {
	identityV1.OrgUnitServiceClient
	listResp *identityV1.ListOrgUnitResponse
	listErr  error
	getResp  *identityV1.OrgUnit
	getErr   error
}

func (s *stubAppOrgUnitClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListOrgUnitResponse, error) {
	return s.listResp, s.listErr
}
func (s *stubAppOrgUnitClient) Get(_ context.Context, _ *identityV1.GetOrgUnitRequest, _ ...grpc.CallOption) (*identityV1.OrgUnit, error) {
	return s.getResp, s.getErr
}

type stubAppOutingClient struct {
	oaV1.OutingServiceClient
	lastListReq *oaV1.ListOutingApplicationsRequest
	submitResp  *oaV1.SubmitOutingApplicationResponse
	submitErr   error
	listResp    *oaV1.ListOutingApplicationsResponse
	listErr     error
	getResp     *oaV1.OutingApplication
	getErr      error
}

func (s *stubAppOutingClient) SubmitOutingApplication(_ context.Context, _ *oaV1.SubmitOutingApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitOutingApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppOutingClient) ListOutingApplications(_ context.Context, req *oaV1.ListOutingApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListOutingApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppOutingClient) GetOutingApplication(_ context.Context, _ *oaV1.GetOutingApplicationRequest, _ ...grpc.CallOption) (*oaV1.OutingApplication, error) {
	return s.getResp, s.getErr
}

type stubAppOvertimeClient struct {
	oaV1.OvertimeServiceClient
	lastListReq *oaV1.ListOvertimeApplicationsRequest
	submitResp  *oaV1.SubmitOvertimeApplicationResponse
	submitErr   error
	listResp    *oaV1.ListOvertimeApplicationsResponse
	listErr     error
	getResp     *oaV1.OvertimeApplication
	getErr      error
}

func (s *stubAppOvertimeClient) SubmitOvertimeApplication(_ context.Context, _ *oaV1.SubmitOvertimeApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitOvertimeApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppOvertimeClient) ListOvertimeApplications(_ context.Context, req *oaV1.ListOvertimeApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListOvertimeApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppOvertimeClient) GetOvertimeApplication(_ context.Context, _ *oaV1.GetOvertimeApplicationRequest, _ ...grpc.CallOption) (*oaV1.OvertimeApplication, error) {
	return s.getResp, s.getErr
}

type stubAppSealClient struct {
	oaV1.SealApplicationServiceClient
	lastListReq *oaV1.ListSealApplicationsRequest
	submitResp  *oaV1.SubmitSealApplicationResponse
	submitErr   error
	listResp    *oaV1.ListSealApplicationsResponse
	listErr     error
	getResp     *oaV1.SealApplication
	getErr      error
}

func (s *stubAppSealClient) SubmitSealApplication(_ context.Context, _ *oaV1.SubmitSealApplicationRequest, _ ...grpc.CallOption) (*oaV1.SubmitSealApplicationResponse, error) {
	return s.submitResp, s.submitErr
}
func (s *stubAppSealClient) ListSealApplications(_ context.Context, req *oaV1.ListSealApplicationsRequest, _ ...grpc.CallOption) (*oaV1.ListSealApplicationsResponse, error) {
	s.lastListReq = req
	return s.listResp, s.listErr
}
func (s *stubAppSealClient) GetSealApplication(_ context.Context, _ *oaV1.GetSealApplicationRequest, _ ...grpc.CallOption) (*oaV1.SealApplication, error) {
	return s.getResp, s.getErr
}

type stubAppUserClient struct {
	identityV1.UserServiceClient
	lastGetReq    *identityV1.GetUserRequest
	lastUpdateReq *identityV1.UpdateUserRequest
	getResp       *identityV1.User
	getErr        error
	updateErr     error
	listResp      *identityV1.ListUserResponse
	listErr       error
}

func (s *stubAppUserClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	s.lastGetReq = req
	return s.getResp, s.getErr
}
func (s *stubAppUserClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastUpdateReq = req
	if s.updateErr != nil {
		return nil, s.updateErr
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppUserClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return s.listResp, s.listErr
}

type stubAppUserCredentialClient struct {
	authenticationV1.UserCredentialServiceClient
	lastReq *authenticationV1.ChangeCredentialRequest
	err     error
}

func (s *stubAppUserCredentialClient) ChangeCredential(_ context.Context, req *authenticationV1.ChangeCredentialRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastReq = req
	if s.err != nil {
		return nil, s.err
	}
	return &emptypb.Empty{}, nil
}

type stubAppWorkflowClient struct {
	oaV1.WorkflowServiceClient
	err             error
	submitResp      *oaV1.SubmitApplyResponse
	myTasksResp     *oaV1.GetMyTasksResponse
	getTaskResp     *oaV1.GetTaskResponse
	returnableResp  *oaV1.ListReturnableNodesResponse
	getApplyResp    *oaV1.GetApplyFormResponse
}

func (s *stubAppWorkflowClient) SubmitApply(_ context.Context, _ *oaV1.SubmitApplyRequest, _ ...grpc.CallOption) (*oaV1.SubmitApplyResponse, error) {
	return s.submitResp, s.err
}
func (s *stubAppWorkflowClient) AuditTask(_ context.Context, _ *oaV1.AuditTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppWorkflowClient) WithdrawApply(_ context.Context, _ *oaV1.WithdrawApplyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppWorkflowClient) GetMyTasks(_ context.Context, _ *oaV1.GetMyTasksRequest, _ ...grpc.CallOption) (*oaV1.GetMyTasksResponse, error) {
	return s.myTasksResp, s.err
}
func (s *stubAppWorkflowClient) GetTask(_ context.Context, _ *oaV1.GetTaskRequest, _ ...grpc.CallOption) (*oaV1.GetTaskResponse, error) {
	return s.getTaskResp, s.err
}
func (s *stubAppWorkflowClient) RemindTask(_ context.Context, _ *oaV1.RemindTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppWorkflowClient) ReturnTask(_ context.Context, _ *oaV1.ReturnTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &emptypb.Empty{}, nil
}
func (s *stubAppWorkflowClient) ListReturnableNodes(_ context.Context, _ *oaV1.ListReturnableNodesRequest, _ ...grpc.CallOption) (*oaV1.ListReturnableNodesResponse, error) {
	return s.returnableResp, s.err
}
func (s *stubAppWorkflowClient) GetApplyForm(_ context.Context, _ *oaV1.GetApplyFormRequest, _ ...grpc.CallOption) (*oaV1.GetApplyFormResponse, error) {
	return s.getApplyResp, s.err
}

type stubAppFileClient struct {
	storageV1.FileServiceClient
	getResp *storageV1.File
	getErr  error
}

func (s *stubAppFileClient) Get(_ context.Context, _ *storageV1.GetFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return s.getResp, s.getErr
}

// --- Tests ---

func TestAppAttendanceService(t *testing.T) {
	wantRec := &oaV1.AttendanceRecord{Id: trans.Ptr(int64(1))}
	wantList := &oaV1.ListAttendanceRecordsResponse{Total: 1}
	client := &stubAppAttendanceClient{checkInResp: wantRec, myResp: wantList}
	svc := NewAttendanceService(appTestBootstrapCtx(), client)

	rec, err := svc.CheckIn(context.Background(), &oaV1.CheckInRequest{})
	require.NoError(t, err)
	assert.Equal(t, wantRec, rec)

	list, err := svc.GetMyAttendanceRecords(context.Background(), &oaV1.GetMyAttendanceRecordsRequest{})
	require.NoError(t, err)
	assert.Equal(t, wantList, list)
}

func TestAppAuthenticationService(t *testing.T) {
	wantLogin := &authenticationV1.LoginResponse{AccessToken: "tok"}
	client := &stubAppAuthClient{loginResp: wantLogin, refreshResp: wantLogin}
	svc := NewAuthenticationService(appTestBootstrapCtx(), client)

	// nil checks
	_, err := svc.Login(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.Logout(context.Background(), &emptypb.Empty{})
	require.Error(t, err)

	// Login sets client type app
	resp, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, wantLogin, resp)
	assert.Equal(t, authenticationV1.ClientType_app, client.lastLoginReq.GetClientType())

	// RefreshToken sets client type app and grant type refresh_token
	resp, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, wantLogin, resp)
	assert.Equal(t, authenticationV1.ClientType_app, client.lastRefreshReq.GetClientType())
	assert.Equal(t, authenticationV1.GrantType_refresh_token, client.lastRefreshReq.GetGrantType())

	// Logout passes user id and app client type
	_, err = svc.Logout(appAuthedCtx(42, 1, "alice"), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(42), client.lastLogoutReq.GetUserId())
	assert.Equal(t, authenticationV1.ClientType_app, client.lastLogoutReq.GetClientType())
}

func TestAppOAApplicationServices(t *testing.T) {
	ctx := appAuthedCtx(10, 1, "alice")
	ownerID := int64(10)
	otherID := int64(99)
	boom := errors.New("rpc boom")

	t.Run("BusinessTrip", func(t *testing.T) {
		client := &stubAppBusinessTripClient{
			submitResp: &oaV1.SubmitBusinessTripApplicationResponse{},
			listResp:   &oaV1.ListBusinessTripApplicationsResponse{},
			getResp:    &oaV1.BusinessTripApplication{CreatedBy: &ownerID},
		}
		svc := NewBusinessTripService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitBusinessTripApplication(ctx, &oaV1.SubmitBusinessTripApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListBusinessTripApplications(context.Background(), &oaV1.ListBusinessTripApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListBusinessTripApplications(ctx, &oaV1.ListBusinessTripApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		item, err := svc.GetBusinessTripApplication(ctx, &oaV1.GetBusinessTripApplicationRequest{})
		require.NoError(t, err)
		assert.Equal(t, ownerID, item.GetCreatedBy())

		client.getResp = &oaV1.BusinessTripApplication{CreatedBy: &otherID}
		_, err = svc.GetBusinessTripApplication(ctx, &oaV1.GetBusinessTripApplicationRequest{})
		require.Error(t, err)

		client.getErr = boom
		_, err = svc.GetBusinessTripApplication(ctx, &oaV1.GetBusinessTripApplicationRequest{})
		require.ErrorIs(t, err, boom)
	})

	t.Run("Expense", func(t *testing.T) {
		client := &stubAppExpenseClient{
			submitResp: &oaV1.SubmitExpenseApplicationResponse{},
			listResp:   &oaV1.ListExpenseApplicationsResponse{},
			getResp:    &oaV1.ExpenseApplication{CreatedBy: &ownerID},
		}
		svc := NewExpenseService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitExpenseApplication(ctx, &oaV1.SubmitExpenseApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListExpenseApplications(context.Background(), &oaV1.ListExpenseApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListExpenseApplications(ctx, &oaV1.ListExpenseApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		_, err = svc.GetExpenseApplication(ctx, &oaV1.GetExpenseApplicationRequest{})
		require.NoError(t, err)

		client.getResp = &oaV1.ExpenseApplication{CreatedBy: &otherID}
		_, err = svc.GetExpenseApplication(ctx, &oaV1.GetExpenseApplicationRequest{})
		require.Error(t, err)

		client.getErr = boom
		_, err = svc.GetExpenseApplication(ctx, &oaV1.GetExpenseApplicationRequest{})
		require.ErrorIs(t, err, boom)
	})

	t.Run("Leave", func(t *testing.T) {
		client := &stubAppLeaveClient{
			submitResp:  &oaV1.SubmitLeaveApplicationResponse{},
			listResp:    &oaV1.ListLeaveApplicationsResponse{},
			getResp:     &oaV1.LeaveApplication{CreatedBy: &ownerID},
			typesResp:   &oaV1.ListLeaveTypesResponse{},
			balanceResp: &oaV1.ListLeaveBalancesResponse{},
		}
		svc := NewLeaveService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitLeaveApplication(ctx, &oaV1.SubmitLeaveApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListLeaveApplications(context.Background(), &oaV1.ListLeaveApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListLeaveApplications(ctx, &oaV1.ListLeaveApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		_, err = svc.GetLeaveApplication(ctx, &oaV1.GetLeaveApplicationRequest{})
		require.NoError(t, err)
		client.getResp = &oaV1.LeaveApplication{CreatedBy: &otherID}
		_, err = svc.GetLeaveApplication(ctx, &oaV1.GetLeaveApplicationRequest{})
		require.Error(t, err)
		client.getErr = boom
		_, err = svc.GetLeaveApplication(ctx, &oaV1.GetLeaveApplicationRequest{})
		require.ErrorIs(t, err, boom)

		_, err = svc.ListLeaveTypes(ctx, &paginationV1.PagingRequest{})
		require.NoError(t, err)

		_, err = svc.ListLeaveBalances(context.Background(), &oaV1.ListLeaveBalancesRequest{})
		require.Error(t, err)
		_, err = svc.ListLeaveBalances(ctx, &oaV1.ListLeaveBalancesRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastBalanceReq.GetUserId())
	})

	t.Run("Outing", func(t *testing.T) {
		client := &stubAppOutingClient{
			submitResp: &oaV1.SubmitOutingApplicationResponse{},
			listResp:   &oaV1.ListOutingApplicationsResponse{},
			getResp:    &oaV1.OutingApplication{CreatedBy: &ownerID},
		}
		svc := NewOutingService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitOutingApplication(ctx, &oaV1.SubmitOutingApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListOutingApplications(context.Background(), &oaV1.ListOutingApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListOutingApplications(ctx, &oaV1.ListOutingApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		_, err = svc.GetOutingApplication(ctx, &oaV1.GetOutingApplicationRequest{})
		require.NoError(t, err)
		client.getResp = &oaV1.OutingApplication{CreatedBy: &otherID}
		_, err = svc.GetOutingApplication(ctx, &oaV1.GetOutingApplicationRequest{})
		require.Error(t, err)
		client.getErr = boom
		_, err = svc.GetOutingApplication(ctx, &oaV1.GetOutingApplicationRequest{})
		require.ErrorIs(t, err, boom)
	})

	t.Run("Overtime", func(t *testing.T) {
		client := &stubAppOvertimeClient{
			submitResp: &oaV1.SubmitOvertimeApplicationResponse{},
			listResp:   &oaV1.ListOvertimeApplicationsResponse{},
			getResp:    &oaV1.OvertimeApplication{CreatedBy: &ownerID},
		}
		svc := NewOvertimeService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitOvertimeApplication(ctx, &oaV1.SubmitOvertimeApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListOvertimeApplications(context.Background(), &oaV1.ListOvertimeApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListOvertimeApplications(ctx, &oaV1.ListOvertimeApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		_, err = svc.GetOvertimeApplication(ctx, &oaV1.GetOvertimeApplicationRequest{})
		require.NoError(t, err)
		client.getResp = &oaV1.OvertimeApplication{CreatedBy: &otherID}
		_, err = svc.GetOvertimeApplication(ctx, &oaV1.GetOvertimeApplicationRequest{})
		require.Error(t, err)
		client.getErr = boom
		_, err = svc.GetOvertimeApplication(ctx, &oaV1.GetOvertimeApplicationRequest{})
		require.ErrorIs(t, err, boom)
	})

	t.Run("SealApplication", func(t *testing.T) {
		client := &stubAppSealClient{
			submitResp: &oaV1.SubmitSealApplicationResponse{},
			listResp:   &oaV1.ListSealApplicationsResponse{},
			getResp:    &oaV1.SealApplication{CreatedBy: &ownerID},
		}
		svc := NewSealApplicationService(appTestBootstrapCtx(), client)

		_, err := svc.SubmitSealApplication(ctx, &oaV1.SubmitSealApplicationRequest{})
		require.NoError(t, err)

		_, err = svc.ListSealApplications(context.Background(), &oaV1.ListSealApplicationsRequest{})
		require.Error(t, err)
		_, err = svc.ListSealApplications(ctx, &oaV1.ListSealApplicationsRequest{UserId: 999})
		require.NoError(t, err)
		assert.Equal(t, int64(10), client.lastListReq.GetUserId())

		_, err = svc.GetSealApplication(ctx, &oaV1.GetSealApplicationRequest{})
		require.NoError(t, err)
		client.getResp = &oaV1.SealApplication{CreatedBy: &otherID}
		_, err = svc.GetSealApplication(ctx, &oaV1.GetSealApplicationRequest{})
		require.Error(t, err)
		client.getErr = boom
		_, err = svc.GetSealApplication(ctx, &oaV1.GetSealApplicationRequest{})
		require.ErrorIs(t, err, boom)
	})
}

func TestAppInternalMessageService(t *testing.T) {
	want := &internalMessageV1.ListInternalMessageResponse{Total: 2}
	client := &stubAppInternalMessageClient{resp: want}
	svc := NewInternalMessageService(appTestBootstrapCtx(), client)

	// nil publisher is a no-op
	svc.PublishSSE(context.Background(), "s1", []byte(`{}`))

	pub := &stubAppSSEPublisher{}
	svc.RegisterInternalMessagePublisher(pub)
	svc.PublishSSE(context.Background(), "s1", []byte(`{"ok":true}`))
	assert.Equal(t, 1, pub.calls)
	assert.Equal(t, sse.StreamID("s1"), pub.streamID)
	assert.Equal(t, []byte("notification"), pub.event.Event)
	assert.Equal(t, []byte(`{"ok":true}`), pub.event.Data)

	got, err := svc.ListMyMessages(context.Background(), &internalMessageV1.ListMyMessagesRequest{})
	require.NoError(t, err)
	assert.Equal(t, want, got)

	client.err = errors.New("fail")
	_, err = svc.ListMyMessages(context.Background(), &internalMessageV1.ListMyMessagesRequest{})
	require.Error(t, err)
}

func TestAppOrgUnitAndUserServices(t *testing.T) {
	orgClient := &stubAppOrgUnitClient{
		listResp: &identityV1.ListOrgUnitResponse{Total: 1},
		getResp:  &identityV1.OrgUnit{},
	}
	orgSvc := NewOrgUnitService(appTestBootstrapCtx(), orgClient)

	_, err := orgSvc.List(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = orgSvc.Get(context.Background(), &identityV1.GetOrgUnitRequest{})
	require.NoError(t, err)

	orgClient.listErr = errors.New("list err")
	orgClient.getErr = errors.New("get err")
	_, err = orgSvc.List(context.Background(), &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = orgSvc.Get(context.Background(), &identityV1.GetOrgUnitRequest{})
	require.Error(t, err)

	userClient := &stubAppUserClient{listResp: &identityV1.ListUserResponse{Total: 1}}
	userSvc := NewUserService(appTestBootstrapCtx(), userClient)
	_, err = userSvc.List(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	userClient.listErr = errors.New("list err")
	_, err = userSvc.List(context.Background(), &paginationV1.PagingRequest{})
	require.Error(t, err)
}

func TestAppUserProfileService(t *testing.T) {
	userClient := &stubAppUserClient{getResp: &identityV1.User{}}
	credClient := &stubAppUserCredentialClient{}
	svc := NewUserProfileService(appTestBootstrapCtx(), userClient, nil, nil, nil, nil, credClient)

	// Unauthenticated errors
	_, err := svc.GetUser(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.UpdateUser(context.Background(), &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	require.Error(t, err)
	_, err = svc.ChangePassword(context.Background(), &identityV1.ChangePasswordRequest{})
	require.Error(t, err)

	ctx := appAuthedCtx(7, 1, "bob")

	// GetUser happy + error
	_, err = svc.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(7), userClient.lastGetReq.GetId())
	userClient.getErr = errors.New("not found")
	_, err = svc.GetUser(ctx, &emptypb.Empty{})
	require.Error(t, err)

	// UpdateUser filters allowed fields and forces operator user id
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Id:   999,
		Data: &identityV1.User{},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"nickname", "tenant_id", "email", "role_id"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(7), userClient.lastUpdateReq.Id)
	assert.Equal(t, int64(7), userClient.lastUpdateReq.Data.GetId())
	assert.Equal(t, []string{"nickname", "email"}, userClient.lastUpdateReq.UpdateMask.Paths)

	// ChangePassword
	_, err = svc.ChangePassword(ctx, &identityV1.ChangePasswordRequest{
		OldPassword: "old",
		NewPassword: "new",
	})
	require.NoError(t, err)
	assert.Equal(t, "bob", credClient.lastReq.GetIdentifier())
	assert.Equal(t, "old", credClient.lastReq.GetOldCredential())
	assert.Equal(t, "new", credClient.lastReq.GetNewCredential())

	// NotImplemented methods
	_, err = svc.UploadAvatar(ctx, &identityV1.UploadAvatarRequest{})
	require.Error(t, err)
	_, err = svc.DeleteAvatar(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{})
	require.Error(t, err)
	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{})
	require.Error(t, err)
}

func TestAppWorkflowService(t *testing.T) {
	client := &stubAppWorkflowClient{
		submitResp:     &oaV1.SubmitApplyResponse{},
		myTasksResp:    &oaV1.GetMyTasksResponse{},
		getTaskResp:    &oaV1.GetTaskResponse{},
		returnableResp: &oaV1.ListReturnableNodesResponse{},
		getApplyResp:   &oaV1.GetApplyFormResponse{},
	}
	svc := NewWorkflowService(appTestBootstrapCtx(), client)
	ctx := context.Background()

	_, err := svc.SubmitApply(ctx, &oaV1.SubmitApplyRequest{})
	require.NoError(t, err)
	_, err = svc.AuditTask(ctx, &oaV1.AuditTaskRequest{})
	require.NoError(t, err)
	_, err = svc.WithdrawApply(ctx, &oaV1.WithdrawApplyRequest{})
	require.NoError(t, err)
	_, err = svc.GetMyTasks(ctx, &oaV1.GetMyTasksRequest{})
	require.NoError(t, err)
	_, err = svc.GetTask(ctx, &oaV1.GetTaskRequest{})
	require.NoError(t, err)
	_, err = svc.RemindTask(ctx, &oaV1.RemindTaskRequest{})
	require.NoError(t, err)
	_, err = svc.ReturnTask(ctx, &oaV1.ReturnTaskRequest{})
	require.NoError(t, err)
	_, err = svc.ListReturnableNodes(ctx, &oaV1.ListReturnableNodesRequest{})
	require.NoError(t, err)
	_, err = svc.GetApplyForm(ctx, &oaV1.GetApplyFormRequest{})
	require.NoError(t, err)

	client.err = errors.New("wf boom")
	_, err = svc.SubmitApply(ctx, &oaV1.SubmitApplyRequest{})
	require.Error(t, err)
	_, err = svc.AuditTask(ctx, &oaV1.AuditTaskRequest{})
	require.Error(t, err)
	_, err = svc.WithdrawApply(ctx, &oaV1.WithdrawApplyRequest{})
	require.Error(t, err)
	_, err = svc.GetMyTasks(ctx, &oaV1.GetMyTasksRequest{})
	require.Error(t, err)
	_, err = svc.GetTask(ctx, &oaV1.GetTaskRequest{})
	require.Error(t, err)
	_, err = svc.RemindTask(ctx, &oaV1.RemindTaskRequest{})
	require.Error(t, err)
	_, err = svc.ReturnTask(ctx, &oaV1.ReturnTaskRequest{})
	require.Error(t, err)
	_, err = svc.ListReturnableNodes(ctx, &oaV1.ListReturnableNodesRequest{})
	require.Error(t, err)
	_, err = svc.GetApplyForm(ctx, &oaV1.GetApplyFormRequest{})
	require.Error(t, err)
}

func TestAppFileTransferService(t *testing.T) {
	fileClient := &stubAppFileClient{}
	svc := NewFileTransferService(appTestBootstrapCtx(), nil, fileClient)
	svc.log = log.NewHelper(log.DefaultLogger)

	// parseKey edge cases
	dir, name, ext := parseKey("")
	assert.Equal(t, "", dir)
	assert.Equal(t, "", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("/a/b/")
	assert.Equal(t, "a/b", dir)
	assert.Equal(t, "", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey(".env")
	assert.Equal(t, "", dir)
	assert.Equal(t, ".env", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("/docs/README")
	assert.Equal(t, "docs", dir)
	assert.Equal(t, "README", name)
	assert.Equal(t, "", ext)

	dir, name, ext = parseKey("/docs/report.PDF")
	assert.Equal(t, "docs", dir)
	assert.Equal(t, "report", name)
	assert.Equal(t, "pdf", ext)

	dir, name, ext = parseKey("image.png")
	assert.Equal(t, "", dir)
	assert.Equal(t, "image", name)
	assert.Equal(t, "png", ext)

	// UploadFile validation paths
	_, err := svc.UploadFile(context.Background(), &storageV1.UploadFileRequest{})
	require.Error(t, err)
	_, err = svc.UploadFile(context.Background(), &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_Presign{},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "presigned upload")

	_, err = svc.UploadFile(context.Background(), &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_File{},
	})
	require.Error(t, err)
	_, err = svc.UploadFile(context.Background(), &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{},
	})
	require.Error(t, err)

	// DownloadFile auth & selector validation
	_, err = svc.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{})
	require.Error(t, err)

	ctx := appAuthedCtx(1, 10, "alice")
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{}},
	})
	require.Error(t, err)
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "http://example.com/a"},
	})
	require.Error(t, err)

	// FileId not found
	fileClient.getErr = errors.New("not found")
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.Error(t, err)

	// FileId tenant mismatch
	otherTenant := int64(20)
	fileClient.getErr = nil
	fileClient.getResp = &storageV1.File{TenantId: &otherTenant}
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tenant")
}
