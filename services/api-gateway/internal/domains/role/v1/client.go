package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	ListRoles(context.Context, *ListRolesInput) (*ListRolesResult, error)
	CreateRole(context.Context, *CreateRoleInput) (*CreateRoleResult, error)
	GetRoleById(context.Context, *GetRoleByIdInput) (*GetRoleByIdResult, error)
	UpdateRole(context.Context, *UpdateRoleInput) (*UpdateRoleResult, error)
	SoftDeleteRole(context.Context, *SoftDeleteRoleInput) error
	RestoreRole(context.Context, *RestoreRoleInput) (*RestoreRoleResult, error)
	ReplaceRolePermissions(context.Context, *ReplaceRolePermissionsInput) (*ReplaceRolePermissionsResult, error)
	ListUsersByRole(context.Context, *ListUsersByRoleInput) (*ListUsersByRoleResult, error)
	AssignUserRole(context.Context, *AssignUserRoleInput) (*AssignUserRoleResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	management authv1.RoleManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		management: authv1.NewRoleManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListRoles(ctx context.Context, input *ListRolesInput) (*ListRolesResult, error) {
	var resp *authv1.ListRolesResponse
	err := c.grpcCall(ctx, c.timeout.ListRoles, c.timeWait.ListRoles, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListRoles(grpcCtx, c.mapper.ToListRolesRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListRolesResult(resp), nil
}

func (c *client) CreateRole(ctx context.Context, input *CreateRoleInput) (*CreateRoleResult, error) {
	var resp *authv1.CreateRoleResponse
	err := c.grpcCall(ctx, c.timeout.CreateRole, c.timeWait.CreateRole, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateRole(grpcCtx, c.mapper.ToCreateRoleRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetRoleDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateRoleResult(resp), nil
}

func (c *client) GetRoleById(ctx context.Context, input *GetRoleByIdInput) (*GetRoleByIdResult, error) {
	var resp *authv1.GetRoleByIdResponse
	err := c.grpcCall(ctx, c.timeout.GetRoleById, c.timeWait.GetRoleById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetRoleById(grpcCtx, c.mapper.ToGetRoleByIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetRoleDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetRoleByIdResult(resp), nil
}

func (c *client) UpdateRole(ctx context.Context, input *UpdateRoleInput) (*UpdateRoleResult, error) {
	var resp *authv1.UpdateRoleResponse
	err := c.grpcCall(ctx, c.timeout.UpdateRole, c.timeWait.UpdateRole, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateRole(grpcCtx, c.mapper.ToUpdateRoleRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetRole() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateRoleResult(resp), nil
}

func (c *client) SoftDeleteRole(ctx context.Context, input *SoftDeleteRoleInput) error {
	return c.grpcCall(ctx, c.timeout.SoftDeleteRole, c.timeWait.SoftDeleteRole, func(grpcCtx context.Context) error {
		_, err := c.management.SoftDeleteRole(grpcCtx, c.mapper.ToSoftDeleteRoleRequest(input))
		return err
	})
}

func (c *client) RestoreRole(ctx context.Context, input *RestoreRoleInput) (*RestoreRoleResult, error) {
	var resp *authv1.RestoreRoleResponse
	err := c.grpcCall(ctx, c.timeout.RestoreRole, c.timeWait.RestoreRole, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RestoreRole(grpcCtx, c.mapper.ToRestoreRoleRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetRole() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRestoreRoleResult(resp), nil
}

func (c *client) ReplaceRolePermissions(ctx context.Context, input *ReplaceRolePermissionsInput) (*ReplaceRolePermissionsResult, error) {
	var resp *authv1.ReplaceRolePermissionsResponse
	err := c.grpcCall(ctx, c.timeout.ReplaceRolePermissions, c.timeWait.ReplaceRolePermissions, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ReplaceRolePermissions(grpcCtx, c.mapper.ToReplaceRolePermissionsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetRoleDetail() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToReplaceRolePermissionsResult(resp), nil
}

func (c *client) ListUsersByRole(ctx context.Context, input *ListUsersByRoleInput) (*ListUsersByRoleResult, error) {
	var resp *authv1.ListUsersByRoleResponse
	err := c.grpcCall(ctx, c.timeout.ListUsersByRole, c.timeWait.ListUsersByRole, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListUsersByRole(grpcCtx, c.mapper.ToListUsersByRoleRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListUsersByRoleResult(resp), nil
}

func (c *client) AssignUserRole(ctx context.Context, input *AssignUserRoleInput) (*AssignUserRoleResult, error) {
	var resp *authv1.AssignUserRoleResponse
	err := c.grpcCall(ctx, c.timeout.AssignUserRole, c.timeWait.AssignUserRole, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.AssignUserRole(grpcCtx, c.mapper.ToAssignUserRoleRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetUser() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToAssignUserRoleResult(resp), nil
}

func (c *client) nilResponseError() error {
	return http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
}

func (c *client) grpcCall(ctx context.Context, timeout, timeWait time.Duration, call func(context.Context) error) error {
	grpcCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	maxRetries := 3
	var err error

	for i := range maxRetries {
		err = call(grpcCtx)
		if err == nil {
			return nil
		}

		st, _ := status.FromError(err)
		if st.Code() != codes.Unavailable && st.Code() != codes.DeadlineExceeded {
			break
		}

		if c.logger != nil {
			c.logger.Info(strings.Join([]string{"Lần gọi role-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}

		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
	if code >= 500 {
		httpErr = httpErr.AsError()
	}
	return httpErr
}
