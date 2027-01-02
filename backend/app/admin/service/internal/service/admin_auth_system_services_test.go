package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-oa/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	taskV1 "go-wind-oa/api/gen/go/task/service/v1"
)

// --- Stubs ---

type stubAdminAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	lastLoginReq   *authenticationV1.LoginRequest
	lastLogoutReq  *authenticationV1.LogoutRequest
	lastRefreshReq *authenticationV1.LoginRequest
	validateResp   *authenticationV1.ValidateTokenResponse
	validateErr    error
	tokensResp     *authenticationV1.GetAccessTokensResponse
	tokensErr      error
	err            error
}

func (s *stubAdminAuthClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.lastLoginReq = req
	return &authenticationV1.LoginResponse{AccessToken: "tok"}, s.err
}
func (s *stubAdminAuthClient) Logout(_ context.Context, req *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastLogoutReq = req
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminAuthClient) RefreshToken(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	s.lastRefreshReq = req
	return &authenticationV1.LoginResponse{AccessToken: "tok2"}, s.err
}
func (s *stubAdminAuthClient) RegisterUser(context.Context, *authenticationV1.RegisterUserRequest, ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	return &authenticationV1.RegisterUserResponse{}, s.err
}
func (s *stubAdminAuthClient) ValidateToken(context.Context, *authenticationV1.ValidateTokenRequest, ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return s.validateResp, s.validateErr
}
func (s *stubAdminAuthClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return s.tokensResp, s.tokensErr
}

type stubAdminLoginPolicyClient struct {
	authenticationV1.LoginPolicyServiceClient
	err error
}

func (s *stubAdminLoginPolicyClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*authenticationV1.ListLoginPolicyResponse, error) {
	return &authenticationV1.ListLoginPolicyResponse{}, s.err
}
func (s *stubAdminLoginPolicyClient) Get(context.Context, *authenticationV1.GetLoginPolicyRequest, ...grpc.CallOption) (*authenticationV1.LoginPolicy, error) {
	return &authenticationV1.LoginPolicy{}, s.err
}
func (s *stubAdminLoginPolicyClient) Create(context.Context, *authenticationV1.CreateLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminLoginPolicyClient) Update(context.Context, *authenticationV1.UpdateLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminLoginPolicyClient) Delete(context.Context, *authenticationV1.DeleteLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminMFAClient struct {
	authenticationV1.MFAServiceClient
	err error
}

func (s *stubAdminMFAClient) GetMFAStatus(context.Context, *authenticationV1.GetMFAStatusRequest, ...grpc.CallOption) (*authenticationV1.GetMFAStatusResponse, error) {
	return &authenticationV1.GetMFAStatusResponse{}, s.err
}
func (s *stubAdminMFAClient) ListEnrolledMethods(context.Context, *authenticationV1.ListEnrolledMethodsRequest, ...grpc.CallOption) (*authenticationV1.ListEnrolledMethodsResponse, error) {
	return &authenticationV1.ListEnrolledMethodsResponse{}, s.err
}
func (s *stubAdminMFAClient) StartEnrollMethod(context.Context, *authenticationV1.StartEnrollMethodRequest, ...grpc.CallOption) (*authenticationV1.StartEnrollMethodResponse, error) {
	return &authenticationV1.StartEnrollMethodResponse{}, s.err
}
func (s *stubAdminMFAClient) ConfirmEnrollMethod(context.Context, *authenticationV1.ConfirmEnrollMethodRequest, ...grpc.CallOption) (*authenticationV1.ConfirmEnrollMethodResponse, error) {
	return &authenticationV1.ConfirmEnrollMethodResponse{}, s.err
}
func (s *stubAdminMFAClient) DisableMFA(context.Context, *authenticationV1.DisableMFARequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminMFAClient) RevokeMFADevice(context.Context, *authenticationV1.RevokeMFADeviceRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminMFAClient) VerifyMFAChallenge(context.Context, *authenticationV1.VerifyMFAChallengeRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{}, s.err
}

type stubAdminFileClient struct {
	storageV1.FileServiceClient
	getResp       *storageV1.File
	getErr        error
	lastUpdateReq *storageV1.UpdateFileRequest
	lastCreateReq *storageV1.CreateFileRequest
	err           error
}

func (s *stubAdminFileClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*storageV1.ListFileResponse, error) {
	return &storageV1.ListFileResponse{}, s.err
}
func (s *stubAdminFileClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return s.getResp, s.getErr
}
func (s *stubAdminFileClient) Create(_ context.Context, req *storageV1.CreateFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	s.lastCreateReq = req
	return &storageV1.File{Id: trans.Ptr(int64(1))}, s.err
}
func (s *stubAdminFileClient) Update(_ context.Context, req *storageV1.UpdateFileRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	s.lastUpdateReq = req
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminFileClient) Delete(context.Context, *storageV1.DeleteFileRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminTaskClient struct {
	taskV1.TaskServiceClient
	err error
}

func (s *stubAdminTaskClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*taskV1.ListTaskResponse, error) {
	return &taskV1.ListTaskResponse{}, s.err
}
func (s *stubAdminTaskClient) Get(context.Context, *taskV1.GetTaskRequest, ...grpc.CallOption) (*taskV1.Task, error) {
	return &taskV1.Task{}, s.err
}
func (s *stubAdminTaskClient) ListTaskTypeName(context.Context, *emptypb.Empty, ...grpc.CallOption) (*taskV1.ListTaskTypeNameResponse, error) {
	return &taskV1.ListTaskTypeNameResponse{}, s.err
}
func (s *stubAdminTaskClient) Create(context.Context, *taskV1.CreateTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) Update(context.Context, *taskV1.UpdateTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) Delete(context.Context, *taskV1.DeleteTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) ControlTask(context.Context, *taskV1.ControlTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) StopAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) StartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminTaskClient) RestartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*taskV1.RestartAllTaskResponse, error) {
	return &taskV1.RestartAllTaskResponse{}, s.err
}

type stubAdminInternalMessageClient struct {
	internalMessageV1.InternalMessageServiceClient
	getResp    *internalMessageV1.InternalMessage
	getErr     error
	createResp *internalMessageV1.InternalMessage
	err        error
}

func (s *stubAdminInternalMessageClient) ListMessage(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListInternalMessageResponse, error) {
	return &internalMessageV1.ListInternalMessageResponse{}, s.err
}
func (s *stubAdminInternalMessageClient) GetMessage(context.Context, *internalMessageV1.GetInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	if s.getResp != nil || s.getErr != nil {
		return s.getResp, s.getErr
	}
	return &internalMessageV1.InternalMessage{Title: trans.Ptr("t"), Content: trans.Ptr("c")}, s.err
}
func (s *stubAdminInternalMessageClient) CreateMessage(context.Context, *internalMessageV1.CreateInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	if s.createResp != nil {
		return s.createResp, s.err
	}
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(100)), Title: trans.Ptr("t"), Content: trans.Ptr("c")}, s.err
}
func (s *stubAdminInternalMessageClient) UpdateMessage(context.Context, *internalMessageV1.UpdateInternalMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageClient) DeleteMessage(context.Context, *internalMessageV1.DeleteInternalMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageClient) RevokeMessage(context.Context, *internalMessageV1.RevokeMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminInternalMessageCategoryClient struct {
	internalMessageV1.InternalMessageCategoryServiceClient
	err error
}

func (s *stubAdminInternalMessageCategoryClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListInternalMessageCategoryResponse, error) {
	return &internalMessageV1.ListInternalMessageCategoryResponse{}, s.err
}
func (s *stubAdminInternalMessageCategoryClient) Get(context.Context, *internalMessageV1.GetInternalMessageCategoryRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageCategory, error) {
	return &internalMessageV1.InternalMessageCategory{}, s.err
}
func (s *stubAdminInternalMessageCategoryClient) Create(context.Context, *internalMessageV1.CreateInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageCategoryClient) Update(context.Context, *internalMessageV1.UpdateInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageCategoryClient) Delete(context.Context, *internalMessageV1.DeleteInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminInternalMessageRecipientClient struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	inboxResp *internalMessageV1.ListUserInboxResponse
	err       error
}

func (s *stubAdminInternalMessageRecipientClient) Create(context.Context, *internalMessageV1.CreateInternalMessageRecipientRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	return &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(1))}, s.err
}
func (s *stubAdminInternalMessageRecipientClient) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return s.inboxResp, s.err
}
func (s *stubAdminInternalMessageRecipientClient) DeleteNotificationFromInbox(context.Context, *internalMessageV1.DeleteNotificationFromInboxRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageRecipientClient) MarkNotificationAsRead(context.Context, *internalMessageV1.MarkNotificationAsReadRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}
func (s *stubAdminInternalMessageRecipientClient) MarkNotificationsStatus(context.Context, *internalMessageV1.MarkNotificationsStatusRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubAdminSSEPublisher struct {
	calls int
}

func (p *stubAdminSSEPublisher) Publish(context.Context, sse.StreamID, *sse.Event) {
	p.calls++
}

type stubAdminAuditClients struct {
	auditV1.ApiAuditLogServiceClient
	auditV1.DataAccessAuditLogServiceClient
	auditV1.LoginAuditLogServiceClient
	auditV1.OperationAuditLogServiceClient
	auditV1.PermissionAuditLogServiceClient
	permissionV1.PolicyEvaluationLogServiceClient
	apiAuditResp *auditV1.ListApiAuditLogResponse
	apiAuditGet  *auditV1.ApiAuditLog
	err          error
}

func (s *stubAdminAuditClients) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return s.apiAuditResp, s.err
}
func (s *stubAdminAuditClients) Get(context.Context, *auditV1.GetApiAuditLogRequest, ...grpc.CallOption) (*auditV1.ApiAuditLog, error) {
	return s.apiAuditGet, s.err
}
func (s *stubAdminAuditClients) Create(context.Context, *auditV1.CreateApiAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubDataAccessAuditClient struct {
	auditV1.DataAccessAuditLogServiceClient
	err error
}

func (s *stubDataAccessAuditClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return &auditV1.ListDataAccessAuditLogResponse{}, s.err
}
func (s *stubDataAccessAuditClient) Get(context.Context, *auditV1.GetDataAccessAuditLogRequest, ...grpc.CallOption) (*auditV1.DataAccessAuditLog, error) {
	return &auditV1.DataAccessAuditLog{}, s.err
}
func (s *stubDataAccessAuditClient) Create(context.Context, *auditV1.CreateDataAccessAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubLoginAuditClient struct {
	auditV1.LoginAuditLogServiceClient
	err error
}

func (s *stubLoginAuditClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) {
	return &auditV1.ListLoginAuditLogResponse{}, s.err
}
func (s *stubLoginAuditClient) Get(context.Context, *auditV1.GetLoginAuditLogRequest, ...grpc.CallOption) (*auditV1.LoginAuditLog, error) {
	return &auditV1.LoginAuditLog{}, s.err
}
func (s *stubLoginAuditClient) Create(context.Context, *auditV1.CreateLoginAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubOperationAuditClient struct {
	auditV1.OperationAuditLogServiceClient
	err error
}

func (s *stubOperationAuditClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) {
	return &auditV1.ListOperationAuditLogResponse{}, s.err
}
func (s *stubOperationAuditClient) Get(context.Context, *auditV1.GetOperationAuditLogRequest, ...grpc.CallOption) (*auditV1.OperationAuditLog, error) {
	return &auditV1.OperationAuditLog{}, s.err
}
func (s *stubOperationAuditClient) Create(context.Context, *auditV1.CreateOperationAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubPermissionAuditClient struct {
	auditV1.PermissionAuditLogServiceClient
	err error
}

func (s *stubPermissionAuditClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) {
	return &auditV1.ListPermissionAuditLogResponse{}, s.err
}
func (s *stubPermissionAuditClient) Get(context.Context, *auditV1.GetPermissionAuditLogRequest, ...grpc.CallOption) (*auditV1.PermissionAuditLog, error) {
	return &auditV1.PermissionAuditLog{}, s.err
}
func (s *stubPermissionAuditClient) Create(context.Context, *auditV1.CreatePermissionAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

type stubPolicyEvalClient struct {
	permissionV1.PolicyEvaluationLogServiceClient
	err error
}

func (s *stubPolicyEvalClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	return &permissionV1.ListPolicyEvaluationLogResponse{}, s.err
}
func (s *stubPolicyEvalClient) Get(context.Context, *permissionV1.GetPolicyEvaluationLogRequest, ...grpc.CallOption) (*permissionV1.PolicyEvaluationLog, error) {
	return &permissionV1.PolicyEvaluationLog{}, s.err
}
func (s *stubPolicyEvalClient) Create(context.Context, *permissionV1.CreatePolicyEvaluationLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.err
}

// --- Tests ---

func TestAdminAuthenticationService_Full(t *testing.T) {
	client := &stubAdminAuthClient{}
	svc := NewAuthenticationService(adminTestBootstrapCtx(), client, nil)

	// Login nil
	_, err := svc.Login(context.Background(), nil)
	require.Error(t, err)

	// Login password grant with nil captchaClient (fail-open)
	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.NoError(t, err)
	assert.Equal(t, authenticationV1.ClientType_admin, client.lastLoginReq.GetClientType())

	// RefreshToken
	_, err = svc.RefreshToken(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, authenticationV1.ClientType_admin, client.lastRefreshReq.GetClientType())
	assert.Equal(t, authenticationV1.GrantType_refresh_token, client.lastRefreshReq.GetGrantType())

	// Logout
	_, err = svc.Logout(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.Logout(adminAuthedCtx(5, 0, "admin", true), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(5), client.lastLogoutReq.GetUserId())

	// WhoAmI
	_, err = svc.WhoAmI(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	who, err := svc.WhoAmI(adminAuthedCtx(5, 0, "admin", true), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(5), who.GetUserId())
	assert.Equal(t, "admin", who.GetUsername())

	// RegisterUser
	_, err = svc.RegisterUser(context.Background(), &authenticationV1.RegisterUserRequest{})
	require.NoError(t, err)
}

func TestAdminLoginPolicyAndMfaServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	lpSvc := NewLoginPolicyService(bctx, &stubAdminLoginPolicyClient{})
	_, err := lpSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lpSvc.Get(platCtx, &authenticationV1.GetLoginPolicyRequest{})
	require.NoError(t, err)
	_, err = lpSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = lpSvc.Create(tenantCtx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	require.Error(t, err)
	_, err = lpSvc.Create(platCtx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	require.NoError(t, err)
	_, err = lpSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = lpSvc.Update(tenantCtx, &authenticationV1.UpdateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	require.Error(t, err)
	_, err = lpSvc.Update(platCtx, &authenticationV1.UpdateLoginPolicyRequest{
		Id:         1,
		Data:       &authenticationV1.LoginPolicy{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = lpSvc.Delete(platCtx, nil)
	require.Error(t, err)
	_, err = lpSvc.Delete(tenantCtx, &authenticationV1.DeleteLoginPolicyRequest{})
	require.Error(t, err)
	_, err = lpSvc.Delete(platCtx, &authenticationV1.DeleteLoginPolicyRequest{})
	require.NoError(t, err)

	mfaSvc := NewMfaService(bctx, &stubAdminMFAClient{})
	_, err = mfaSvc.GetMFAStatus(platCtx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	_, err = mfaSvc.ListEnrolledMethods(platCtx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	_, err = mfaSvc.StartEnrollMethod(platCtx, &authenticationV1.StartEnrollMethodRequest{})
	require.NoError(t, err)
	_, err = mfaSvc.ConfirmEnrollMethod(platCtx, &authenticationV1.ConfirmEnrollMethodRequest{})
	require.NoError(t, err)
	_, err = mfaSvc.RevokeMFADevice(platCtx, &authenticationV1.RevokeMFADeviceRequest{})
	require.NoError(t, err)
	_, err = mfaSvc.VerifyMFAChallenge(platCtx, &authenticationV1.VerifyMFAChallengeRequest{})
	require.NoError(t, err)

	// DisableMFA: self ok, no user_id ok, tenant resetting other denied, platform resetting other ok
	_, err = mfaSvc.DisableMFA(context.Background(), &authenticationV1.DisableMFARequest{})
	require.NoError(t, err)
	_, err = mfaSvc.DisableMFA(context.Background(), &authenticationV1.DisableMFARequest{UserId: trans.Ptr(int64(9))})
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(tenantCtx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(int64(99))})
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(tenantCtx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(int64(2))})
	require.NoError(t, err)
	_, err = mfaSvc.DisableMFA(platCtx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(int64(99))})
	require.NoError(t, err)
}

func TestAdminFileAndFileTransferServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	ctx := adminAuthedCtx(3, 10, "alice", false)

	fc := &stubAdminFileClient{}
	fSvc := NewFileService(bctx, fc)
	_, err := fSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fSvc.Get(ctx, &storageV1.GetFileRequest{})
	require.NoError(t, err)
	_, err = fSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = fSvc.Create(context.Background(), &storageV1.CreateFileRequest{Data: &storageV1.File{}})
	require.Error(t, err)

	bucket := "evil"
	_, err = fSvc.Create(ctx, &storageV1.CreateFileRequest{Data: &storageV1.File{BucketName: &bucket}})
	require.NoError(t, err)
	assert.Nil(t, fc.lastCreateReq.Data.BucketName)
	assert.Equal(t, int64(3), fc.lastCreateReq.Data.GetCreatedBy())

	_, err = fSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = fSvc.Update(ctx, &storageV1.UpdateFileRequest{
		Id:         1,
		Data:       &storageV1.File{BucketName: &bucket},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name", "bucket_name", "tenant_id"}},
	})
	require.NoError(t, err)
	assert.Nil(t, fc.lastUpdateReq.Data.BucketName)
	assert.Equal(t, []string{"file_name", "updated_by"}, fc.lastUpdateReq.UpdateMask.Paths)

	_, err = fSvc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = fSvc.Delete(ctx, &storageV1.DeleteFileRequest{})
	require.NoError(t, err)

	// FileTransferService
	ft := NewFileTransferService(bctx, nil, fc)
	ft.log = log.NewHelper(log.DefaultLogger)

	dir, name, ext := parseKey("")
	assert.Equal(t, "", dir+name+ext)
	dir, name, ext = parseKey("/a/b/")
	assert.Equal(t, "a/b", dir)
	dir, name, ext = parseKey(".env")
	assert.Equal(t, ".env", name)
	dir, name, ext = parseKey("/dir/noext")
	assert.Equal(t, "dir", dir)
	assert.Equal(t, "noext", name)
	dir, name, ext = parseKey("/dir/pic.JPG")
	assert.Equal(t, "jpg", ext)

	assert.Equal(t, "files", ft.mimeTypeToBucketName(""))
	assert.Equal(t, "images", ft.mimeTypeToBucketName("image/png"))
	assert.Equal(t, "videos", ft.mimeTypeToBucketName("video/mp4"))
	assert.Equal(t, "audios", ft.mimeTypeToBucketName("audio/mpeg"))
	assert.Equal(t, "files", ft.mimeTypeToBucketName("application/pdf"))

	_, err = ft.UploadFile(ctx, &storageV1.UploadFileRequest{})
	require.Error(t, err)
	_, err = ft.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{}})
	require.Error(t, err)
	_, err = ft.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{}})
	require.Error(t, err)

	_, err = ft.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = ft.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = ft.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_StorageObject{}})
	require.Error(t, err)
	_, err = ft.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{}})
	require.Error(t, err)

	fc.getErr = errors.New("missing")
	_, err = ft.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1}})
	require.Error(t, err)
	fc.getErr = nil
	fc.getResp = &storageV1.File{TenantId: trans.Ptr(int64(99))}
	_, err = ft.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1}})
	require.Error(t, err)
}

func TestAdminInternalMessageServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	platCtx := adminAuthedCtx(1, 0, "root", true)
	tenantCtx := adminAuthedCtx(2, 10, "tadmin", false)

	msgClient := &stubAdminInternalMessageClient{}
	catClient := &stubAdminInternalMessageCategoryClient{}
	recClient := &stubAdminInternalMessageRecipientClient{
		inboxResp: &internalMessageV1.ListUserInboxResponse{
			Items: []*internalMessageV1.InternalMessageRecipient{
				{},
				{MessageId: trans.Ptr(int64(1))},
			},
		},
	}
	authClient := &stubAdminAuthClient{
		validateResp: &authenticationV1.ValidateTokenResponse{
			IsValid: true,
			Payload: &authenticationV1.UserTokenPayload{UserId: 1},
		},
		tokensResp: &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"s1"}},
	}
	userClient := &stubAdminUserClient{
		listResp: &identityV1.ListUserResponse{
			Items: []*identityV1.User{
				{Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(10))},
				{Id: trans.Ptr(int64(20)), TenantId: trans.Ptr(int64(20))},
			},
		},
		getResp: &identityV1.User{Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(10))},
	}

	svc := NewInternalMessageService(bctx, msgClient, catClient, recClient, authClient, userClient, authenticationV1.ClientType_admin)
	svc.HandleSubscribe(sse.StreamID("tok-123"), nil)
	svc.PublishSSE(platCtx, "s1", []byte("hi")) // nil publisher no-op
	pub := &stubAdminSSEPublisher{}
	svc.RegisterInternalMessagePublisher(pub)
	svc.PublishSSE(platCtx, "s1", []byte("hi"))
	assert.Equal(t, 1, pub.calls)

	// HandleAuthorize blocked & invalid branches
	authClient.validateResp.IsBlocked = true
	require.Error(t, svc.HandleAuthorize(httptest.NewRequest(http.MethodGet, "/sse?stream=t", nil), "t"))
	authClient.validateResp.IsBlocked = false
	authClient.validateResp.IsValid = false
	require.Error(t, svc.HandleAuthorize(httptest.NewRequest(http.MethodGet, "/sse?stream=t", nil), "t"))
	authClient.validateErr = errors.New("bad")
	require.Error(t, svc.HandleAuthorize(httptest.NewRequest(http.MethodGet, "/sse?stream=t", nil), "t"))
	authClient.validateErr = nil
	authClient.validateResp.IsValid = true

	// CRUD
	_, err := svc.ListMessage(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = svc.GetMessage(platCtx, &internalMessageV1.GetInternalMessageRequest{})
	require.NoError(t, err)
	_, err = svc.CreateMessage(platCtx, nil)
	require.Error(t, err)
	_, err = svc.CreateMessage(platCtx, &internalMessageV1.CreateInternalMessageRequest{Data: &internalMessageV1.InternalMessage{}})
	require.NoError(t, err)
	_, err = svc.UpdateMessage(platCtx, nil)
	require.Error(t, err)
	_, err = svc.UpdateMessage(platCtx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         1,
		Data:       &internalMessageV1.InternalMessage{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)
	_, err = svc.DeleteMessage(platCtx, &internalMessageV1.DeleteInternalMessageRequest{})
	require.NoError(t, err)
	_, err = svc.RevokeMessage(platCtx, &internalMessageV1.RevokeMessageRequest{})
	require.NoError(t, err)

	// SendMessage: target all (tenant filtered), single recipient, target user ids
	_, err = svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{TargetAll: trans.Ptr(true)})
	require.NoError(t, err)
	_, err = svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{RecipientUserId: trans.Ptr(int64(10))})
	require.NoError(t, err)
	_, err = svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{TargetUserIds: []int64{10}})
	require.NoError(t, err)
	// Cross-tenant denied silently
	userClient.getResp = &identityV1.User{Id: trans.Ptr(int64(20)), TenantId: trans.Ptr(int64(20))}
	assert.False(t, svc.isRecipientAllowed(tenantCtx, 20, 10))
	assert.True(t, svc.isRecipientAllowed(platCtx, 20, 0))

	// Category service
	catSvc := NewInternalMessageCategoryService(bctx, catClient)
	_, err = catSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = catSvc.Get(platCtx, &internalMessageV1.GetInternalMessageCategoryRequest{})
	require.NoError(t, err)
	_, err = catSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = catSvc.Create(platCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{}})
	require.NoError(t, err)
	_, err = catSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = catSvc.Update(platCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:         1,
		Data:       &internalMessageV1.InternalMessageCategory{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = catSvc.Delete(platCtx, &internalMessageV1.DeleteInternalMessageCategoryRequest{})
	require.NoError(t, err)

	// Recipient service
	recSvc := NewInternalMessageRecipientService(bctx, msgClient, recClient)
	inbox, err := recSvc.ListUserInbox(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, "t", inbox.Items[1].GetTitle())
	_, err = recSvc.DeleteNotificationFromInbox(platCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{})
	require.NoError(t, err)
	_, err = recSvc.MarkNotificationAsRead(platCtx, &internalMessageV1.MarkNotificationAsReadRequest{})
	require.NoError(t, err)
	_, err = recSvc.MarkNotificationsStatus(platCtx, &internalMessageV1.MarkNotificationsStatusRequest{})
	require.NoError(t, err)
}

func TestAdminTaskAndAuditLogServices(t *testing.T) {
	bctx := adminTestBootstrapCtx()
	ctx := adminAuthedCtx(1, 0, "root", true)

	tSvc := NewTaskService(bctx, &stubAdminTaskClient{})
	_, err := tSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Get(ctx, &taskV1.GetTaskRequest{})
	require.NoError(t, err)
	_, err = tSvc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = tSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = tSvc.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
	require.NoError(t, err)
	_, err = tSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = tSvc.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:         1,
		Data:       &taskV1.Task{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = tSvc.Delete(ctx, &taskV1.DeleteTaskRequest{})
	require.NoError(t, err)
	_, err = tSvc.ControlTask(ctx, &taskV1.ControlTaskRequest{})
	require.NoError(t, err)
	_, err = tSvc.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = tSvc.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = tSvc.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// Audit log services
	apiClient := &stubAdminApiClient{
		listResp: &permissionV1.ListApiResponse{
			Items: []*permissionV1.Api{
				{Path: trans.Ptr("/a"), Method: trans.Ptr("GET"), Description: trans.Ptr("desc"), ModuleDescription: trans.Ptr("mod")},
			},
		},
	}
	aaStub := &stubAdminAuditClients{
		apiAuditResp: &auditV1.ListApiAuditLogResponse{
			Items: []*auditV1.ApiAuditLog{nil, {Path: trans.Ptr("/a"), HttpMethod: trans.Ptr("GET")}},
		},
		apiAuditGet: &auditV1.ApiAuditLog{Path: trans.Ptr("/a"), HttpMethod: trans.Ptr("GET")},
	}
	aaSvc := NewApiAuditLogService(bctx, aaStub, apiClient)
	listResp, err := aaSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, "desc", listResp.Items[1].GetApiDescription())
	getResp, err := aaSvc.Get(ctx, &auditV1.GetApiAuditLogRequest{})
	require.NoError(t, err)
	assert.Equal(t, "mod", getResp.GetApiModule())
	_, err = aaSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = aaSvc.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{}})
	require.NoError(t, err)

	daSvc := NewDataAccessAuditLogService(bctx, &stubDataAccessAuditClient{})
	_, err = daSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = daSvc.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{})
	require.NoError(t, err)
	_, err = daSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = daSvc.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{}})
	require.NoError(t, err)

	laSvc := NewLoginAuditLogService(bctx, &stubLoginAuditClient{})
	_, err = laSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = laSvc.Get(ctx, &auditV1.GetLoginAuditLogRequest{})
	require.NoError(t, err)
	_, err = laSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = laSvc.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{}})
	require.NoError(t, err)

	oaSvc := NewOperationAuditLogService(bctx, &stubOperationAuditClient{})
	_, err = oaSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = oaSvc.Get(ctx, &auditV1.GetOperationAuditLogRequest{})
	require.NoError(t, err)
	_, err = oaSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = oaSvc.Create(ctx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{}})
	require.NoError(t, err)

	paSvc := NewPermissionAuditLogService(bctx, &stubPermissionAuditClient{})
	_, err = paSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = paSvc.Get(ctx, &auditV1.GetPermissionAuditLogRequest{})
	require.NoError(t, err)
	_, err = paSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = paSvc.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{}})
	require.NoError(t, err)

	peSvc := NewPolicyEvaluationLogService(bctx, &stubPolicyEvalClient{})
	_, err = peSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = peSvc.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{})
	require.NoError(t, err)
	_, err = peSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = peSvc.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{}})
	require.NoError(t, err)
}
