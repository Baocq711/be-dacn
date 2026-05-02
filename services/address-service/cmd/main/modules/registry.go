package modules

import (
	"github.com/Baocq711/be-dacn/address-service/generated/sqlc"
	ghnV2 "github.com/Baocq711/be-dacn/address-service/internal/clients/ghn/v2"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	addressv1 "github.com/Baocq711/be-dacn/shared/pb/address/v1"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server     *grpc.Server
	Pool       *pgxpool.Pool
	Validation *validation.Validation
	GhnClient  ghnV2.Client
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	txManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpc := grpcError.New().WithComponent("Service")

	addressHandler := InitAddressModule(AddressModuleDeps{
		Querier:    querier,
		Tx:         txManager,
		Grpc:       grpc,
		Validation: deps.Validation,
		GhnClient:  deps.GhnClient,
	})

	addressv1.RegisterAddressServiceServer(deps.Server, addressHandler)
}
