package service

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	otpTotp "github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-oa/api/gen/go/permission/service/v1"
	"go-wind-oa/app/core/service/internal/data"
	"go-wind-oa/pkg/constants"
)

func newCovAuthenticator(t *testing.T) (*data.Authenticator, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	bCtx := newCovBootstrapCtx()
	tokenCache := data.NewUserTokenCache(bCtx, rdb)
	authCfg := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "super-secret-admin-key-32-bytes!!",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "super-secret-app-key-32-bytes!!!!",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	return data.NewAuthenticator(bCtx, authCfg, tokenCache), rdb
}

func TestCov_AuthenticationService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	r := newCovCoreRepos(ec, bCtx)
	// Use a real bcrypt/default crypto for password hashing
	pwdCrypto := password.NewBCryptCrypto()
	r.userCredentialRepo = data.NewUserCredentialRepo(bCtx, ec, pwdCrypto)

	authenticator, rdb := newCovAuthenticator(t)
	rateLimiter := data.NewLoginRateLimiter(bCtx, rdb)
	mfaFactorRepo := data.NewUserMfaFactorRepo(bCtx, ec)
	mfaChallengeCache := data.NewMfaChallengeCache(bCtx, rdb)

	svc := NewAuthenticationService(
		bCtx,
		authenticator,
		r.userCredentialRepo,
		r.userRepo,
		r.roleRepo,
		r.tenantRepo,
		r.permRepo,
		mfaFactorRepo,
		mfaChallengeCache,
		rateLimiter,
	)
	ctx := newCovSystemCtx()

	// Invalid grant type & client_credentials
	_, err := svc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType(99)})
	require.Error(t, err)
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_client_credentials})
	require.Error(t, err)

	// Setup tenant + backend access permission + role + user + credential
	tenant, err := r.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("AuthTenant"), Code: trans.Ptr("auth_t"), Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	require.NoError(t, r.permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("SysAccess"),
			Code:   trans.Ptr(constants.SystemAccessBackendPermissionCode),
			Status: permissionV1.Permission_ON.Enum(),
		},
	}))
	perms, err := r.permRepo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)}, nil)
	require.NoError(t, err)
	var sysPermID int64
	for _, p := range perms.GetItems() {
		if p.GetCode() == constants.SystemAccessBackendPermissionCode {
			sysPermID = p.GetId()
			break
		}
	}
	require.NotZero(t, sysPermID)

	require.NoError(t, r.roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("TenantManager"),
			Code:        trans.Ptr(constants.TenantAdminRoleCode),
			TenantId:    trans.Ptr(tid),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{sysPermID},
		},
	}))

	// RegisterUser validation
	_, err = svc.RegisterUser(ctx, nil)
	require.Error(t, err)
	_, err = svc.RegisterUser(ctx, &authenticationV1.RegisterUserRequest{Username: "  "})
	require.Error(t, err)

	regResp, err := svc.RegisterUser(ctx, &authenticationV1.RegisterUserRequest{
		TenantCode: "auth_t",
		Username:   "carol",
		Password:   "Secret123!",
		Email:      trans.Ptr("carol@example.com"),
	})
	require.NoError(t, err)
	require.NotZero(t, regResp.GetUserId())

	// WhoAmI
	_, err = svc.WhoAmI(ctx, &emptypb.Empty{})
	require.Error(t, err) // no userID in system ctx
	who, err := svc.WhoAmI(newCovUserCtx(regResp.GetUserId(), tid), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, "carol", who.GetUsername())

	encPass := func(plain string) string {
		ct, cerr := crypto.AesEncrypt([]byte(plain), crypto.DefaultAESKey, nil)
		require.NoError(t, cerr)
		return base64.StdEncoding.EncodeToString(ct)
	}

	// Bad password -> rate limit incremented
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("auth_t"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "carol"},
		Password:   trans.Ptr(encPass("wrong")),
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	require.Error(t, err)

	// Invalid tenant
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("no_such_tenant"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "carol"},
		Password:   trans.Ptr(encPass("Secret123!")),
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	require.Error(t, err)

	// Successful login
	loginResp, err := svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		TenantCode: trans.Ptr("auth_t"),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "carol"},
		Password:   trans.Ptr(encPass("Secret123!")),
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	require.NoError(t, err)
	require.NotEmpty(t, loginResp.GetAccessToken())
	require.NotEmpty(t, loginResp.GetRefreshToken())

	// ValidateToken
	valResp, err := svc.ValidateToken(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         loginResp.GetAccessToken(),
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	assert.True(t, valResp.GetIsValid())

	// GetAccessTokens
	atResp, err := svc.GetAccessTokens(ctx, &authenticationV1.GetAccessTokensRequest{
		UserId:     regResp.GetUserId(),
		ClientType: authenticationV1.ClientType_admin,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, atResp.GetAccessTokens())

	// RefreshToken validation & success
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	require.Error(t, err)
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		RefreshToken: trans.Ptr("invalid.jwt.token"),
		ClientType:   authenticationV1.ClientType_admin.Enum(),
	})
	require.Error(t, err)

	refResp, err := svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		RefreshToken: loginResp.RefreshToken,
		ClientType:   authenticationV1.ClientType_admin.Enum(),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, refResp.GetAccessToken())

	// BlockToken & UnblockToken
	blockResp, err := svc.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     regResp.GetUserId(),
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: loginResp.GetAccessToken()},
		Duration:   durationpb.New(time.Minute),
	})
	_ = err
	_ = blockResp

	_, err = svc.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId:     regResp.GetUserId(),
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: loginResp.GetAccessToken()},
	})
	_ = err

	// RevokeTokenById
	_, err = svc.RevokeTokenById(ctx, nil)
	require.Error(t, err)
	_, err = svc.RevokeTokenById(ctx, &authenticationV1.RevokeTokenByIdRequest{
		UserId:     trans.Ptr(regResp.GetUserId()),
		ClientType: authenticationV1.ClientType_admin.Enum(),
		Jti:        "non-existent-jti",
	})
	require.NoError(t, err)

	// Logout
	_, err = svc.Logout(ctx, &authenticationV1.LogoutRequest{
		UserId:     regResp.GetUserId(),
		ClientType: authenticationV1.ClientType_admin,
	})
	require.NoError(t, err)
}

func TestCov_MFAService_Full(t *testing.T) {
	ec := newServiceTestEntClient(t)
	bCtx := newCovBootstrapCtx()
	authenticator, rdb := newCovAuthenticator(t)
	rateLimiter := data.NewLoginRateLimiter(bCtx, rdb)
	mfaFactorRepo := data.NewUserMfaFactorRepo(bCtx, ec)
	mfaChallengeCache := data.NewMfaChallengeCache(bCtx, rdb)

	svc := NewMFAService(bCtx, mfaFactorRepo, mfaChallengeCache, authenticator, rateLimiter)

	const tid = int64(200)
	const uid = int64(42)
	opCtx := newCovOperatorCtx(uid, tid)

	// Missing operator metadata
	_, err := svc.GetMFAStatus(newCovSystemCtx(), &authenticationV1.GetMFAStatusRequest{})
	require.Error(t, err)
	_, err = svc.ListEnrolledMethods(newCovSystemCtx(), &authenticationV1.ListEnrolledMethodsRequest{})
	require.Error(t, err)

	// Initially not enrolled
	status, err := svc.GetMFAStatus(opCtx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	assert.False(t, status.GetEnabled())

	listResp, err := svc.ListEnrolledMethods(opCtx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	assert.Empty(t, listResp.GetItems())

	// Non-TOTP method rejected
	_, err = svc.StartEnrollMethod(opCtx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED})
	require.Error(t, err)
	_, err = svc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED})
	require.Error(t, err)

	// StartEnrollMethod
	startResp, err := svc.StartEnrollMethod(opCtx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
	})
	require.NoError(t, err)
	secret := startResp.GetTotp().GetSecret()
	opID := startResp.GetOperationId()
	require.NotEmpty(t, secret)
	require.NotEmpty(t, startResp.GetTotp().GetQrCodeDataUri())
	require.NotEmpty(t, opID)

	// Cooldown blocks immediate second start
	_, err = svc.StartEnrollMethod(opCtx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_TOTP})
	require.Error(t, err)

	// ConfirmEnrollMethod wrong user rejected
	otherCtx := newCovOperatorCtx(99, tid)
	_, err = svc.ConfirmEnrollMethod(otherCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method:      authenticationV1.MFAMethod_TOTP,
		OperationId: opID,
		Credential:  &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "000000"},
	})
	require.Error(t, err)

	// ConfirmEnrollMethod wrong code returns Success=false
	badConfirm, err := svc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method:      authenticationV1.MFAMethod_TOTP,
		OperationId: opID,
		Credential:  &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "000000"},
	})
	require.NoError(t, err)
	assert.False(t, badConfirm.GetSuccess())

	// ConfirmEnrollMethod valid TOTP code succeeds
	code, err := otpTotp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	okConfirm, err := svc.ConfirmEnrollMethod(opCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method:      authenticationV1.MFAMethod_TOTP,
		OperationId: opID,
		Credential:  &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
		Display:     trans.Ptr("MyPhone"),
	})
	require.NoError(t, err)
	assert.True(t, okConfirm.GetSuccess())
	credID := okConfirm.GetCredentialId()
	require.NotEmpty(t, credID)

	// Status now enabled
	status, err = svc.GetMFAStatus(opCtx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	assert.True(t, status.GetEnabled())
	assert.Len(t, status.GetEnrolled(), 1)

	// ListEnrolledMethods
	listResp, err = svc.ListEnrolledMethods(opCtx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)

	// VerifyMFAChallenge flow
	_, err = svc.VerifyMFAChallenge(newCovSystemCtx(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: "no-such-op",
		Response:    &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: "123456"},
	})
	require.Error(t, err)

	loginOpID, err := mfaChallengeCache.SetLoginChallenge(newCovSystemCtx(), &authenticationV1.UserTokenPayload{
		UserId:   uid,
		TenantId: trans.Ptr(tid),
		Username: trans.Ptr("mfauser"),
	}, authenticationV1.ClientType_admin)
	require.NoError(t, err)

	// Wrong code
	_, err = svc.VerifyMFAChallenge(newCovSystemCtx(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: loginOpID,
		Response:    &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: "000000"},
	})
	require.Error(t, err)

	// Valid code issues token
	validCode, err := otpTotp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	loginResp, err := svc.VerifyMFAChallenge(newCovSystemCtx(), &authenticationV1.VerifyMFAChallengeRequest{
		OperationId: loginOpID,
		Response:    &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: validCode},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, loginResp.GetAccessToken())

	// DisableMFA self by credential_id
	_, err = svc.DisableMFA(opCtx, &authenticationV1.DisableMFARequest{CredentialId: trans.Ptr("not-a-number")})
	require.Error(t, err)
	_, err = svc.DisableMFA(opCtx, &authenticationV1.DisableMFARequest{CredentialId: trans.Ptr(credID)})
	require.NoError(t, err)

	// DisableMFA self not found
	_, err = svc.DisableMFA(opCtx, &authenticationV1.DisableMFARequest{Method: authenticationV1.MFAMethod_TOTP.Enum()})
	require.Error(t, err)

	// Re-create factor for RevokeMFADevice & admin reset tests
	fid, err := mfaFactorRepo.CreateTotpFactor(opCtx, tid, uid, secret, "Phone2")
	require.NoError(t, err)
	fidStr := stringInt64(fid)

	// RevokeMFADevice invalid id
	_, err = svc.RevokeMFADevice(opCtx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: "bad"})
	require.Error(t, err)
	// RevokeMFADevice ok
	_, err = svc.RevokeMFADevice(opCtx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: fidStr})
	require.NoError(t, err)

	// Admin rescue reset by user_id + credential_id and by user_id + method
	fid2, err := mfaFactorRepo.CreateTotpFactor(opCtx, tid, uid, secret, "Phone3")
	require.NoError(t, err)
	adminCtx := newCovOperatorCtx(1, 0)
	_, err = svc.DisableMFA(adminCtx, &authenticationV1.DisableMFARequest{
		UserId:       trans.Ptr(uid),
		CredentialId: trans.Ptr(stringInt64(fid2)),
		Reason:       trans.Ptr("lost phone"),
	})
	require.NoError(t, err)

	_, err = mfaFactorRepo.CreateTotpFactor(opCtx, tid, uid, secret, "Phone4")
	require.NoError(t, err)
	_, err = svc.DisableMFA(adminCtx, &authenticationV1.DisableMFARequest{
		UserId: trans.Ptr(uid),
		Method: authenticationV1.MFAMethod_TOTP.Enum(),
		Reason: trans.Ptr("admin reset"),
	})
	require.NoError(t, err)

	// totpQrDataUri nil error
	_, err = totpQrDataUri(nil)
	require.Error(t, err)
}

func stringInt64(v int64) string {
	return time.Unix(0, 0).Format("") + int64ToStr(v)
}

func int64ToStr(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
