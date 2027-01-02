package metadata

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
)

type mapHeader map[string]string

func (m mapHeader) Get(key string) string      { return m[key] }
func (m mapHeader) Set(key, value string)      { m[key] = value }
func (m mapHeader) Add(key, value string)      { m[key] = value }
func (m mapHeader) Keys() []string             { return nil }
func (m mapHeader) Values(key string) []string { return nil }

func TestOperatorConstructors(t *testing.T) {
	sys := NewSystemOperator(10)
	assert.Equal(t, authenticationV1.OperatorMetadata_SYSTEM, sys.GetType())
	assert.Equal(t, int64(0), sys.GetUserId())
	assert.Equal(t, int64(10), sys.GetTenantId())
	assert.Equal(t, identityV1.DataScope_ALL, sys.GetDataScope())

	svc := NewServiceOperator(5, 20)
	assert.Equal(t, authenticationV1.OperatorMetadata_SERVICE, svc.GetType())
	assert.Equal(t, int64(5), svc.GetUserId())
	assert.Equal(t, int64(20), svc.GetTenantId())
	assert.Equal(t, identityV1.DataScope_ALL, svc.GetDataScope())

	usr := NewUserOperator(7, 30, 40, identityV1.DataScope_SELF)
	assert.Equal(t, authenticationV1.OperatorMetadata_USER, usr.GetType())
	assert.Equal(t, int64(7), usr.GetUserId())
	assert.Equal(t, int64(30), usr.GetTenantId())
	assert.Equal(t, int64(40), usr.GetOrgUnitId())
	assert.Equal(t, identityV1.DataScope_SELF, usr.GetDataScope())
}

func TestFromClientContext_AndFallback(t *testing.T) {
	info := NewUserOperator(9, 8, 7, identityV1.DataScope_ALL)
	ctx, err := NewContext(context.Background(), info)
	require.NoError(t, err)

	// FromClientContext falls back to server context when client context is absent
	got, err := FromClientContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(9), got.GetUserId())

	// Explicit client context
	encoded, err := EncodeOperatorMetadata(info)
	require.NoError(t, err)
	cctx := metadata.NewClientContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{encoded},
	})
	got2, err := FromClientContext(cctx)
	require.NoError(t, err)
	assert.Equal(t, int64(9), got2.GetUserId())

	// Invalid metadata in server context
	badCtx := metadata.NewServerContext(context.Background(), metadata.Metadata{
		mdOperatorKey: []string{"!!!invalid-base64!!!"},
	})
	_, err = FromServerContext(badCtx)
	assert.Equal(t, ErrInvalidOperator, err)
}

func TestEncodeDecodeOperatorMetadata_Errors(t *testing.T) {
	_, err := EncodeOperatorMetadata(nil)
	assert.Equal(t, ErrNilOperatorMetadata, err)

	_, err = NewContext(context.Background(), nil)
	assert.Equal(t, ErrNilOperatorMetadata, err)

	_, err = DecodeOperatorMetadata("")
	assert.Equal(t, ErrEmptyOperatorMetadataString, err)

	_, err = DecodeOperatorMetadata("!!!bad!!!")
	assert.Error(t, err)
}

func TestRequestHeaderHelpers(t *testing.T) {
	assert.Equal(t, ErrNilRequestHeader, SetOperatorToRequestHeader(nil, NewSystemOperator(0)))
	_, err := GetOperatorFromRequestHeader(nil)
	assert.Equal(t, ErrNilRequestHeader, err)

	hdr := mapHeader{}
	_, err = GetOperatorFromRequestHeader(hdr)
	assert.Equal(t, ErrNoOperatorHeader, err)

	err = SetOperatorToRequestHeader(hdr, nil)
	assert.Equal(t, ErrNilOperatorMetadata, err)

	op := NewUserOperator(1, 2, 3, identityV1.DataScope_ALL)
	require.NoError(t, SetOperatorToRequestHeader(hdr, op))

	got, err := GetOperatorFromRequestHeader(hdr)
	require.NoError(t, err)
	assert.Equal(t, int64(1), got.GetUserId())
	assert.Equal(t, int64(2), got.GetTenantId())

	hdr[mdOperatorKey] = "!!!invalid!!!"
	_, err = GetOperatorFromRequestHeader(hdr)
	assert.Equal(t, ErrInvalidOperator, err)
}
