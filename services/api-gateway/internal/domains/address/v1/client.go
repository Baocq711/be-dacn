package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client interface {
	GetAllProvinces(context.Context) (*GetAllProvincesResult, error)
	GetDistrictsByProvinceCode(context.Context, *GetDistrictsByProvinceCodeInput) (*GetDistrictsByProvinceCodeResult, error)
	GetWardsByDistrictCode(context.Context, *GetWardsByDistrictCodeInput) (*GetWardsByDistrictCodeResult, error)
	GetProviderLocationCode(context.Context, *GetProviderLocationCodeInput) (*GetProviderLocationCodeResult, error)
	CreateAddress(context.Context, *CreateAddressInput) (*CreateAddressResult, error)
	GetAddresses(context.Context) (*GetAddressesResult, error)
	GetAddressById(context.Context, *GetAddressByIdInput) (*GetAddressByIdResult, error)
	UpdateAddress(context.Context, *UpdateAddressInput) (*UpdateAddressResult, error)
	DeleteAddress(context.Context, *DeleteAddressInput) error
	CalculateShippingFee(context.Context, *CalculateShippingFeeInput) (*CalculateShippingFeeResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	client   addressv1.AddressServiceClient
	mapper   ClientMapper
	timeout  ClientTimeoutConfig
	timeWait ClientTimeWaitConfig
	logger   *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		client:   addressv1.NewAddressServiceClient(deps.Cc),
		mapper:   deps.Mapper,
		timeout:  deps.Timeout,
		timeWait: deps.TimeWait,
		logger:   deps.Logger,
	}
}

func (c *client) GetAllProvinces(ctx context.Context) (*GetAllProvincesResult, error) {
	var resp *addressv1.GetAllProvincesResponse
	err := c.grpcCall(ctx, c.timeout.GetAllProvinces, c.timeWait.GetAllProvinces, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetAllProvinces(grpcCtx, &emptypb.Empty{})
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetAllProvincesResult(resp), nil
}

func (c *client) GetDistrictsByProvinceCode(ctx context.Context, input *GetDistrictsByProvinceCodeInput) (*GetDistrictsByProvinceCodeResult, error) {
	var resp *addressv1.GetDistrictsByProvinceCodeResponse
	err := c.grpcCall(ctx, c.timeout.GetDistrictsByProvinceCode, c.timeWait.GetDistrictsByProvinceCode, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetDistrictsByProvinceCode(grpcCtx, c.mapper.ToGetDistrictsByProvinceCodeRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetDistrictsByProvinceCodeResult(resp), nil
}

func (c *client) GetWardsByDistrictCode(ctx context.Context, input *GetWardsByDistrictCodeInput) (*GetWardsByDistrictCodeResult, error) {
	var resp *addressv1.GetWardsByDistrictCodeResponse
	err := c.grpcCall(ctx, c.timeout.GetWardsByDistrictCode, c.timeWait.GetWardsByDistrictCode, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetWardsByDistrictCode(grpcCtx, c.mapper.ToGetWardsByDistrictCodeRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetWardsByDistrictCodeResult(resp), nil
}

func (c *client) GetProviderLocationCode(ctx context.Context, input *GetProviderLocationCodeInput) (*GetProviderLocationCodeResult, error) {
	var resp *addressv1.GetProviderLocationCodeResponse
	err := c.grpcCall(ctx, c.timeout.GetProviderLocationCode, c.timeWait.GetProviderLocationCode, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetProviderLocationCode(grpcCtx, c.mapper.ToGetProviderLocationCodeRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetProviderLocationCodeResult(resp), nil
}

func (c *client) CreateAddress(ctx context.Context, input *CreateAddressInput) (*CreateAddressResult, error) {
	var resp *addressv1.CreateAddressResponse
	err := c.grpcCall(ctx, c.timeout.CreateAddress, c.timeWait.CreateAddress, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.CreateAddress(grpcCtx, c.mapper.ToCreateAddressRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetAddress() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCreateAddressResult(resp), nil
}

func (c *client) GetAddresses(ctx context.Context) (*GetAddressesResult, error) {
	var resp *addressv1.GetAddressesResponse
	err := c.grpcCall(ctx, c.timeout.GetAddresses, c.timeWait.GetAddresses, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetAddresses(grpcCtx, &emptypb.Empty{})
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetAddressesResult(resp), nil
}

func (c *client) GetAddressById(ctx context.Context, input *GetAddressByIdInput) (*GetAddressByIdResult, error) {
	var resp *addressv1.GetAddressByIdResponse
	err := c.grpcCall(ctx, c.timeout.GetAddressById, c.timeWait.GetAddressById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.GetAddressById(grpcCtx, c.mapper.ToGetAddressByIdRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetAddress() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToGetAddressByIdResult(resp), nil
}

func (c *client) UpdateAddress(ctx context.Context, input *UpdateAddressInput) (*UpdateAddressResult, error) {
	var resp *addressv1.UpdateAddressResponse
	err := c.grpcCall(ctx, c.timeout.UpdateAddress, c.timeWait.UpdateAddress, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.UpdateAddress(grpcCtx, c.mapper.ToUpdateAddressRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetAddress() == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToUpdateAddressResult(resp), nil
}

func (c *client) DeleteAddress(ctx context.Context, input *DeleteAddressInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteAddress, c.timeWait.DeleteAddress, func(grpcCtx context.Context) error {
		_, err := c.client.DeleteAddress(grpcCtx, c.mapper.ToDeleteAddressRequest(input))
		return err
	})
}

func (c *client) CalculateShippingFee(ctx context.Context, input *CalculateShippingFeeInput) (*CalculateShippingFeeResult, error) {
	var resp *addressv1.CalculateShippingFeeResponse
	err := c.grpcCall(ctx, c.timeout.CalculateShippingFee, c.timeWait.CalculateShippingFee, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.client.CalculateShippingFee(grpcCtx, c.mapper.ToCalculateShippingFeeRequest(input))
		return err
	})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, c.nilResponseError()
	}
	return c.mapper.ToCalculateShippingFeeResult(resp), nil
}

func (c *client) nilResponseError() error {
	return http.New().
		InternalServerError().
		WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").
		AsError()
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
			c.logger.Info(strings.Join([]string{"Lần gọi address-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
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
