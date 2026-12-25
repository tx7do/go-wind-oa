package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-oa/api/gen/go/identity/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

func TestUserProfileService_UpdateUserMassAssignmentGuard(t *testing.T) {
	svc := &UserProfileService{}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 10})

	// nil request / nil data 拒绝不 panic
	_, err := svc.UpdateUser(ctx, nil)
	require.Error(t, err)
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{})
	require.Error(t, err)

	// 缺少 update_mask 或空 update_mask 必须 fail-closed 拒绝
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{Data: &identityV1.User{}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "update_mask")

	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Data:       &identityV1.User{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{}},
	})
	require.Error(t, err)

	// 全部为敏感字段时过滤后为空，必须拒绝
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Data:       &identityV1.User{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"tenant_id", "role_id", "status", "username"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no allowed profile fields")
}
