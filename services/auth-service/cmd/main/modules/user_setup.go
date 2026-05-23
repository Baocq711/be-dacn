package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	authV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1"
	userV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1"
	userDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type UserModuleDeps struct {
	Querier    sqlc.Querier
	Grpc       *grpc.Error
	Validation *validation.Validation
	Cloudinary *cloudinary.Client
	Tx         db.TxManager
	Hasher     hasher.PasswordHasher
}

type UserModuleResult struct {
	Handler           authv1.UserServiceServer
	ManagementHandler authv1.UserManagementServiceServer
	Repository        userV1.Repository
}

func InitUserModule(deps UserModuleDeps) UserModuleResult {
	repository := userV1.NewRepository(deps.Querier)

	service := userV1.NewService(userV1.ServiceDeps{
		Repository:  repository,
		Grpc:        deps.Grpc,
		Cloudinary:  deps.Cloudinary,
		Tx:          deps.Tx,
		Hasher:      deps.Hasher,
		AuthCreator: authV1.NewAdminCreateAuthAdapter(),
	})

	handler := userV1.NewHandler(userV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &userDto.HandlerMapperImpl{},
	})

	managementHandler := userV1.NewManagementHandler(service, deps.Validation, &userDto.HandlerMapperImpl{})

	return UserModuleResult{
		Handler:           handler,
		ManagementHandler: managementHandler,
		Repository:        repository,
	}
}
