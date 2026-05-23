package modules

import (
	"github.com/Baocq711/be-dacn/auth-service/config"
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/google"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/nats"
	authV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

type RegisterAllServicesDeps struct {
	Server     *grpc.Server
	Pool       *pgxpool.Pool
	Env        *config.Env
	Hasher     hasher.PasswordHasher
	Logger     *logger.Logger
	Publisher  nats.Publisher
	Token      token.Generator
	Validation *validation.Validation
	Redis      *redis.Client
}

func RegisterAllServices(deps RegisterAllServicesDeps) {
	querier := sqlc.New(deps.Pool)
	txManager := db.NewRepository(db.RepositoryDeps{Pool: deps.Pool})
	grpc := grpcError.New().WithComponent("Service")

	var refreshTokenCache *cache.RefreshTokenCache
	var rolePermissionCache *cache.RolePermissionCache
	if deps.Redis != nil {
		refreshTokenCache = cache.NewRefreshTokenCache(deps.Redis)
		rolePermissionCache = cache.NewRolePermissionCache(deps.Redis)
	}

	googleClient := google.NewClient(google.Config{
		ClientId:     deps.Env.GoogleOAuthClientId,
		ClientSecret: deps.Env.GoogleOAuthClientSecret,
		RedirectUrl:  deps.Env.GoogleOAuthRedirectUrl,
	})
	googleStateStore := authV1.NewGoogleStateStore(deps.Redis, deps.Env.OAuthStateTTL)

	cloudinaryClient, err := cloudinary.NewClient(cloudinary.Config{
		CloudName: deps.Env.CloudinaryCloudName,
		APIKey:    deps.Env.CloudinaryAPIKey,
		APISecret: deps.Env.CloudinaryAPISecret,
	})
	if err != nil {
		deps.Logger.Error("Lỗi tạo Cloudinary client", logger.Attr("error", err))
	}

	userModule := InitUserModule(UserModuleDeps{
		Querier:    querier,
		Grpc:       grpc,
		Validation: deps.Validation,
		Cloudinary: cloudinaryClient,
		Tx:         txManager,
		Hasher:     deps.Hasher,
	})

	authHandler := InitAuthModule(AuthModuleDeps{
		Querier:        querier,
		UserRepository: userModule.Repository,
		Cache:          refreshTokenCache,
		GoogleClient:   googleClient,
		GoogleState:    googleStateStore,
		Env:            deps.Env,
		Grpc:           grpc,
		Hasher:         deps.Hasher,
		Logger:         deps.Logger.WithComponent("AuthService"),
		Publisher:      deps.Publisher,
		Token:          deps.Token,
		Tx:             txManager,
		Validation:     deps.Validation,
	})

	wishlistHandler := InitWishlistModule(WishlistModuleDeps{
		Querier:    querier,
		Grpc:       grpc,
		Validation: deps.Validation,
	})

	loyaltyModule := InitLoyaltyModule(LoyaltyModuleDeps{
		Querier:    querier,
		Grpc:       grpc,
		Validation: deps.Validation,
	})

	roleModule := InitRoleModule(RoleModuleDeps{
		Querier:    querier,
		Tx:         txManager,
		Grpc:       grpc,
		Validation: deps.Validation,
		Cache:      rolePermissionCache,
		Logger:     deps.Logger,
	})

	permissionModule := InitPermissionModule(PermissionModuleDeps{
		Querier:    querier,
		Grpc:       grpc,
		Validation: deps.Validation,
		Cache:      rolePermissionCache,
		Logger:     deps.Logger,
	})

	authv1.RegisterAuthServiceServer(deps.Server, authHandler)
	authv1.RegisterUserServiceServer(deps.Server, userModule.Handler)
	authv1.RegisterUserManagementServiceServer(deps.Server, userModule.ManagementHandler)
	authv1.RegisterWishlistServiceServer(deps.Server, wishlistHandler)
	authv1.RegisterLoyaltyServiceServer(deps.Server, loyaltyModule.Handler)
	authv1.RegisterLoyaltyManagementServiceServer(deps.Server, loyaltyModule.ManagementHandler)
	authv1.RegisterRoleManagementServiceServer(deps.Server, roleModule.ManagementHandler)
	authv1.RegisterRoleInternalServiceServer(deps.Server, roleModule.InternalHandler)
	authv1.RegisterPermissionManagementServiceServer(deps.Server, permissionModule.ManagementHandler)
	authv1.RegisterPermissionInternalServiceServer(deps.Server, permissionModule.InternalHandler)
}
