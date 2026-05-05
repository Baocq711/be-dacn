package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	permissionV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1"
	permissionDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type PermissionModuleDeps struct {
	Querier    sqlc.Querier
	Grpc       *grpc.Error
	Validation *validation.Validation
	Cache      *cache.RolePermissionCache
	Logger     *logger.Logger
}

type PermissionModule struct {
	ManagementHandler authv1.PermissionManagementServiceServer
	InternalHandler   authv1.PermissionInternalServiceServer
	Repository        permissionV1.Repository
}

func InitPermissionModule(deps PermissionModuleDeps) PermissionModule {
	repo := permissionV1.NewRepository(deps.Querier)

	service := permissionV1.NewService(permissionV1.ServiceDeps{
		PermissionRepository: repo,
		Grpc:                 deps.Grpc,
		Cache:                deps.Cache,
		Logger:               deps.Logger,
	})

	handlerDeps := permissionV1.HandlerDeps{
		PermissionService: service,
		Validation:        deps.Validation,
		Mapper:            &permissionDto.HandlerMapperImpl{},
	}

	return PermissionModule{
		ManagementHandler: permissionV1.NewManagementHandler(handlerDeps),
		InternalHandler:   permissionV1.NewInternalHandler(handlerDeps),
		Repository:        repo,
	}
}
