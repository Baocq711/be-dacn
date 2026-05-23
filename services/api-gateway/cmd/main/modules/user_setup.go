package modules

import (
	"time"

	userV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type UserModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func InitUserModule(deps UserModuleDeps) (userV1.Handler, func()) {
	grpcConn, err := createConnection(deps.Address)
	if err != nil {
		deps.Logger.Error("Lỗi tạo kết nối gRPC", logger.Attr("error", err))
	}

	closeFunc := func() {
		closeConnection(grpcConn, deps.Logger)
	}

	clientDeps := userV1.ClientDeps{
		Cc:     grpcConn,
		Mapper: &userV1.ClientMapperImpl{},
		Timeout: userV1.ClientTimeoutConfig{
			GetMe:               300 * time.Second,
			GetMyPermissions:    300 * time.Second,
			UpdateMe:            300 * time.Second,
			UploadAvatar:        300 * time.Second,
			ListUsers:           300 * time.Second,
			AdminGetUserById:    300 * time.Second,
			AdminCreateUser:     300 * time.Second,
			AdminUpdateUserById: 300 * time.Second,
			DeleteUserById:      300 * time.Second,
		},
		TimeWait: userV1.ClientTimeWaitConfig{
			GetMe:               200 * time.Millisecond,
			GetMyPermissions:    200 * time.Millisecond,
			UpdateMe:            200 * time.Millisecond,
			UploadAvatar:        200 * time.Millisecond,
			ListUsers:           200 * time.Millisecond,
			AdminGetUserById:    200 * time.Millisecond,
			AdminCreateUser:     200 * time.Millisecond,
			AdminUpdateUserById: 200 * time.Millisecond,
			DeleteUserById:      200 * time.Millisecond,
		},
		Logger: deps.Logger,
	}
	client := userV1.NewClient(clientDeps)

	serviceDeps := userV1.ServiceDeps{
		Client: client,
	}
	userService := userV1.NewService(serviceDeps)

	handlerDeps := userV1.HandlerDeps{
		Service:    userService,
		Mapper:     &userV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	}
	return userV1.NewHandler(handlerDeps), closeFunc
}
