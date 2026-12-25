package ent

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
)

func TestMetaDataToUserViewerContext(t *testing.T) {
	assert.Nil(t, metaDataToUserViewerContext(nil, "trace-1"))

	md := &authenticationV1.OperatorMetadata{
		UserId:    12,
		TenantId:  3,
		OrgUnitId: 9,
		DataScope: identityV1.DataScope_SELF,
	}
	vc := metaDataToUserViewerContext(md, "trace-xyz")
	require.NotNil(t, vc)
	assert.Equal(t, int64(12), vc.UserID())
	assert.Equal(t, int64(3), vc.TenantID())
	assert.Equal(t, int64(9), vc.OrgUnitID())
	assert.Equal(t, "trace-xyz", vc.TraceID())
}

func TestServerMiddleware_FallbackSystemViewer(t *testing.T) {
	mw := Server()
	var captured viewer.Context
	handler := mw(func(ctx context.Context, _ any) (any, error) {
		vc, ok := viewer.FromContext(ctx)
		require.True(t, ok)
		captured = vc
		return "ok", nil
	})
	resp, err := handler(context.Background(), "req")
	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
	require.NotNil(t, captured)
	assert.True(t, captured.IsSystemContext())
}
