package modules

import (
	addressV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/address/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type AddressModuleDeps struct {
	Address    string
	Logger     *logger.Logger
	Validation *validation.Validation
}

func addressTimeoutConfig() addressV1.ClientTimeoutConfig {
	return addressV1.ClientTimeoutConfig{
		GetAllProvinces:            defaultClientTimeout,
		GetDistrictsByProvinceCode: defaultClientTimeout,
		GetWardsByDistrictCode:     defaultClientTimeout,
		GetProviderLocationCode:    defaultClientTimeout,
		CreateAddress:              defaultClientTimeout,
		GetAddresses:               defaultClientTimeout,
		GetAddressById:             defaultClientTimeout,
		UpdateAddress:              defaultClientTimeout,
		DeleteAddress:              defaultClientTimeout,
		CalculateShippingFee:       defaultClientTimeout,
	}
}

func addressTimeWaitConfig() addressV1.ClientTimeWaitConfig {
	return addressV1.ClientTimeWaitConfig{
		GetAllProvinces:            defaultClientTimeWait,
		GetDistrictsByProvinceCode: defaultClientTimeWait,
		GetWardsByDistrictCode:     defaultClientTimeWait,
		GetProviderLocationCode:    defaultClientTimeWait,
		CreateAddress:              defaultClientTimeWait,
		GetAddresses:               defaultClientTimeWait,
		GetAddressById:             defaultClientTimeWait,
		UpdateAddress:              defaultClientTimeWait,
		DeleteAddress:              defaultClientTimeWait,
		CalculateShippingFee:       defaultClientTimeWait,
	}
}

func InitAddressModule(deps AddressModuleDeps) (addressV1.Handler, func()) {
	grpcConn, closeFunc := createProductConnection(deps.Address, deps.Logger)

	client := addressV1.NewClient(addressV1.ClientDeps{
		Cc:       grpcConn,
		Mapper:   &addressV1.ClientMapperImpl{},
		Timeout:  addressTimeoutConfig(),
		TimeWait: addressTimeWaitConfig(),
		Logger:   deps.Logger,
	})

	service := addressV1.NewService(addressV1.ServiceDeps{
		Client: client,
	})

	handler := addressV1.NewHandler(addressV1.HandlerDeps{
		Service:    service,
		Mapper:     &addressV1.HandlerMapperImpl{},
		Validation: deps.Validation,
	})

	return handler, closeFunc
}
