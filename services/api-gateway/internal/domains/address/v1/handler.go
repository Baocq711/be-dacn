package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetAllProvinces(*gin.Context)
	GetDistrictsByProvinceCode(*gin.Context)
	GetWardsByDistrictCode(*gin.Context)
	GetProviderLocationCode(*gin.Context)
	CreateAddress(*gin.Context)
	GetAddresses(*gin.Context)
	GetAddressById(*gin.Context)
	UpdateAddress(*gin.Context)
	DeleteAddress(*gin.Context)
	CalculateShippingFee(*gin.Context)
}

type handler struct {
	service    Service
	mapper     HandlerMapper
	validation *validation.Validation
}

type HandlerDeps struct {
	Service    Service
	Mapper     HandlerMapper
	Validation *validation.Validation
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{service: deps.Service, mapper: deps.Mapper, validation: deps.Validation}
}

func (h *handler) GetAllProvinces(c *gin.Context) {
	res, err := h.service.GetAllProvinces(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetAllProvincesResponse(res))
}

func (h *handler) GetDistrictsByProvinceCode(c *gin.Context) {
	uri, err := validate.URI[GetDistrictsByProvinceCodeUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetDistrictsByProvinceCodeRequest{Uri: *uri}
	res, err := h.service.GetDistrictsByProvinceCode(c.Request.Context(), h.mapper.ToGetDistrictsByProvinceCodeInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetDistrictsByProvinceCodeResponse(res))
}

func (h *handler) GetWardsByDistrictCode(c *gin.Context) {
	uri, err := validate.URI[GetWardsByDistrictCodeUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetWardsByDistrictCodeRequest{Uri: *uri}
	res, err := h.service.GetWardsByDistrictCode(c.Request.Context(), h.mapper.ToGetWardsByDistrictCodeInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetWardsByDistrictCodeResponse(res))
}

func (h *handler) GetProviderLocationCode(c *gin.Context) {
	uri, err := validate.URI[GetProviderLocationCodeUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetProviderLocationCodeRequest{Uri: *uri}
	res, err := h.service.GetProviderLocationCode(c.Request.Context(), h.mapper.ToGetProviderLocationCodeInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetProviderLocationCodeResponse(res))
}

func (h *handler) CreateAddress(c *gin.Context) {
	body, err := validate.JSON[CreateAddressBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateAddressRequest{Body: *body}
	res, err := h.service.CreateAddress(c.Request.Context(), h.mapper.ToCreateAddressInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreateAddressResponse(res))
}

func (h *handler) GetAddresses(c *gin.Context) {
	res, err := h.service.GetAddresses(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetAddressesResponse(res))
}

func (h *handler) GetAddressById(c *gin.Context) {
	uri, err := validate.URI[GetAddressByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetAddressByIdRequest{Uri: *uri}
	res, err := h.service.GetAddressById(c.Request.Context(), h.mapper.ToGetAddressByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetAddressByIdResponse(res))
}

func (h *handler) UpdateAddress(c *gin.Context) {
	uri, err := validate.URI[UpdateAddressUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdateAddressBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdateAddressRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdateAddress(c.Request.Context(), h.mapper.ToUpdateAddressInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdateAddressResponse(res))
}

func (h *handler) DeleteAddress(c *gin.Context) {
	uri, err := validate.URI[DeleteAddressUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &DeleteAddressRequest{Uri: *uri}
	if err := h.service.DeleteAddress(c.Request.Context(), h.mapper.ToDeleteAddressInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) CalculateShippingFee(c *gin.Context) {
	body, err := validate.JSON[CalculateShippingFeeBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CalculateShippingFeeRequest{Body: *body}
	res, err := h.service.CalculateShippingFee(c.Request.Context(), h.mapper.ToCalculateShippingFeeInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToCalculateShippingFeeResponse(res))
}
