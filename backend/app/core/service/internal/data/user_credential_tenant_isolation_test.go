package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	"go-wind-oa/app/core/service/internal/data/ent/usercredential"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestUserCredentialRepo_TenantWriteIsolation(t *testing.T) {
	ec := newPagingTestClient(t)
	sysCtx := oaViewer.NewSystemViewerContext(context.Background())

	cred, err := ec.Client().UserCredential.Create().
		SetTenantID(101).
		SetUserID(1).
		SetIdentityType(usercredential.IdentityTypeUsername).
		SetIdentifier("tenant101-user").
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential("hash-value").
		SetStatus(usercredential.StatusEnabled).
		Save(sysCtx)
	require.NoError(t, err)

	repo := &UserCredentialRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
	}

	// Cross-tenant Delete must not remove tenant 101's credential
	otherTenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(2, 202, 0, "", 0))
	err = repo.Delete(otherTenantCtx, cred.ID)
	require.Error(t, err)

	exists, err := ec.Client().UserCredential.Query().Where(usercredential.IDEQ(cred.ID)).Exist(sysCtx)
	require.NoError(t, err)
	assert.True(t, exists)

	// Cross-tenant DeleteByUserId must not remove tenant 101's credential
	err = repo.DeleteByUserId(otherTenantCtx, 1)
	require.Error(t, err)

	exists, err = ec.Client().UserCredential.Query().Where(usercredential.IDEQ(cred.ID)).Exist(sysCtx)
	require.NoError(t, err)
	assert.True(t, exists)

	// Same-tenant Delete succeeds
	sameTenantCtx := viewer.WithContext(context.Background(), oaViewer.NewUserViewer(1, 101, 0, "", 0))
	require.NoError(t, repo.Delete(sameTenantCtx, cred.ID))

	exists, err = ec.Client().UserCredential.Query().Where(usercredential.IDEQ(cred.ID)).Exist(sysCtx)
	require.NoError(t, err)
	assert.False(t, exists)
}
