package modules

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/config"
	authV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type AuthModuleDeps struct {
	Address    string
	Env        *config.Env
	Logger     *logger.Logger
	Validation *validation.Validation
}

func InitAuthModule(deps AuthModuleDeps) (authV1.Handler, func()) {
	grpcConn, err := createConnection(deps.Address)
	if err != nil {
		deps.Logger.Error("Lỗi tạo kết nối gRPC", logger.Attr("error", err))
	}

	closeFunc := func() {
		closeConnection(grpcConn, deps.Logger)
	}

	clientDeps := authV1.ClientDeps{
		Cc: grpcConn,
		Timeout: authV1.ClientTimeoutConfig{
			SignIn:                300 * time.Second,
			SignUp:                300 * time.Second,
			SendSignUpOtp:         300 * time.Second,
			SendForgotPasswordOtp: 300 * time.Second,
			ResetPassword:         300 * time.Second,
			SignOut:               300 * time.Second,
			RefreshToken:          300 * time.Second,
			ChangePassword:        300 * time.Second,
			GetGoogleAuthUrl:      300 * time.Second,
			GoogleCallback:        10 * time.Second,
		},
		Logger: deps.Logger,
		Mapper: &authV1.ClientMapperImpl{},
		TimeWait: authV1.ClientTimeWaitConfig{
			SignIn:                200 * time.Millisecond,
			SignUp:                200 * time.Millisecond,
			SendSignUpOtp:         200 * time.Millisecond,
			SendForgotPasswordOtp: 200 * time.Millisecond,
			ResetPassword:         200 * time.Millisecond,
			SignOut:               200 * time.Millisecond,
			RefreshToken:          200 * time.Millisecond,
			ChangePassword:        200 * time.Millisecond,
			GetGoogleAuthUrl:      200 * time.Millisecond,
			GoogleCallback:        200 * time.Millisecond,
		},
	}
	client := authV1.NewClient(clientDeps)

	serviceDeps := authV1.ServiceDeps{
		Client: client,
	}
	authService := authV1.NewService(serviceDeps)

	handlerDeps := authV1.HandlerDeps{
		Service:    authService,
		Env:        deps.Env,
		Mapper:     &authV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}
	return authV1.NewHandler(handlerDeps), closeFunc
}
