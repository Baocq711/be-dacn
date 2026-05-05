package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	roleV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/role/v1"
	roleDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/role/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type RoleModuleDeps struct {
	Querier    sqlc.Querier
	Tx         db.TxManager
	Grpc       *grpc.Error
	Validation *validation.Validation
	Cache      *cache.RolePermissionCache
	Logger     *logger.Logger
}

type RoleModule struct {
	ManagementHandler authv1.RoleManagementServiceServer
	InternalHandler   authv1.RoleInternalServiceServer
	Repository        roleV1.Repository
}

func InitRoleModule(deps RoleModuleDeps) RoleModule {
	repo := roleV1.NewRepository(deps.Querier)

	service := roleV1.NewService(roleV1.ServiceDeps{
		RoleRepository: repo,
		Tx:             deps.Tx,
		Grpc:           deps.Grpc,
		Cache:          deps.Cache,
		Logger:         deps.Logger,
	})

	handlerDeps := roleV1.HandlerDeps{
		RoleService: service,
		Validation:  deps.Validation,
		Mapper:      &roleDto.HandlerMapperImpl{},
	}

	return RoleModule{
		ManagementHandler: roleV1.NewManagementHandler(handlerDeps),
		InternalHandler:   roleV1.NewInternalHandler(handlerDeps),
		Repository:        repo,
	}
}
