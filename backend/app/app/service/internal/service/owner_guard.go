package service

import (
	"context"

	oaV1 "go-wind-oa/api/gen/go/oa/service/v1"
	"go-wind-oa/pkg/middleware/auth"
)

// ensureOwner 校验 app 端单据详情归属：仅申请人本人可查看，防止横向越权（IDOR）。
func ensureOwner(ctx context.Context, createdBy int64) error {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return err
	}
	if createdBy != operator.GetUserId() {
		return oaV1.ErrorForbidden("cannot access other user's application")
	}
	return nil
}
