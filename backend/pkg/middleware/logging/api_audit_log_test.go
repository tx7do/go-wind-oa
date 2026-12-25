package logging

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	"github.com/tx7do/go-utils/trans"
)

func TestGetClientRealIP_DelegatesAntiSpoofing(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.5:9000"
	req.Header.Set(HeaderKeyXForwardedFor, "1.2.3.4")
	// 公网直连对端不得采信伪造 XFF
	assert.Equal(t, "203.0.113.5", getClientRealIP(req))
	assert.Equal(t, "", getClientRealIP(nil))
}

func TestApiAuditLogMiddleware_HashAndSignature(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	mw := NewApiAuditLogMiddleware(&options{ecPrivateKey: priv})
	assert.Equal(t, "ApiAuditLogMiddleware", mw.Name())
	assert.Equal(t, "", mw.hashLog(nil))
	assert.Nil(t, mw.signature(nil))

	entry := &auditV1.ApiAuditLog{
		HttpMethod: trans.Ptr("GET"),
		Path:       trans.Ptr("/admin/v1/users"),
		TenantId:   trans.Ptr(int64(1)),
		UserId:     trans.Ptr(int64(2)),
	}
	h1 := mw.hashLog(entry)
	assert.Len(t, h1, 64)
	entry.LogHash = trans.Ptr(h1)

	sig := mw.signature(entry)
	assert.NotEmpty(t, sig)

	// 排除 log_hash 与 signature 后哈希保持确定
	assert.Equal(t, h1, mw.hashLog(entry))
}
