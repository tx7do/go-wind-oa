package data

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/usercredential"
	"go-wind-oa/app/core/service/internal/data/ent/usermfafactor"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func newBatchBBootstrapCtx(t *testing.T, redisAddr string) *bootstrap.Context {
	t.Helper()
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{
						Method: "HS256",
						Key:    "batchb-test-signing-key-32-bytes!",
					},
				},
			},
		},
		Data: &conf.Data{
			Redis: &conf.Data_Redis{Addr: redisAddr},
		},
	}
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
}

func newBatchBAuthenticator(t *testing.T) (*Authenticator, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	bctx := newBatchBBootstrapCtx(t, mr.Addr())
	cache := NewUserTokenCache(bctx, rdb)

	opt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "batchb-admin-secret-key-0123456789",
			AccessTokenExpires:  durationpb.New(15 * time.Minute),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "batchb-app-secret-key-0123456789ab",
			AccessTokenExpires:  durationpb.New(10 * time.Minute),
			RefreshTokenExpires: durationpb.New(12 * time.Hour),
		},
	}
	auth := NewAuthenticator(bctx, opt, cache)
	require.NotNil(t, auth)
	return auth, mr
}

func encryptBatchBPass(t *testing.T, plain string) string {
	t.Helper()
	enc, err := crypto.AesEncrypt([]byte(plain), crypto.DefaultAESKey, nil)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(enc)
}

func TestBatchB_Authenticator(t *testing.T) {
	ctx := context.Background()
	auth, _ := newBatchBAuthenticator(t)

	// NewAuthenticator nil cfg
	bctx := newBatchBBootstrapCtx(t, "")
	assert.Nil(t, NewAuthenticator(bctx, nil, nil))
	assert.Nil(t, NewAuthenticatorConfig(bctx))

	// Expires
	assert.Equal(t, 15*time.Minute, auth.GetAccessTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, 10*time.Minute, auth.GetAccessTokenExpires(authenticationV1.ClientType_app))
	assert.Equal(t, DefaultAccessTokenExpires, auth.GetAccessTokenExpires(authenticationV1.ClientType(99)))
	assert.Equal(t, 24*time.Hour, auth.GetRefreshTokenExpires(authenticationV1.ClientType_admin))
	assert.Equal(t, 12*time.Hour, auth.GetRefreshTokenExpires(authenticationV1.ClientType_app))
	assert.Equal(t, DefaultRefreshTokenExpires, auth.GetRefreshTokenExpires(authenticationV1.ClientType(99)))

	// CreateUserToken nil payload
	_, _, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, nil)
	assert.Error(t, err)

	// CreateUserToken admin & app
	payload := &authenticationV1.UserTokenPayload{
		UserId:   1001,
		TenantId: trans.Ptr(int64(10)),
		Username: trans.Ptr("alice"),
	}
	at, rt, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	require.NotEmpty(t, at)
	require.NotEmpty(t, rt)
	jti := payload.GetJti()
	require.NotEmpty(t, jti)

	// GetAccessTokens
	tokens := auth.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 1001)
	assert.Contains(t, tokens, at)

	// Authenticate guards
	_, err = auth.Authenticate(ctx, nil)
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{})
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType: authenticationV1.ClientType(99),
		Token:      at,
	})
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         at,
		TokenCategory: authenticationV1.TokenCategory_TOKEN_CATEGORY_UNSPECIFIED,
	})
	assert.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         "invalid.jwt.token",
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	assert.Error(t, err)

	// Authenticate ACCESS valid
	resp, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         at,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	assert.True(t, resp.GetIsValid())
	assert.Equal(t, int64(1001), resp.GetPayload().GetUserId())

	// Authenticate ACCESS skip redis & blacklist
	resp, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         at,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		SkipRedis:     trans.Ptr(true),
		SkipBlacklist: trans.Ptr(true),
	})
	require.NoError(t, err)
	assert.True(t, resp.GetIsValid())

	// Authenticate REFRESH valid & invalid
	resp, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         rt,
		UserId:        trans.Ptr(int64(1001)),
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.NoError(t, err)
	assert.True(t, resp.GetIsValid())

	resp, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         "missing-rt",
		UserId:        trans.Ptr(int64(1001)),
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	assert.Error(t, err)
	assert.False(t, resp.GetIsValid())

	// ParseRefreshToken
	_, err = auth.ParseRefreshToken(ctx, authenticationV1.ClientType_admin, "")
	assert.Error(t, err)
	_, err = auth.ParseRefreshToken(ctx, authenticationV1.ClientType(99), rt)
	assert.Error(t, err)
	_, err = auth.ParseRefreshToken(ctx, authenticationV1.ClientType_admin, "bad-jwt")
	assert.Error(t, err)
	_, err = auth.ParseRefreshToken(ctx, authenticationV1.ClientType_admin, at) // access token, not refresh
	assert.Error(t, err)
	rtPayload, err := auth.ParseRefreshToken(ctx, authenticationV1.ClientType_admin, rt)
	require.NoError(t, err)
	assert.Equal(t, int64(1001), rtPayload.GetUserId())
	assert.Equal(t, jti, rtPayload.GetJti())

	// BlockToken invalid target / not found / by token / by jti
	err = auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
	})
	assert.Error(t, err)
	err = auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: "nonexistent"},
	})
	assert.Error(t, err)
	err = auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: "nonexistent"},
	})
	assert.Error(t, err)

	err = auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Reason:     "security",
		Duration:   durationpb.New(5 * time.Minute),
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: at},
	})
	require.NoError(t, err)

	// Authenticate should now report blocked
	resp, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         at,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	assert.Error(t, err)
	assert.False(t, resp.GetIsValid())

	// UnblockToken invalid target / not found / by jti
	err = auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
	})
	assert.Error(t, err)
	err = auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: "nonexistent"},
	})
	assert.Error(t, err)
	err = auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: "nonexistent"},
	})
	assert.Error(t, err)

	err = auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     1001,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	})
	require.NoError(t, err)

	// After unblock, token was revoked from cache
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		ClientType:    authenticationV1.ClientType_admin,
		Token:         at,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	assert.Error(t, err)

	// Block & Unblock by token
	payload2 := &authenticationV1.UserTokenPayload{UserId: 1002, TenantId: trans.Ptr(int64(10))}
	at2, rt2, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_app, payload2)
	require.NoError(t, err)
	require.NoError(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_app,
		UserId:     1002,
		Reason:     "test",
		Duration:   durationpb.New(time.Minute),
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: payload2.GetJti()},
	}))
	require.NoError(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_app,
		UserId:     1002,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: at2},
	}))

	// VerifyRefreshToken guards & success
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 0, "j", "r"))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 1002, "", "r"))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType(99), 1002, "j", "r"))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 1002, payload2.GetJti(), rt2)) // already revoked

	payload3 := &authenticationV1.UserTokenPayload{UserId: 1003, TenantId: trans.Ptr(int64(10))}
	_, rt3, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_app, payload3)
	require.NoError(t, err)
	require.NoError(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 1003, payload3.GetJti(), rt3))
	assert.Error(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, 1003, payload3.GetJti(), rt3))

	// RevokeTokenByJti (both specific clientType and nil)
	payload4 := &authenticationV1.UserTokenPayload{UserId: 1004, TenantId: trans.Ptr(int64(10))}
	_, _, err = auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload4)
	require.NoError(t, err)
	ctAdmin := authenticationV1.ClientType_admin
	ctBad := authenticationV1.ClientType(99)
	assert.Error(t, auth.RevokeTokenByJti(ctx, &ctBad, 1004, payload4.GetJti()))
	require.NoError(t, auth.RevokeTokenByJti(ctx, &ctAdmin, 1004, payload4.GetJti()))
	require.NoError(t, auth.RevokeTokenByJti(ctx, nil, 1004, "any-jti"))

	// RevokeUserToken
	assert.Error(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 0))
	assert.Error(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType(99), 1004))
	require.NoError(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 1004))

	// nil userTokenCache guards
	noCache := &Authenticator{log: newPagingTestLogger()}
	assert.Error(t, noCache.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 1))
	assert.Error(t, noCache.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 1, "j", "r"))
}

func TestBatchB_UserCredentialRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	pw := password.NewBCryptCrypto()
	repo := NewUserCredentialRepo(bctx, ec, pw)
	require.NotNil(t, repo)

	sysCtx := oaViewer.NewSystemViewerContext(context.Background())

	// Nil guards
	_, err := repo.List(sysCtx, nil)
	assert.Error(t, err)
	_, err = repo.Get(sysCtx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Create(sysCtx, nil))
	assert.Error(t, repo.CreateWithTx(sysCtx, nil, nil))
	assert.Error(t, repo.Update(sysCtx, nil))

	// Create password credential
	err = repo.Create(sysCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(201)),
			TenantId:       trans.Ptr(int64(11)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("bob"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("Secret123!"),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)

	// Count & List
	cnt, err := repo.Count(sysCtx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	listResp, err := repo.List(sysCtx, &paginationV1.PagingRequest{Page: u32p(1), PageSize: u32p(10)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	credID := listResp.GetItems()[0].GetId()

	// IsExist & Get & GetByIdentifier
	exist, err := repo.IsExist(sysCtx, credID)
	require.NoError(t, err)
	assert.True(t, exist)

	got, err := repo.Get(sysCtx, &authenticationV1.GetUserCredentialRequest{
		QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: credID},
	})
	require.NoError(t, err)
	assert.Equal(t, "bob", got.GetIdentifier())

	tenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(201, 11, 0, "", 0))
	byID, err := repo.GetByIdentifier(tenantCtx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "bob",
	})
	require.NoError(t, err)
	assert.Equal(t, credID, byID.GetId())

	_, err = repo.GetByIdentifier(tenantCtx, &authenticationV1.GetUserCredentialByIdentifierRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "nobody",
	})
	assert.Error(t, err)

	// FindUserCredential plain & encrypted & wrong password & not found
	uid, err := repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", "Secret123!", false)
	require.NoError(t, err)
	assert.Equal(t, int64(201), uid)

	encPass := encryptBatchBPass(t, "Secret123!")
	uid, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", encPass, true)
	require.NoError(t, err)
	assert.Equal(t, int64(201), uid)

	_, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", "!!!bad-b64!!!", true)
	assert.Error(t, err)
	_, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", "wrongpass", false)
	assert.Error(t, err)
	_, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "ghost", "Secret123!", false)
	assert.Error(t, err)

	// VerifyCredential on tenant 0
	err = repo.Create(sysCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(202)),
			TenantId:       trans.Ptr(int64(0)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("plat"),
			CredentialType: authenticationV1.UserCredential_ACCESS_TOKEN.Enum(),
			Credential:     trans.Ptr("tok-abc"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)
	vResp, err := repo.VerifyCredential(sysCtx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "plat",
		Credential:   "tok-abc",
	})
	require.NoError(t, err)
	assert.True(t, vResp.GetSuccess())
	_, err = repo.VerifyCredential(sysCtx, &authenticationV1.VerifyCredentialRequest{
		IdentityType: authenticationV1.UserCredential_USERNAME,
		Identifier:   "plat",
		Credential:   "wrong-tok",
	})
	assert.Error(t, err)

	// ChangeCredential (plain & encrypted)
	err = repo.ChangeCredential(tenantCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		OldCredential: "wrong",
		NewCredential: "NewPass1!",
	})
	assert.Error(t, err)

	err = repo.ChangeCredential(tenantCtx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		OldCredential: encryptBatchBPass(t, "Secret123!"),
		NewCredential: encryptBatchBPass(t, "NewPass1!"),
		NeedDecrypt:   true,
	})
	require.NoError(t, err)

	uid, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", "NewPass1!", false)
	require.NoError(t, err)
	assert.Equal(t, int64(201), uid)

	// ResetCredential (encrypted)
	err = repo.ResetCredential(tenantCtx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    "bob",
		NewCredential: encryptBatchBPass(t, "ResetPass2!"),
		NeedDecrypt:   true,
	})
	require.NoError(t, err)

	uid, err = repo.FindUserCredential(sysCtx, 11, authenticationV1.UserCredential_USERNAME, "bob", "ResetPass2!", false)
	require.NoError(t, err)
	assert.Equal(t, int64(201), uid)

	// Update + allow_missing
	err = repo.Update(tenantCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id: credID,
		Data: &authenticationV1.UserCredential{
			ExtraInfo: trans.Ptr("updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"extra_info"}},
	})
	require.NoError(t, err)

	err = repo.Update(sysCtx, &authenticationV1.UpdateUserCredentialRequest{
		Id:           999999,
		AllowMissing: trans.Ptr(true),
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(203)),
			TenantId:       trans.Ptr(int64(11)),
			IdentityType:   authenticationV1.UserCredential_EMAIL.Enum(),
			Identifier:     trans.Ptr("c@example.com"),
			CredentialType: authenticationV1.UserCredential_ACCESS_TOKEN.Enum(),
			Credential:     trans.Ptr("tok-email"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)

	// DeleteByIdentifier & DeleteByUserId & Delete
	require.NoError(t, repo.DeleteByIdentifier(tenantCtx, authenticationV1.UserCredential_EMAIL, "c@example.com"))
	assert.Error(t, repo.DeleteByIdentifier(tenantCtx, authenticationV1.UserCredential_EMAIL, "c@example.com"))
	require.NoError(t, repo.DeleteByUserId(sysCtx, 202))
	assert.Error(t, repo.DeleteByUserId(sysCtx, 202))
	require.NoError(t, repo.Delete(tenantCtx, credID))
	assert.Error(t, repo.Delete(tenantCtx, credID))

	// verifyCredential edge
	ct := usercredential.CredentialTypePasswordHash
	assert.False(t, repo.verifyCredential(nil, "a", "b"))
	assert.False(t, repo.verifyCredential(&ct, "", "b"))
}

func TestBatchB_UserMfaFactorRepo(t *testing.T) {
	ec := newPagingTestClient(t)
	bctx := newBatchBBootstrapCtx(t, "")
	repo := NewUserMfaFactorRepo(bctx, ec)
	require.NotNil(t, repo)

	ctx := oaViewer.NewSystemViewerContext(context.Background())

	// Initially false / not found
	has, err := repo.HasEnabledTotp(ctx, 1, 10)
	require.NoError(t, err)
	assert.False(t, has)

	_, _, err = repo.FindEnabledTotpForUser(ctx, 1, 10)
	assert.Error(t, err)

	_, _, found, err := repo.GetFactorById(ctx, 999)
	require.NoError(t, err)
	assert.False(t, found)

	_, _, found, err = repo.FindFirstByUser(ctx, 10, usermfafactor.MethodTotp)
	require.NoError(t, err)
	assert.False(t, found)

	// Create
	fid, err := repo.CreateTotpFactor(ctx, 1, 10, "JBSWY3DPEHPK3PXP", "Phone")
	require.NoError(t, err)
	assert.Greater(t, fid, int64(0))

	has, err = repo.HasEnabledTotp(ctx, 1, 10)
	require.NoError(t, err)
	assert.True(t, has)

	gotID, secret, err := repo.FindEnabledTotpForUser(ctx, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, fid, gotID)
	assert.Equal(t, "JBSWY3DPEHPK3PXP", secret)

	// ListByUser
	list, err := repo.ListByUser(ctx, 1, 10)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, authenticationV1.MFAMethod_TOTP, list[0].Method)
	assert.Equal(t, "Phone", list[0].DisplayName)
	assert.True(t, list[0].Enabled)

	// UpdateLastUsed
	now := time.Now().Truncate(time.Second)
	require.NoError(t, repo.UpdateLastUsed(ctx, 1, 10, fid, now))

	// GetFactorById & FindFirstByUser
	tid, uid, found, err := repo.GetFactorById(ctx, fid)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, int64(1), tid)
	assert.Equal(t, int64(10), uid)

	tid, uid, found, err = repo.FindFirstByUser(ctx, 10, usermfafactor.MethodTotp)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, int64(1), tid)
	assert.Equal(t, int64(10), uid)

	// DeleteForUser wrong user / tenant
	deleted, err := repo.DeleteForUser(ctx, 2, 10, fid)
	require.NoError(t, err)
	assert.False(t, deleted)

	deleted, err = repo.DeleteForUser(ctx, 1, 10, fid)
	require.NoError(t, err)
	assert.True(t, deleted)

	// DeleteAllByUserMethod
	_, err = repo.CreateTotpFactor(ctx, 1, 10, "JBSWY3DPEHPK3PXP", "Phone2")
	require.NoError(t, err)
	n, err := repo.DeleteAllByUserMethod(ctx, 1, 10, usermfafactor.MethodTotp)
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// Helper coverage
	assert.Equal(t, authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED, toMFAMethod(nil))
	for _, m := range []usermfafactor.Method{
		usermfafactor.MethodTotp, usermfafactor.MethodSms,
		usermfafactor.MethodEmail, usermfafactor.MethodWebauthn, "OTHER",
	} {
		_ = toMFAMethod(&m)
	}
	assert.False(t, toEnrolledEnabled(nil))
	assert.Equal(t, int64(0), derefUint32(nil))
	v := uint32(7)
	assert.Equal(t, int64(7), derefUint32(&v))
	assert.Equal(t, "", derefStr(nil))
	assert.Equal(t, int64(0), derefInt64Tmp(nil))
}
