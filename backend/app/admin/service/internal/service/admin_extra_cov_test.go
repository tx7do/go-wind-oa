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
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

type portalUserStub struct {
	identityV1.UserServiceClient
	resp *identityV1.User
	err  error
}

func (c *portalUserStub) Get(_ context.Context, _ *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return c.resp, c.err
}

type portalRoleStub struct {
	permissionV1.RoleServiceClient
	resp *permissionV1.ListPermissionIdsResponse
	err  error
}

func (c *portalRoleStub) ListPermissionIds(_ context.Context, _ *permissionV1.ListPermissionIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return c.resp, c.err
}

type portalPermStub struct {
	permissionV1.PermissionServiceClient
	resResp  *permissionV1.ListPermissionResourcesResponse
	resErr   error
	codeResp *permissionV1.ListPermissionCodesByIdsResponse
	codeErr  error
}

func (c *portalPermStub) ListPermissionResources(_ context.Context, _ *permissionV1.ListPermissionResourcesRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return c.resResp, c.resErr
}

func (c *portalPermStub) ListPermissionCodesByIds(_ context.Context, _ *permissionV1.ListPermissionCodesByIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return c.codeResp, c.codeErr
}

func portalAuthCtx(uid int64) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   uid,
		TenantId: trans.Ptr(int64(10)),
		Username: trans.Ptr("admin"),
	})
}

func TestAdminPortalService_NavigationAndPermissions(t *testing.T) {
	menuItems := []*permissionV1.Menu{
		{
			Id:     trans.Ptr(int64(1)),
			Name:   trans.Ptr("Root"),
			Path:   trans.Ptr("/root"),
			Status: permissionV1.Menu_ON.Enum(),
			Type:   permissionV1.Menu_CATALOG.Enum(),
			Children: []*permissionV1.Menu{
				{
					Id:       trans.Ptr(int64(2)),
					ParentId: trans.Ptr(int64(1)),
					Name:     trans.Ptr("Leaf"),
					Path:     trans.Ptr("/root/leaf"),
					Status:   permissionV1.Menu_ON.Enum(),
					Type:     permissionV1.Menu_MENU.Enum(),
				},
				{
					Id:     trans.Ptr(int64(3)),
					Name:   trans.Ptr("Btn"),
					Status: permissionV1.Menu_ON.Enum(),
					Type:   permissionV1.Menu_BUTTON.Enum(),
				},
				{
					Id:     trans.Ptr(int64(4)),
					Name:   trans.Ptr("Off"),
					Status: permissionV1.Menu_OFF.Enum(),
					Type:   permissionV1.Menu_MENU.Enum(),
				},
			},
		},
	}

	svc := &AdminPortalService{
		log:               log.NewHelper(log.DefaultLogger),
		menuServiceClient: &stubMenuServiceClient{items: menuItems},
		userServiceClient: &portalUserStub{resp: &identityV1.User{Id: trans.Ptr(int64(1)), RoleIds: []int64{10}}},
		roleServiceClient: &portalRoleStub{resp: &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{100}}},
		permissionServiceClient: &portalPermStub{
			resResp: &permissionV1.ListPermissionResourcesResponse{
				Resources: map[int32]*permissionV1.PermissionResourceIds{
					int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{2, 2}},
				},
			},
			codeResp: &permissionV1.ListPermissionCodesByIdsResponse{
				PermissionCodes: []string{"oa:leave:read"},
			},
		},
	}

	// Unauthenticated
	_, err := svc.GetNavigation(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.GetMyPermissionCode(context.Background(), &emptypb.Empty{})
	require.Error(t, err)

	// Happy path
	ctx := portalAuthCtx(1)
	nav, err := svc.GetNavigation(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Len(t, nav.GetItems(), 1)
	assert.Len(t, nav.GetItems()[0].GetChildren(), 1)

	codes, err := svc.GetMyPermissionCode(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, []string{"oa:leave:read"}, codes.GetCodes())

	// fillRouteItem nil/empty
	assert.Nil(t, svc.fillRouteItem(nil))

	// queryMultipleRolesMenusByRoleIds edge cases
	ids, err := svc.queryMultipleRolesMenusByRoleIds(ctx, nil)
	require.NoError(t, err)
	assert.Nil(t, ids)

	svcErr := &AdminPortalService{
		log:               log.NewHelper(log.DefaultLogger),
		roleServiceClient: &portalRoleStub{err: errors.New("boom")},
	}
	_, err = svcErr.queryMultipleRolesMenusByRoleIds(ctx, []int64{1})
	require.Error(t, err)

	svcNoRes := &AdminPortalService{
		log:                     log.NewHelper(log.DefaultLogger),
		roleServiceClient:       &portalRoleStub{resp: &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}},
		permissionServiceClient: &portalPermStub{resResp: &permissionV1.ListPermissionResourcesResponse{}},
	}
	ids, err = svcNoRes.queryMultipleRolesMenusByRoleIds(ctx, []int64{1})
	require.NoError(t, err)
	assert.Nil(t, ids)

	svcEmptyIds := &AdminPortalService{
		log:               log.NewHelper(log.DefaultLogger),
		roleServiceClient: &portalRoleStub{resp: &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}},
		permissionServiceClient: &portalPermStub{
			resResp: &permissionV1.ListPermissionResourcesResponse{
				Resources: map[int32]*permissionV1.PermissionResourceIds{
					int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{}},
				},
			},
		},
	}
	ids, err = svcEmptyIds.queryMultipleRolesMenusByRoleIds(ctx, []int64{1})
	require.NoError(t, err)
	assert.Nil(t, ids)

	// Error branches in GetNavigation & GetMyPermissionCode
	svcUserErr := &AdminPortalService{
		log:               log.NewHelper(log.DefaultLogger),
		userServiceClient: &portalUserStub{err: errors.New("user fail")},
	}
	_, err = svcUserErr.GetNavigation(ctx, &emptypb.Empty{})
	require.Error(t, err)

	svcPermErr := &AdminPortalService{
		log:                     log.NewHelper(log.DefaultLogger),
		roleServiceClient:       &portalRoleStub{resp: &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{1}}},
		permissionServiceClient: &portalPermStub{resErr: errors.New("res fail"), codeErr: errors.New("code fail")},
	}
	_, err = svcPermErr.queryMultipleRolesMenusByRoleIds(ctx, []int64{1})
	require.Error(t, err)
	_, err = svcPermErr.GetMyPermissionCode(ctx, &emptypb.Empty{})
	require.Error(t, err)

	svcMenuErr := &AdminPortalService{
		log:               log.NewHelper(log.DefaultLogger),
		menuServiceClient: &stubMenuServiceClient{err: errors.New("menu fail")},
	}
	_, err = svcMenuErr.expandMenuAncestorIDs(ctx, []int64{1})
	require.Error(t, err)
	assert.Equal(t, `{"id__in":"[\"1\"]","status":"ON","type":"BUTTON"}`, svc.menuListToQueryString([]int64{1}, true))
	_ = &paginationV1.PagingRequest{}
}

type adminAuthStub struct {
	authenticationV1.AuthenticationServiceClient
	loginResp *authenticationV1.LoginResponse
	regResp   *authenticationV1.RegisterUserResponse
	err       error
}

func (c *adminAuthStub) Login(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return c.loginResp, c.err
}
func (c *adminAuthStub) Logout(_ context.Context, _ *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, c.err
}
func (c *adminAuthStub) RefreshToken(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return c.loginResp, c.err
}
func (c *adminAuthStub) RegisterUser(_ context.Context, _ *authenticationV1.RegisterUserRequest, _ ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	return c.regResp, c.err
}

func TestAdminAuthenticationService_AllMethods(t *testing.T) {
	stub := &adminAuthStub{
		loginResp: &authenticationV1.LoginResponse{AccessToken: "tok"},
		regResp:   &authenticationV1.RegisterUserResponse{UserId: 7},
	}
	svc := &AuthenticationService{
		log:                         log.NewHelper(log.DefaultLogger),
		authenticationServiceClient: stub,
		captchaClient:               nil,
	}

	// Nil captcha client guards
	_, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.VerifyCaptcha(context.Background(), &authenticationV1.VerifyCaptchaRequest{})
	require.Error(t, err)

	// Login / RefreshToken / Logout / WhoAmI / RegisterUser
	_, err = svc.Login(context.Background(), nil)
	require.Error(t, err)
	resp, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	require.NoError(t, err)
	assert.Equal(t, "tok", resp.GetAccessToken())

	_, err = svc.RefreshToken(context.Background(), nil)
	require.Error(t, err)
	resp, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{})
	require.NoError(t, err)
	assert.Equal(t, "tok", resp.GetAccessToken())

	_, err = svc.Logout(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.Logout(portalAuthCtx(1), &emptypb.Empty{})
	require.NoError(t, err)

	_, err = svc.WhoAmI(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	who, err := svc.WhoAmI(portalAuthCtx(1), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), who.GetUserId())

	reg, err := svc.RegisterUser(context.Background(), &authenticationV1.RegisterUserRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(7), reg.GetUserId())
}
