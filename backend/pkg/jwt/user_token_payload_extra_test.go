package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	authn "github.com/tx7do/kratos-authn/engine"

	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
)

func TestNewUserTokenAuthClaims_WithExpirationAndJti(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	payload := NewUserTokenPayload("alice", 1, 2, nil, nil, nil, nil, nil)
	payload.Jti = trans.Ptr("jti-123")

	claims := NewUserTokenAuthClaims(payload, &exp)
	assert.Equal(t, exp.Unix(), (*claims)[authn.ClaimFieldExpirationTime])
	assert.Equal(t, "jti-123", (*claims)[authn.ClaimFieldJwtID])
}

func TestNewUserTokenPayloadWithClaims_EdgeCases(t *testing.T) {
	// Empty claims should not error or panic
	payload, err := NewUserTokenPayloadWithClaims(&authn.AuthClaims{})
	require.NoError(t, err)
	assert.NotNil(t, payload)

	// Full claims with jti and wrong types
	claims := &authn.AuthClaims{
		authn.ClaimFieldSubject: "charlie",
		authn.ClaimFieldJwtID:   "jti-456",
		ClaimFieldUserID:        "not-a-number",
		ClaimFieldTenantID:      "not-a-number",
		ClaimFieldClientID:      123,
		ClaimFieldDeviceID:      123,
		ClaimFieldRoleCodes:     "not-a-slice",
		ClaimFieldDataScope:     identityV1.DataScope_ALL.String(),
		ClaimFieldOrgUnitID:     "not-a-number",
	}
	payload2, err := NewUserTokenPayloadWithClaims(claims)
	require.NoError(t, err)
	assert.Equal(t, "charlie", payload2.GetUsername())
	assert.Equal(t, "jti-456", payload2.GetJti())
	assert.Equal(t, identityV1.DataScope_ALL, payload2.GetDataScope())
}

func TestNewUserTokenPayloadWithJwtMapClaims_EdgeCases(t *testing.T) {
	// []string roles
	p, err := NewUserTokenPayloadWithJwtMapClaims(jwt.MapClaims{
		"sub":               "dave",
		ClaimFieldRoleCodes: []string{"admin", "user"},
	})
	require.NoError(t, err)
	assert.Equal(t, "dave", p.GetUsername())
	assert.Equal(t, []string{"admin", "user"}, p.GetRoles())

	// invalid roleCodes type returns error
	_, err = NewUserTokenPayloadWithJwtMapClaims(jwt.MapClaims{
		ClaimFieldRoleCodes: "invalid-type",
	})
	require.Error(t, err)

	// Malicious wrong-typed numeric/string claims must not panic
	p2, err := NewUserTokenPayloadWithJwtMapClaims(jwt.MapClaims{
		"sub":               123,
		ClaimFieldUserID:    "bad",
		ClaimFieldTenantID:  "bad",
		ClaimFieldClientID:  999,
		ClaimFieldDeviceID:  999,
		ClaimFieldDataScope: 999,
		ClaimFieldOrgUnitID: "bad",
	})
	require.NoError(t, err)
	assert.Equal(t, int64(0), p2.GetUserId())
}

func TestIsTokenExpired(t *testing.T) {
	assert.True(t, IsTokenExpired(nil))
	assert.False(t, IsTokenExpired(&authn.AuthClaims{}))

	past := float64(time.Now().Add(-5 * time.Minute).Unix())
	assert.True(t, IsTokenExpired(&authn.AuthClaims{authn.ClaimFieldExpirationTime: past}))

	future := float64(time.Now().Add(5 * time.Minute).Unix())
	assert.False(t, IsTokenExpired(&authn.AuthClaims{authn.ClaimFieldExpirationTime: future}))
}

func TestIsTokenNotValidYet(t *testing.T) {
	assert.True(t, IsTokenNotValidYet(nil))
	assert.False(t, IsTokenNotValidYet(&authn.AuthClaims{}))

	future := float64(time.Now().Add(5 * time.Minute).Unix())
	assert.True(t, IsTokenNotValidYet(&authn.AuthClaims{authn.ClaimFieldNotBefore: future}))

	past := float64(time.Now().Add(-5 * time.Minute).Unix())
	assert.False(t, IsTokenNotValidYet(&authn.AuthClaims{authn.ClaimFieldNotBefore: past}))
}
