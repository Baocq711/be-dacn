package modules

import (
	permissionV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/permission/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type PermissionModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func permissionTimeoutConfig() permissionV1.ClientTimeoutConfig {
	return permissionV1.ClientTimeoutConfig{
		ListPermissions:      defaultClientTimeout,
		CreatePermission:     defaultClientTimeout,
		GetPermissionById:    defaultClientTimeout,
		UpdatePermission:     defaultClientTimeout,
		SoftDeletePermission: defaultClientTimeout,
		RestorePermission:    defaultClientTimeout,
	}
}

func permissionTimeWaitConfig() permissionV1.ClientTimeWaitConfig {
	return permissionV1.ClientTimeWaitConfig{
		ListPermissions:      defaultClientTimeWait,
		CreatePermission:     defaultClientTimeWait,
		GetPermissionById:    defaultClientTimeWait,
		UpdatePermission:     defaultClientTimeWait,
		SoftDeletePermission: defaultClientTimeWait,
		RestorePermission:    defaultClientTimeWait,
	}
}

func InitPermissionModule(deps PermissionModuleDeps) (permissionV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := permissionV1.NewClient(permissionV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &permissionV1.ClientMapperImpl{},
		Timeout:  permissionTimeoutConfig(),
		TimeWait: permissionTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := permissionV1.NewService(permissionV1.ServiceDeps{
		Client: client,
	})

	handler := permissionV1.NewHandler(permissionV1.HandlerDeps{
		Service:    service,
		Mapper:     &permissionV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})

	return handler, closeFunc
}
