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
	ListPermissions(context.Context, *ListPermissionsInput) (*ListPermissionsResult, error)
	CreatePermission(context.Context, *CreatePermissionInput) (*CreatePermissionResult, error)
	GetPermissionById(context.Context, *GetPermissionByIdInput) (*GetPermissionByIdResult, error)
	UpdatePermission(context.Context, *UpdatePermissionInput) (*UpdatePermissionResult, error)
	SoftDeletePermission(context.Context, *SoftDeletePermissionInput) error
	RestorePermission(context.Context, *RestorePermissionInput) (*RestorePermissionResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	management authv1.PermissionManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		management: authv1.NewPermissionManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListPermissions(ctx context.Context, input *ListPermissionsInput) (*ListPermissionsResult, error) {
	var resp *authv1.ListPermissionsResponse
	err := c.grpcCall(ctx, c.timeout.ListPermissions, c.timeWait.ListPermissions, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.ListPermissions(grpcCtx, c.mapper.ToListPermissionsRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToListPermissionsResult(resp), nil
}

func (c *client) CreatePermission(ctx context.Context, input *CreatePermissionInput) (*CreatePermissionResult, error) {
	var resp *authv1.CreatePermissionResponse
	err := c.grpcCall(ctx, c.timeout.CreatePermission, c.timeWait.CreatePermission, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreatePermission(grpcCtx, c.mapper.ToCreatePermissionRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPermission() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreatePermissionResult(resp), nil
}

func (c *client) GetPermissionById(ctx context.Context, input *GetPermissionByIdInput) (*GetPermissionByIdResult, error) {
	var resp *authv1.GetPermissionByIdResponse
	err := c.grpcCall(ctx, c.timeout.GetPermissionById, c.timeWait.GetPermissionById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.GetPermissionById(grpcCtx, c.mapper.ToGetPermissionByIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPermission() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetPermissionByIdResult(resp), nil
}

func (c *client) UpdatePermission(ctx context.Context, input *UpdatePermissionInput) (*UpdatePermissionResult, error) {
	var resp *authv1.UpdatePermissionResponse
	err := c.grpcCall(ctx, c.timeout.UpdatePermission, c.timeWait.UpdatePermission, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdatePermission(grpcCtx, c.mapper.ToUpdatePermissionRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPermission() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdatePermissionResult(resp), nil
}

func (c *client) SoftDeletePermission(ctx context.Context, input *SoftDeletePermissionInput) error {
	return c.grpcCall(ctx, c.timeout.SoftDeletePermission, c.timeWait.SoftDeletePermission, func(grpcCtx context.Context) error {
		_, err := c.management.SoftDeletePermission(grpcCtx, c.mapper.ToSoftDeletePermissionRequest(input))
		return err
	})
}

func (c *client) RestorePermission(ctx context.Context, input *RestorePermissionInput) (*RestorePermissionResult, error) {
	var resp *authv1.RestorePermissionResponse
	err := c.grpcCall(ctx, c.timeout.RestorePermission, c.timeWait.RestorePermission, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.RestorePermission(grpcCtx, c.mapper.ToRestorePermissionRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetPermission() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToRestorePermissionResult(resp), nil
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
			c.logger.Info(strings.Join([]string{"Lần gọi permission-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
