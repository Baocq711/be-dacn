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
	SignIn(ctx context.Context, req *SignInInput) (*SignInResult, error)
	SignUp(ctx context.Context, req *SignUpInput) error
	SendSignUpOtp(ctx context.Context, req *SendSignUpOtpInput) error
	SignOut(ctx context.Context, req *SignOutInput) error
	RefreshToken(ctx context.Context, req *RefreshTokenInput) (*RefreshTokenResult, error)
	ChangePassword(ctx context.Context, req *ChangePasswordInput) error
	GetGoogleAuthUrl(ctx context.Context, req *GetGoogleAuthUrlInput) (*GetGoogleAuthUrlResult, error)
	GoogleCallback(ctx context.Context, req *GoogleCallbackInput) (*GoogleCallbackResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	client   authv1.AuthServiceClient
	mapper   ClientMapper
	timeout  ClientTimeoutConfig
	timeWait ClientTimeWaitConfig
	logger   *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		client:   authv1.NewAuthServiceClient(deps.Cc),
		timeout:  deps.Timeout,
		timeWait: deps.TimeWait,
		mapper:   deps.Mapper,
		logger:   deps.Logger,
	}
}

func (c *client) SignIn(ctx context.Context, req *SignInInput) (*SignInResult, error) {
	// grpcCtx, cancel := context.WithTimeout(ctx, c.timeout.SignIn)
	// defer cancel()

	// var resp *authv1.SignInResponse
	// var err error
	// maxRetries := 3

	// for i := range maxRetries {
	// 	resp, err = c.client.SignIn(grpcCtx, c.mapper.ToSignInRequest(req))
	// 	if err == nil {
	// 		break
	// 	}

	// 	st, _ := status.FromError(err)
	// 	if st.Code() != codes.Unavailable && st.Code() != codes.DeadlineExceeded {
	// 		break
	// 	}

	// 	c.logger.Info(strings.Join([]string{"Lần gọi thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
	// 	time.Sleep(c.timeWait.SignIn)
	// }

	var resp *authv1.SignInResponse
	err := c.grpcCall(ctx, c.timeout.SignIn, c.timeWait.SignIn, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.SignIn(grpcCtx, c.mapper.ToSignInRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return nil, http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToSignInResult(resp), nil
}

func (c *client) SignUp(ctx context.Context, req *SignUpInput) error {
	err := c.grpcCall(ctx, c.timeout.SignUp, c.timeWait.SignUp, func(grpcCtx context.Context) error {
		_, err := c.client.SignUp(grpcCtx, c.mapper.ToSignUpRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	return nil
}

func (c *client) SendSignUpOtp(ctx context.Context, req *SendSignUpOtpInput) error {
	err := c.grpcCall(ctx, c.timeout.SendSignUpOtp, c.timeWait.SendSignUpOtp, func(grpcCtx context.Context) error {
		_, err := c.client.SendSignUpOtp(grpcCtx, c.mapper.ToSendSignUpOtpRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	return nil
}

func (c *client) SignOut(ctx context.Context, req *SignOutInput) error {
	err := c.grpcCall(ctx, c.timeout.SignOut, c.timeWait.SignOut, func(grpcCtx context.Context) error {
		_, err := c.client.SignOut(grpcCtx, c.mapper.ToSignOutRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	return nil
}

func (c *client) RefreshToken(ctx context.Context, req *RefreshTokenInput) (*RefreshTokenResult, error) {
	var resp *authv1.RefreshTokenResponse
	err := c.grpcCall(ctx, c.timeout.RefreshToken, c.timeWait.RefreshToken, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.RefreshToken(grpcCtx, c.mapper.ToRefreshTokenRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return nil, http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToRefreshTokenResult(resp), nil
}

func (c *client) ChangePassword(ctx context.Context, req *ChangePasswordInput) error {
	err := c.grpcCall(ctx, c.timeout.ChangePassword, c.timeWait.ChangePassword, func(grpcCtx context.Context) error {
		_, err := c.client.ChangePassword(grpcCtx, c.mapper.ToChangePasswordRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	return nil
}

func (c *client) GetGoogleAuthUrl(ctx context.Context, req *GetGoogleAuthUrlInput) (*GetGoogleAuthUrlResult, error) {
	var resp *authv1.GetGoogleAuthUrlResponse
	err := c.grpcCall(ctx, c.timeout.GetGoogleAuthUrl, c.timeWait.GetGoogleAuthUrl, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetGoogleAuthUrl(grpcCtx, c.mapper.ToGetGoogleAuthUrlRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return nil, http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetGoogleAuthUrlResult(resp), nil
}

func (c *client) GoogleCallback(ctx context.Context, req *GoogleCallbackInput) (*GoogleCallbackResult, error) {
	var resp *authv1.GoogleCallbackResponse
	err := c.grpcCall(ctx, c.timeout.GoogleCallback, c.timeWait.GoogleCallback, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GoogleCallback(grpcCtx, c.mapper.ToGoogleCallbackRequest(req))
		return err
	})

	if err != nil {
		code, msg, err := converter.GRPCErrorToHTTP(err)
		return nil, http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: err})
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGoogleCallbackResult(resp), nil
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

		c.logger.Info(strings.Join([]string{"Lần gọi thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	return http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
}
