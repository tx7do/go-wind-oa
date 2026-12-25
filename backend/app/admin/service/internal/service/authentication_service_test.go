package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
)

func TestAuthenticationService_CaptchaNilClientSafe(t *testing.T) {
	svc := &AuthenticationService{
		log:           log.NewHelper(log.DefaultLogger),
		captchaClient: nil,
	}
	_, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "captcha service unavailable")

	_, err = svc.VerifyCaptcha(context.Background(), &authenticationV1.VerifyCaptchaRequest{CaptchaId: "x", UserInput: "y"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "captcha service unavailable")
}
