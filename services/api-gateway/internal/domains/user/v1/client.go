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
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client interface {
	GetMe(ctx context.Context) (*GetMeResult, error)
	GetMyPermissions(ctx context.Context) (*GetMyPermissionsResult, error)
	UpdateMe(ctx context.Context, req *UpdateMeInput) (*UpdateMeResult, error)
	UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error)
	ListUsers(ctx context.Context, req *ListUsersInput) (*ListUsersResult, error)
	AdminGetUserById(ctx context.Context, req *AdminGetUserByIdInput) (*AdminGetUserByIdResult, error)
	AdminUpdateUserById(ctx context.Context, req *AdminUpdateUserByIdInput) (*AdminUpdateUserByIdResult, error)
	DeleteUserById(ctx context.Context, req *DeleteUserByIdInput) error
	AdminCreateUser(ctx context.Context, req *AdminCreateUserInput) (*AdminCreateUserResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	client           authv1.UserServiceClient
	managementClient authv1.UserManagementServiceClient
	mapper           ClientMapper
	timeout          ClientTimeoutConfig
	timeWait         ClientTimeWaitConfig
	logger           *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		client:           authv1.NewUserServiceClient(deps.Cc),
		managementClient: authv1.NewUserManagementServiceClient(deps.Cc),
		mapper:           deps.Mapper,
		timeout:          deps.Timeout,
		timeWait:         deps.TimeWait,
		logger:           deps.Logger,
	}
}

func (c *client) GetMe(ctx context.Context) (*GetMeResult, error) {
	var resp *authv1.GetMeResponse

	err := c.grpcCall(ctx, c.timeout.GetMe, c.timeWait.GetMe, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetMe(grpcCtx, &emptypb.Empty{})
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.User == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToGetMeResult(resp), nil
}

func (c *client) GetMyPermissions(ctx context.Context) (*GetMyPermissionsResult, error) {
	var resp *authv1.GetMyPermissionsResponse

	err := c.grpcCall(ctx, c.timeout.GetMyPermissions, c.timeWait.GetMyPermissions, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetMyPermissions(grpcCtx, &emptypb.Empty{})
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return &GetMyPermissionsResult{Permissions: resp.Permissions}, nil
}

func (c *client) UpdateMe(ctx context.Context, req *UpdateMeInput) (*UpdateMeResult, error) {
	var resp *authv1.UpdateMeResponse

	err := c.grpcCall(ctx, c.timeout.UpdateMe, c.timeWait.UpdateMe, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.UpdateMe(grpcCtx, c.mapper.ToUpdateMeRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.User == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToUpdateMeResult(resp), nil
}

func (c *client) UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error) {
	var resp *authv1.UploadAvatarResponse

	err := c.grpcCall(ctx, c.timeout.UploadAvatar, c.timeWait.UploadAvatar, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.UploadAvatar(grpcCtx, c.mapper.ToUploadAvatarRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToUploadAvatarResult(resp), nil
}

func (c *client) ListUsers(ctx context.Context, req *ListUsersInput) (*ListUsersResult, error) {
	var resp *authv1.ListUsersResponse

	err := c.grpcCall(ctx, c.timeout.ListUsers, c.timeWait.ListUsers, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.managementClient.ListUsers(grpcCtx, c.mapper.ToListUsersRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToListUsersResult(resp), nil
}

func (c *client) AdminGetUserById(ctx context.Context, req *AdminGetUserByIdInput) (*AdminGetUserByIdResult, error) {
	var resp *authv1.GetUserByIdResponse

	err := c.grpcCall(ctx, c.timeout.AdminGetUserById, c.timeWait.AdminGetUserById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.managementClient.GetUserById(grpcCtx, c.mapper.ToGetUserByIdRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.User == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToAdminGetUserByIdResult(resp), nil
}

func (c *client) AdminUpdateUserById(ctx context.Context, req *AdminUpdateUserByIdInput) (*AdminUpdateUserByIdResult, error) {
	var resp *authv1.UpdateUserByIdResponse

	err := c.grpcCall(ctx, c.timeout.AdminUpdateUserById, c.timeWait.AdminUpdateUserById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.managementClient.UpdateUserById(grpcCtx, c.mapper.ToUpdateUserByIdRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.User == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToAdminUpdateUserByIdResult(resp), nil
}

func (c *client) AdminCreateUser(ctx context.Context, req *AdminCreateUserInput) (*AdminCreateUserResult, error) {
	var resp *authv1.CreateUserByAdminResponse

	err := c.grpcCall(ctx, c.timeout.AdminCreateUser, c.timeWait.AdminCreateUser, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.managementClient.CreateUserByAdmin(grpcCtx, c.mapper.ToCreateUserByAdminRequest(req))
		return err
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.User == nil {
		return nil, http.New().
			InternalServerError().
			WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
			AsError()
	}

	return c.mapper.ToAdminCreateUserResult(resp), nil
}

func (c *client) DeleteUserById(ctx context.Context, req *DeleteUserByIdInput) error {
	err := c.grpcCall(ctx, c.timeout.DeleteUserById, c.timeWait.DeleteUserById, func(grpcCtx context.Context) error {
		_, err := c.managementClient.DeleteUserById(grpcCtx, c.mapper.ToDeleteUserByIdRequest(req))
		return err
	})
	return err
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
			c.logger.Info(strings.Join([]string{"Lần gọi user-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}

		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := http.New().
		WithStatusCode(code).
		WithMessage(msg).
		WithErrorDetail(http.ErrorDetail{Field: errDetail})

	if code >= 500 {
		httpErr = httpErr.AsError()
	}

	return httpErr
}
