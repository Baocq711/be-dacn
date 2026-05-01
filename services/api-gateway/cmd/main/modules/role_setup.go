package modules

import (
	roleV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/role/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type RoleModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func roleTimeoutConfig() roleV1.ClientTimeoutConfig {
	return roleV1.ClientTimeoutConfig{
		ListRoles:              defaultClientTimeout,
		CreateRole:             defaultClientTimeout,
		GetRoleById:            defaultClientTimeout,
		UpdateRole:             defaultClientTimeout,
		SoftDeleteRole:         defaultClientTimeout,
		RestoreRole:            defaultClientTimeout,
		ReplaceRolePermissions: defaultClientTimeout,
		ListUsersByRole:        defaultClientTimeout,
		AssignUserRole:         defaultClientTimeout,
	}
}

func roleTimeWaitConfig() roleV1.ClientTimeWaitConfig {
	return roleV1.ClientTimeWaitConfig{
		ListRoles:              defaultClientTimeWait,
		CreateRole:             defaultClientTimeWait,
		GetRoleById:            defaultClientTimeWait,
		UpdateRole:             defaultClientTimeWait,
		SoftDeleteRole:         defaultClientTimeWait,
		RestoreRole:            defaultClientTimeWait,
		ReplaceRolePermissions: defaultClientTimeWait,
		ListUsersByRole:        defaultClientTimeWait,
		AssignUserRole:         defaultClientTimeWait,
	}
}

func InitRoleModule(deps RoleModuleDeps) (roleV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := roleV1.NewClient(roleV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &roleV1.ClientMapperImpl{},
		Timeout:  roleTimeoutConfig(),
		TimeWait: roleTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := roleV1.NewService(roleV1.ServiceDeps{
		Client: client,
	})

	handler := roleV1.NewHandler(roleV1.HandlerDeps{
		Service:    service,
		Mapper:     &roleV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})

	return handler, closeFunc
}
