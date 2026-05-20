package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/cmd/main/modules"
	"github.com/Baocq711/be-dacn/api-gateway/config"
	natsClient "github.com/Baocq711/be-dacn/api-gateway/internal/clients/nats"
	notificationV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/notification/v1"
	"github.com/Baocq711/be-dacn/api-gateway/internal/middlewares"
	routes "github.com/Baocq711/be-dacn/api-gateway/internal/server"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	sharedRedis "github.com/Baocq711/be-dacn/shared/pkg/redis"
	"github.com/Baocq711/be-dacn/shared/pkg/token/paseto"
	v "github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

const (
	serviceName = "ApiGateway"
	levelLogger = "debug"
)

func main() {
	env, err := config.NewEnv()
	if err != nil {
		slog.Error("Lỗi khi tải biến môi trường", logger.Attr("error", err))
		return
	}

	loggerCfg := logger.Config{
		ServiceName: serviceName,
		Env:         logger.EnvDevelopment,
		Level:       levelLogger,
		Console: logger.ConsoleConfig{
			Enabled:     env.LoggerToConsole,
			Pretty:      true,
			EnableColor: env.LoggerColor,
		},
		File: logger.FileConfig{
			Enabled:          env.LoggerToFile,
			Dir:              "./logs",
			MaxSizeMB:        100,
			MaxAgeDays:       7,
			SplitByLevel:     true,
			CompressOldFiles: false,
		},
	}
	rootLog, err := logger.New(loggerCfg)
	if err != nil {
		slog.Error("Lỗi khi khởi tạo logger", slog.String("error", err.Error()))
		return
	}
	defer rootLog.Close()

	log := rootLog.WithComponent("Main")
	log.Info("Biến môi trường đã được tải thành công")
	log.Info("Starting API Gateway...")

	pasetoConfig := paseto.VerifierConfig{
		Issuer:       env.TokenIssuer,
		PublicKeyHex: env.PublicKeyHex,
	}
	tokenVerifier, err := paseto.NewVerifier(pasetoConfig)
	if err != nil {
		log.Error("Lỗi khi khởi tạo token maker", logger.Attr("error", err))
		return
	}
	log.Info("Token maker đã được khởi tạo thành công")

	validation := v.New()
	v.RegisterJsonTagName(validation.Validator)

	redisClient, err := sharedRedis.NewClient(context.Background(), sharedRedis.Config{
		Host:     env.RedisHost,
		Port:     env.RedisPort,
		Password: env.RedisPassword,
		DB:       env.RedisDB,
	})
	if err != nil {
		log.Error("Lỗi khi kết nối Redis", logger.Attr("error", err))
		return
	}
	defer redisClient.Close()
	log.Info("Redis connected")

	natsConn, err := natsClient.New(natsClient.Config{
		Url:           env.NatsUrl,
		Name:          env.NatsName,
		Username:      env.NatsUsername,
		Password:      env.NatsPassword,
		Timeout:       30 * time.Second,
		ReconnectWait: 10 * time.Second,
		MaxReconnects: -1,
		Logger:        rootLog.WithComponent("Nats"),
	})
	if err != nil {
		log.Error("Lỗi khi kết nối NATS", logger.Attr("error", err))
		return
	}
	defer natsConn.Close()
	log.Info("NATS connected")

	notifStore := notificationV1.NewStore(redisClient)
	notifHub := notificationV1.NewHub(rootLog.WithComponent("NotificationHub"))
	notifSubscriber := notificationV1.NewSubscriber(natsConn.JetStream(), notifStore, notifHub, rootLog.WithComponent("NotificationSubscriber"))
	if err := notifSubscriber.Start(context.Background()); err != nil {
		log.Error("Lỗi khởi tạo notification subscriber", logger.Attr("error", err))
		return
	}
	notificationHandler := notificationV1.NewHandler(notificationV1.HandlerDeps{
		Store:  notifStore,
		Hub:    notifHub,
		Logger: rootLog.WithComponent("NotificationHandler"),
	})

	authModuleDeps := modules.AuthModuleDeps{
		Address:    env.AuthServiceAddr,
		Env:        env,
		Logger:     rootLog.WithComponent("AuthModule"),
		Validation: validation,
	}
	authHandler, closeAuthModule := modules.InitAuthModule(authModuleDeps)
	defer closeAuthModule()

	userModuleDeps := modules.UserModuleDeps{
		Address:    env.AuthServiceAddr,
		Logger:     rootLog.WithComponent("UserModule"),
		Validation: validation,
	}
	userHandler, closeUserModule := modules.InitUserModule(userModuleDeps)
	defer closeUserModule()

	wishlistModuleDeps := modules.WishlistModuleDeps{
		Address:    env.AuthServiceAddr,
		Logger:     rootLog.WithComponent("WishlistModule"),
		Validation: validation,
	}
	wishlistHandler, closeWishlistModule := modules.InitWishlistModule(wishlistModuleDeps)
	defer closeWishlistModule()

	roleModuleDeps := modules.RoleModuleDeps{
		Address:    env.AuthServiceAddr,
		Logger:     rootLog.WithComponent("RoleModule"),
		Validation: validation,
	}
	roleHandler, closeRoleModule := modules.InitRoleModule(roleModuleDeps)
	defer closeRoleModule()

	permissionModuleDeps := modules.PermissionModuleDeps{
		Address:    env.AuthServiceAddr,
		Logger:     rootLog.WithComponent("PermissionModule"),
		Validation: validation,
	}
	permissionHandler, closePermissionModule := modules.InitPermissionModule(permissionModuleDeps)
	defer closePermissionModule()

	addressModuleDeps := modules.AddressModuleDeps{
		Address:    env.AddressServiceAddr,
		Logger:     rootLog.WithComponent("AddressModule"),
		Validation: validation,
	}
	addressHandler, closeAddressModule := modules.InitAddressModule(addressModuleDeps)
	defer closeAddressModule()

	cartModuleDeps := modules.CartModuleDeps{
		Address:    env.CartServiceAddr,
		Logger:     rootLog.WithComponent("CartModule"),
		Validation: validation,
	}
	cartHandler, closeCartModule := modules.InitCartModule(cartModuleDeps)
	defer closeCartModule()

	productModuleDeps := modules.ProductModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("ProductModule"),
		Validation: validation,
	}
	productHandler, closeProductModule := modules.InitProductModule(productModuleDeps)
	defer closeProductModule()

	categoryModuleDeps := modules.CategoryModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("CategoryModule"),
		Validation: validation,
	}
	categoryHandler, closeCategoryModule := modules.InitCategoryModule(categoryModuleDeps)
	defer closeCategoryModule()

	variantModuleDeps := modules.VariantModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("VariantModule"),
		Validation: validation,
	}
	variantHandler, closeVariantModule := modules.InitVariantModule(variantModuleDeps)
	defer closeVariantModule()

	reviewModuleDeps := modules.ReviewModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("ReviewModule"),
		Validation: validation,
	}
	reviewHandler, closeReviewModule := modules.InitReviewModule(reviewModuleDeps)
	defer closeReviewModule()

	tagModuleDeps := modules.TagModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("TagModule"),
		Validation: validation,
	}
	tagHandler, closeTagModule := modules.InitTagModule(tagModuleDeps)
	defer closeTagModule()

	orderModuleDeps := modules.OrderModuleDeps{
		Address:    env.OrderServiceAddr,
		Logger:     rootLog.WithComponent("OrderModule"),
		Validation: validation,
	}
	orderHandler, closeOrderModule := modules.InitOrderModule(orderModuleDeps)
	defer closeOrderModule()

	paymentModuleDeps := modules.PaymentModuleDeps{
		Address:           env.OrderServiceAddr,
		Logger:            rootLog.WithComponent("PaymentModule"),
		Validation:        validation,
		FrontendReturnUrl: env.VnpayFrontendReturnUrl,
	}
	paymentHandler, closePaymentModule := modules.InitPaymentModule(paymentModuleDeps)
	defer closePaymentModule()

	shipmentModuleDeps := modules.ShipmentModuleDeps{
		Address:    env.OrderServiceAddr,
		Logger:     rootLog.WithComponent("ShipmentModule"),
		Validation: validation,
	}
	shipmentHandler, closeShipmentModule := modules.InitShipmentModule(shipmentModuleDeps)
	defer closeShipmentModule()

	imageModuleDeps := modules.ImageModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("ImageModule"),
		Validation: validation,
	}
	imageHandler, closeImageModule := modules.InitImageModule(imageModuleDeps)
	defer closeImageModule()

	inventoryModuleDeps := modules.InventoryModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("InventoryModule"),
		Validation: validation,
	}
	inventoryHandler, closeInventoryModule := modules.InitInventoryModule(inventoryModuleDeps)
	defer closeInventoryModule()

	promotionModuleDeps := modules.PromotionModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("PromotionModule"),
		Validation: validation,
	}
	promotionHandler, closePromotionModule := modules.InitPromotionModule(promotionModuleDeps)
	defer closePromotionModule()

	flashSaleModuleDeps := modules.FlashSaleModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("FlashSaleModule"),
		Validation: validation,
	}
	flashSaleHandler, closeFlashSaleModule := modules.InitFlashSaleModule(flashSaleModuleDeps)
	defer closeFlashSaleModule()

	bulkDiscountModuleDeps := modules.BulkDiscountModuleDeps{
		Address:    env.ProductServiceAddr,
		Logger:     rootLog.WithComponent("BulkDiscountModule"),
		Validation: validation,
	}
	bulkDiscountHandler, closeBulkDiscountModule := modules.InitBulkDiscountModule(bulkDiscountModuleDeps)
	defer closeBulkDiscountModule()

	loyaltyModuleDeps := modules.LoyaltyModuleDeps{
		Address:    env.AuthServiceAddr,
		Logger:     rootLog.WithComponent("LoyaltyModule"),
		Validation: validation,
	}
	loyaltyHandler, closeLoyaltyModule := modules.InitLoyaltyModule(loyaltyModuleDeps)
	defer closeLoyaltyModule()

	returnModuleDeps := modules.ReturnModuleDeps{
		Address:    env.OrderServiceAddr,
		Logger:     rootLog.WithComponent("ReturnModule"),
		Validation: validation,
	}
	returnHandler, closeReturnModule := modules.InitReturnModule(returnModuleDeps)
	defer closeReturnModule()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	log.Info("Gin framework initialized")

	middlewaresDeps := middlewares.Dependencies{
		Token:              tokenVerifier,
		Redis:              redisClient,
		AuthServiceAddress: env.AuthServiceAddr,
	}
	middlewaresMap := middlewares.SetupMiddlewares(r, rootLog, middlewaresDeps)

	registerAllRoutesDeps := routes.RegisterAllRoutesDeps{
		Logger:                  rootLog,
		Router:                  r,
		AuthMiddleware:          middlewaresMap[middlewares.AuthenticationMiddleware],
		AuthorizationMiddleware: middlewaresMap[middlewares.AuthorizationMiddleware],
		AuthHandler:             authHandler,
		UserHandler:             userHandler,
		WishlistHandler:         wishlistHandler,
		RoleHandler:             roleHandler,
		PermissionHandler:       permissionHandler,
		AddressHandler:          addressHandler,
		CartHandler:             cartHandler,
		ProductHandler:          productHandler,
		CategoryHandler:         categoryHandler,
		VariantHandler:          variantHandler,
		ReviewHandler:           reviewHandler,
		TagHandler:              tagHandler,
		OrderHandler:            orderHandler.Handler,
		PaymentHandler:          paymentHandler.Handler,
		ShipmentHandler:         shipmentHandler.Handler,
		ImageHandler:            imageHandler,
		InventoryHandler:        inventoryHandler.Handler,
		PromotionHandler:        promotionHandler,
		FlashSaleHandler:        flashSaleHandler,
		BulkDiscountHandler:     bulkDiscountHandler,
		LoyaltyHandler:          loyaltyHandler.Handler,

		OrderManagementHandler:     orderHandler.ManagementHandler,
		PaymentManagementHandler:   paymentHandler.ManagementHandler,
		PaymentInternalHandler:     paymentHandler.InternalHandler,
		ShipmentManagementHandler:  shipmentHandler.ManagementHandler,
		InventoryManagementHandler: inventoryHandler.ManagementHandler,
		LoyaltyManagementHandler:   loyaltyHandler.ManagementHandler,

		ReturnHandler:           returnHandler.Handler,
		ReturnManagementHandler: returnHandler.ManagementHandler,

		NotificationHandler: notificationHandler,
	}

	routes.RegisterAllRoutes(registerAllRoutesDeps)

	log.Info("Server starting on port " + env.ServerPort)
	if err := r.Run(":" + env.ServerPort); err != nil {
		log.Error("Lỗi khi khởi động server", logger.Attr("error", err))
	}
}
