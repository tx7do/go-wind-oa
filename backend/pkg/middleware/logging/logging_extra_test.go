package logging

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"io"
	"math/big"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	authn "github.com/tx7do/kratos-authn/engine"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	pkgjwt "go-wind-oa/pkg/jwt"
)

func mintTestJWT(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret"))
	require.NoError(t, err)
	return tok
}

type auditServerFixture struct {
	srv      *khttp.Server
	apiLogs  []*auditV1.ApiAuditLog
	loginLog []*auditV1.LoginAuditLog
}

func newAuditServerFixture(t *testing.T, extraOpts ...Option) *auditServerFixture {
	t.Helper()
	f := &auditServerFixture{}
	opts := []Option{
		WithWriteApiLogFunc(func(_ context.Context, d *auditV1.ApiAuditLog) error {
			f.apiLogs = append(f.apiLogs, d)
			return nil
		}),
		WithWriteLoginLogFunc(func(_ context.Context, d *auditV1.LoginAuditLog) error {
			f.loginLog = append(f.loginLog, d)
			return nil
		}),
		WithLoginOperation("/auth/Login"),
		WithLogoutOperation("/auth/Logout"),
	}
	opts = append(opts, extraOpts...)
	f.srv = khttp.NewServer(khttp.Middleware(Server(opts...)))
	r := f.srv.Route("/")
	h := func(ctx khttp.Context) error {
		req := ctx.Request()
		if op := req.Header.Get("X-Test-Operation"); op != "" {
			khttp.SetOperation(ctx, op)
		}
		var innerErr error
		switch req.Header.Get("X-Test-Error") {
		case "forbidden":
			innerErr = kerrors.New(403, "FORBIDDEN", "denied")
		case "plain":
			innerErr = errors.New("boom")
		}
		mwHandler := ctx.Middleware(func(_ context.Context, _ interface{}) (interface{}, error) {
			return nil, innerErr
		})
		_, _ = mwHandler(ctx, nil)
		return nil
	}
	r.Handle(nethttp.MethodPost, "/api/case", h)
	r.Handle(nethttp.MethodGet, "/api/case", h)
	return f
}

func (f *auditServerFixture) fire(method, path string, headers map[string]string, body string) *httptest.ResponseRecorder {
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.srv.ServeHTTP(rec, req)
	return rec
}

func TestServerMiddleware_ApiAndLoginAudit(t *testing.T) {
	priv, pub, err := generateECDSAKeyPair()
	require.NoError(t, err)

	f := newAuditServerFixture(t, WithECPrivateKey(priv), WithECPublicKey(pub))
	tok := mintTestJWT(t, jwt.MapClaims{
		authn.ClaimFieldSubject:   "alice",
		pkgjwt.ClaimFieldUserID:   float64(42),
		pkgjwt.ClaimFieldTenantID: float64(7),
		pkgjwt.ClaimFieldClientID: "cli-1",
	})

	// 1. Regular API request with JWT, Referer, User-Agent, body
	f.fire(nethttp.MethodPost, "/api/case?foo=bar", map[string]string{
		"X-Test-Operation":     "/user/Create",
		HeaderKeyAuthorization: "Bearer " + tok,
		HeaderKeyReferer:       "https://example.com/app",
		HeaderKeyUserAgent:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0",
		HeaderKeyXRequestID:    "req-123",
	}, `{"name":"bob"}`)
	require.Len(t, f.apiLogs, 1)
	assert.Empty(t, f.loginLog)
	apiEntry := f.apiLogs[0]
	assert.Equal(t, int64(42), apiEntry.GetUserId())
	assert.Equal(t, int64(7), apiEntry.GetTenantId())
	assert.Equal(t, "alice", apiEntry.GetUsername())
	assert.Equal(t, "req-123", apiEntry.GetRequestId())
	assert.Equal(t, uint32(200), apiEntry.GetStatusCode())
	assert.True(t, apiEntry.GetSuccess())
	assert.Len(t, apiEntry.GetLogHash(), 64)
	assert.NotEmpty(t, apiEntry.GetSignature())

	// 2. API request returning kratos error
	f.fire(nethttp.MethodGet, "/api/case", map[string]string{
		"X-Test-Operation": "/user/List",
		"X-Test-Error":     "forbidden",
	}, "")
	require.Len(t, f.apiLogs, 2)
	assert.Equal(t, uint32(403), f.apiLogs[1].GetStatusCode())
	assert.False(t, f.apiLogs[1].GetSuccess())

	// 3. Login request -> handled by LoginAuditLogMiddleware, skipped by ApiAuditLogMiddleware
	f.fire(nethttp.MethodPost, "/api/case", map[string]string{
		"X-Test-Operation": "/auth/Login",
		HeaderKeyUserAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X)",
	}, `{"username":"alice","password":"secret"}`)
	require.Len(t, f.apiLogs, 2) // skipped by API audit
	require.Len(t, f.loginLog, 1)
	assert.Equal(t, auditV1.LoginAuditLog_LOGIN, f.loginLog[0].GetActionType())
	assert.Equal(t, "alice", f.loginLog[0].GetUsername())
	assert.Equal(t, auditV1.LoginAuditLog_SUCCESS, f.loginLog[0].GetStatus())
	assert.Len(t, f.loginLog[0].GetLogHash(), 64)
	assert.NotEmpty(t, f.loginLog[0].GetSignature())

	// 4. Logout request with JWT and error
	f.fire(nethttp.MethodPost, "/api/case", map[string]string{
		"X-Test-Operation":     "/auth/Logout",
		"X-Test-Error":         "forbidden",
		HeaderKeyAuthorization: "Bearer " + tok,
	}, "")
	require.Len(t, f.loginLog, 2)
	assert.Equal(t, auditV1.LoginAuditLog_LOGOUT, f.loginLog[1].GetActionType())
	assert.Equal(t, auditV1.LoginAuditLog_FAILED, f.loginLog[1].GetStatus())
	assert.Equal(t, int64(42), f.loginLog[1].GetUserId())

	// 5. Bad JWT token + malformed role claims
	f.fire(nethttp.MethodGet, "/api/case", map[string]string{
		"X-Test-Operation":     "/user/BadJwt",
		HeaderKeyAuthorization: "Bearer not-a-jwt",
	}, "")
	badRoleTok := mintTestJWT(t, jwt.MapClaims{
		pkgjwt.ClaimFieldRoleCodes: "not-an-array",
	})
	f.fire(nethttp.MethodGet, "/api/case", map[string]string{
		"X-Test-Operation":     "/user/BadRole",
		HeaderKeyAuthorization: "Bearer " + badRoleTok,
	}, "")
	// Logout is also recorded by ApiAuditLogMiddleware (only loginOperation is skipped).
	require.Len(t, f.apiLogs, 5)
}

func TestLoginAuditLogMiddleware_Helpers(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	mw := NewLoginAuditLogMiddleware(&options{ecPrivateKey: priv})
	assert.Equal(t, "LoginAuditLogMiddleware", mw.Name())

	// nil guards
	mw.Handle(context.Background(), nil, nil)
	NewLoginAuditLogMiddleware(nil).Handle(context.Background(), nil, nil)
	assert.Equal(t, "", mw.hashLog(nil))
	assert.Nil(t, mw.signature(nil))
	assert.Equal(t, int64(0), mw.computeRiskScore(nil))
	assert.Nil(t, mw.computeRiskFactors(nil))

	// Risk score & level
	assert.Equal(t, auditV1.LoginAuditLog_LOW, mw.levelFromScore(10))
	assert.Equal(t, auditV1.LoginAuditLog_MEDIUM, mw.levelFromScore(50))
	assert.Equal(t, auditV1.LoginAuditLog_HIGH, mw.levelFromScore(90))

	failed := &auditV1.LoginAuditLog{
		Status:        trans.Ptr(auditV1.LoginAuditLog_FAILED),
		Username:      trans.Ptr("ghost"),
		IpAddress:     trans.Ptr(""),
		MfaStatus:     trans.Ptr("FAILED_UNVERIFIED"),
		FailureReason: trans.Ptr("incorrect password and mfa error"),
		RiskScore:     trans.Ptr(uint32(85)),
		CreatedAt:     timestamppb.New(time.Now()),
	}
	score := mw.computeRiskScore(failed)
	assert.GreaterOrEqual(t, score, int64(70))
	factors := mw.computeRiskFactors(failed)
	assert.Contains(t, factors, RiskFactorFailedLogin)
	assert.Contains(t, factors, RiskFactorUnknownUser)
	assert.Contains(t, factors, RiskFactorMfaFailed)
	assert.Contains(t, factors, RiskFactorMfaUnverified)
	assert.Contains(t, factors, RiskFactorPasswordFailure)
	assert.Contains(t, factors, RiskFactorMfaFailureReason)
	assert.Contains(t, factors, RiskFactorHighRiskScore)

	// Private IP lowers score & adds INTERNAL_IP
	internal := &auditV1.LoginAuditLog{
		Status:    trans.Ptr(auditV1.LoginAuditLog_SUCCESS),
		UserId:    trans.Ptr(int64(1)),
		IpAddress: trans.Ptr("192.168.1.10"),
		RiskScore: trans.Ptr(uint32(5)),
		DeviceInfo: &auditV1.DeviceInfo{
			ClientId: trans.Ptr("cli"),
		},
	}
	assert.Equal(t, int64(0), mw.computeRiskScore(internal))
	assert.Contains(t, mw.computeRiskFactors(internal), RiskFactorInternalIP)
	assert.Contains(t, mw.computeRiskFactors(internal), RiskFactorLowRiskScore)

	// Anonymous + medium risk score + external IP
	ext := &auditV1.LoginAuditLog{
		Status:    trans.Ptr(auditV1.LoginAuditLog_FAILED),
		IpAddress: trans.Ptr("8.8.8.8"),
		RiskScore: trans.Ptr(uint32(45)),
	}
	fExt := mw.computeRiskFactors(ext)
	assert.Contains(t, fExt, RiskFactorAnonymousLogin)
	assert.Contains(t, fExt, RiskFactorExternalIP)
	assert.Contains(t, fExt, RiskFactorMediumRiskScore)

	// Hash and signature
	h := mw.hashLog(failed)
	assert.Len(t, h, 64)
	failed.LogHash = trans.Ptr(h)
	assert.NotEmpty(t, mw.signature(failed))
}

func TestLoggingUtils_Coverage(t *testing.T) {
	// getRequestId
	assert.Equal(t, "", getRequestId(nil))
	r1 := httptest.NewRequest(nethttp.MethodGet, "/", nil)
	r1.Header.Set(HeaderKeyXRequestID, "id-1")
	assert.Equal(t, "id-1", getRequestId(r1))
	r2 := httptest.NewRequest(nethttp.MethodGet, "/", nil)
	r2.Header.Set(HeaderKeyXCorrelationID, "corr-1")
	assert.Equal(t, "corr-1", getRequestId(r2))
	r3 := httptest.NewRequest(nethttp.MethodGet, "/", nil)
	r3.Header.Set(HeaderKeyXFcRequestID, "fc-1")
	assert.Equal(t, "fc-1", getRequestId(r3))
	r4 := httptest.NewRequest(nethttp.MethodGet, "/", nil)
	assert.NotEmpty(t, getRequestId(r4))

	// getClientID
	assert.Equal(t, "", getClientID(nil, nil))
	rCli := httptest.NewRequest(nethttp.MethodGet, "/", nil)
	rCli.Header.Set(HeaderKeyXClientIP, "header-cid")
	assert.Equal(t, "header-cid", getClientID(rCli, nil))

	// parseUsernameFromBytes & extractUsernameFromRequest
	u, err := parseUsernameFromBytes([]byte(`{"username":"alice"}`))
	require.NoError(t, err)
	assert.Equal(t, "alice", u)
	u, err = parseUsernameFromBytes([]byte("username=bob&password=123"))
	require.NoError(t, err)
	assert.Equal(t, "bob", u)
	_, err = parseUsernameFromBytes([]byte("nothing=here"))
	require.Error(t, err)

	_, err = extractUsernameFromRequest(nil)
	require.Error(t, err)
	reqForm := httptest.NewRequest(nethttp.MethodPost, "/", strings.NewReader("username=carol"))
	u, err = extractUsernameFromRequest(reqForm)
	require.NoError(t, err)
	assert.Equal(t, "carol", u)
	// Body should be restored
	restored, _ := io.ReadAll(reqForm.Body)
	assert.Equal(t, "username=carol", string(restored))

	// tokenHash
	assert.Len(t, tokenHash("abc"), 64)

	// encodeDER with high-bit bytes (0x80 padding branch)
	rHigh := new(big.Int).SetBytes([]byte{0x80, 0x01})
	sHigh := new(big.Int).SetBytes([]byte{0x80, 0x02})
	der, err := encodeDER(rHigh, sHigh)
	require.NoError(t, err)
	assert.Equal(t, byte(0x30), der[0])

	// isPrivateIP
	assert.True(t, isPrivateIP("10.0.0.1"))
	assert.True(t, isPrivateIP("127.0.0.1"))
	assert.False(t, isPrivateIP("8.8.8.8"))
	assert.False(t, isPrivateIP("invalid"))

	// printUserAgent (smoke test)
	printUserAgent("Mozilla/5.0 (Linux; Android 12; Mobile) AppleWebKit/537.36")

	// detectPlatformFromUA
	cases := []struct {
		ua   string
		want string
	}{
		{"", PlatformOther},
		{"okhttp/4.9.0", PlatformAndroidApp},
		{"Mozilla/5.0 (Linux; Android 11; com.example.app)", PlatformAndroidApp},
		{"MyApp/1.0 (iPhone; CPU iPhone OS 15_0)", PlatformiOSApp},
		{"Electron/22.0.0 (Windows NT 10.0)", PlatformDesktopWindows},
		{"Electron/22.0.0 (Macintosh; Mac OS X 10_15)", PlatformDesktopMac},
		{"Electron/22.0.0 (X11; Linux x86_64)", PlatformDesktopLinux},
		{"Electron/22.0.0 win", PlatformDesktopWindows},
		{"Electron/22.0.0 mac", PlatformDesktopMac},
		{"Electron/22.0.0 linux", PlatformDesktopLinux},
		{"Electron/22.0.0 unknown", PlatformOther},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64)", PlatformWeb},
		{"curl/7.81.0", PlatformOther},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, detectPlatformFromUA(tc.ua), "ua=%q", tc.ua)
	}
}
