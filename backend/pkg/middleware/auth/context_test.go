package auth

import (
	"context"
	"testing"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
)

func TestContext(t *testing.T) {
	// 空 context 应返回 ErrMissingJwtToken
	if got, err := FromContext(context.Background()); err != ErrMissingJwtToken || got != nil {
		t.Fatalf("empty ctx = (%v, %v), want (nil, ErrMissingJwtToken)", got, err)
	}

	// 回归 Bug #9：typed nil pointer 必须被拒绝
	nilCtx := NewContext(context.Background(), nil)
	if got, err := FromContext(nilCtx); err != ErrMissingJwtToken || got != nil {
		t.Fatalf("typed nil ctx = (%v, %v), want (nil, ErrMissingJwtToken)", got, err)
	}

	// 正常 claims
	tid := int64(7)
	want := &authenticationV1.UserTokenPayload{UserId: 42, TenantId: &tid}
	ctx := NewContext(context.Background(), want)
	got, err := FromContext(ctx)
	if err != nil || got.GetUserId() != 42 || got.GetTenantId() != 7 {
		t.Fatalf("valid ctx = (%v, %v)", got, err)
	}
}
