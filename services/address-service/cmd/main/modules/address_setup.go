package modules

import (
	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	ghnV2 "github.com/Baocq711/be-dacn/address-service/internal/clients/ghn/v2"
	addressV1 "github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1"
	addressDto "github.com/Baocq711/be-dacn/address-service/internal/domains/address/v1/dto"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type AddressModuleDeps struct {
	Querier    sqlc.Querier
	Tx         db.TxManager
	Grpc       *grpc.Error
	Validation *validation.Validation
	GhnClient  ghnV2.Client
}

func InitAddressModule(deps AddressModuleDeps) addressv1.AddressServiceServer {
	repositoryMapper := &addressDto.RepositoryMapperImpl{}
	repo := addressV1.NewRepository(deps.Querier, repositoryMapper)

	service := addressV1.NewService(addressV1.ServiceDeps{
		Repository:       repo,
		RepositoryMapper: repositoryMapper,
		Tx:               deps.Tx,
		Grpc:             deps.Grpc,
		GhnClient:        deps.GhnClient,
	})

	return addressV1.NewHandler(addressV1.HandlerDeps{
		AddressService: service,
		Validation:     deps.Validation,
		Mapper:         &addressDto.HandlerMapperImpl{},
	})
}
