package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/config"
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/google"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/nats"
	authV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1"
	authDto "github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/dto"
	userV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type AuthModuleDeps struct {
	Querier        sqlc.Querier
	UserRepository userV1.Repository
	Cache          *cache.RefreshTokenCache
	GoogleClient   *google.Client
	GoogleState    *authV1.GoogleStateStore
	Env            *config.Env
	Grpc           *grpc.Error
	Hasher         hasher.PasswordHasher
	Logger         *logger.Logger
	Publisher      nats.Publisher
	Token          token.Generator
	Tx             db.TxManager
	Validation     *validation.Validation
}

func InitAuthModule(deps AuthModuleDeps) authv1.AuthServiceServer {
	repository := authV1.NewRepository(deps.Querier)

	service := authV1.NewService(authV1.ServiceDeps{
		UserRepository: deps.UserRepository,
		Repository:     repository,
		Cache:          deps.Cache,
		GoogleClient:   deps.GoogleClient,
		GoogleState:    deps.GoogleState,
		Env:            deps.Env,
		Grpc:           deps.Grpc,
		Hasher:         deps.Hasher,
		Logger:         deps.Logger,
		Publisher:      deps.Publisher,
		Token:          deps.Token,
		Tx:             deps.Tx,
	})

	return authV1.NewHandler(authV1.HandlerDeps{
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &authDto.HandlerMapperImpl{},
	})
}
