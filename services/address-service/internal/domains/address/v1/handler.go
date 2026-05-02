package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1/dto"
	addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	AddressService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	addressv1.UnimplementedAddressServiceServer

	addressService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) addressv1.AddressServiceServer {
	return &handler{
		addressService: deps.AddressService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetAllProvinces(ctx context.Context, msg *emptypb.Empty) (*addressv1.GetAllProvincesResponse, error) {
	res, err := h.addressService.GetAllProvinces(ctx)
	return h.mapper.ToGetAllProvincesResponse(res), err
}

func (h *handler) GetDistrictsByProvinceCode(ctx context.Context, msg *addressv1.GetDistrictsByProvinceCodeRequest) (*addressv1.GetDistrictsByProvinceCodeResponse, error) {
	req := h.mapper.ToGetDistrictsByProvinceCodeRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	res, err := h.addressService.GetDistrictsByProvinceCode(ctx, h.mapper.ToGetDistrictsByProvinceCodeInput(req))
	return h.mapper.ToGetDistrictsByProvinceCodeResponse(res), err
}

func (h *handler) GetWardsByDistrictCode(ctx context.Context, msg *addressv1.GetWardsByDistrictCodeRequest) (*addressv1.GetWardsByDistrictCodeResponse, error) {
	req := h.mapper.ToGetWardsByDistrictCodeRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	res, err := h.addressService.GetWardsByDistrictCode(ctx, h.mapper.ToGetWardsByDistrictCodeInput(req))
	return h.mapper.ToGetWardsByDistrictCodeResponse(res), err
}

func (h *handler) GetProviderLocationCode(ctx context.Context, msg *addressv1.GetProviderLocationCodeRequest) (*addressv1.GetProviderLocationCodeResponse, error) {
	req := h.mapper.ToGetProviderLocationCodeRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	res, err := h.addressService.GetProviderLocationCode(ctx, h.mapper.ToGetProviderLocationCodeInput(req))
	return h.mapper.ToGetProviderLocationCodeResponse(res), err
}

func (h *handler) GetAddresses(ctx context.Context, msg *emptypb.Empty) (*addressv1.GetAddressesResponse, error) {
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.addressService.GetAddresses(ctx, md)
	return h.mapper.ToGetAddressesResponse(res), err
}

func (h *handler) GetAddressById(ctx context.Context, msg *addressv1.GetAddressByIdRequest) (*addressv1.GetAddressByIdResponse, error) {
	req := h.mapper.ToGetAddressByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.addressService.GetAddressById(ctx, h.mapper.ToGetAddressByIdInput(req), md)
	return h.mapper.ToGetAddressByIdResponse(res), err
}

func (h *handler) CreateAddress(ctx context.Context, msg *addressv1.CreateAddressRequest) (*addressv1.CreateAddressResponse, error) {
	req := h.mapper.ToCreateAddressRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.addressService.CreateAddress(ctx, h.mapper.ToCreateAddressInput(req), md)
	return h.mapper.ToCreateAddressResponse(res), err
}

func (h *handler) UpdateAddress(ctx context.Context, msg *addressv1.UpdateAddressRequest) (*addressv1.UpdateAddressResponse, error) {
	req := h.mapper.ToUpdateAddressRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.addressService.UpdateAddress(ctx, h.mapper.ToUpdateAddressInput(req), md)
	return h.mapper.ToUpdateAddressResponse(res), err
}

func (h *handler) DeleteAddress(ctx context.Context, msg *addressv1.DeleteAddressRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteAddressRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.addressService.DeleteAddress(ctx, h.mapper.ToDeleteAddressInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *handler) CalculateShippingFee(ctx context.Context, msg *addressv1.CalculateShippingFeeRequest) (*addressv1.CalculateShippingFeeResponse, error) {
	req := h.mapper.ToCalculateShippingFeeRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	res, err := h.addressService.CalculateShippingFee(ctx, h.mapper.ToCalculateShippingFeeInput(req))
	return h.mapper.ToCalculateShippingFeeResponse(res), err
}
