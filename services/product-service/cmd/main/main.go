package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Baocq711/be-dacn/product-service/cmd/main/modules"
	"github.com/Baocq711/be-dacn/product-service/config"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	sharedRedis "github.com/Baocq711/be-dacn/shared/pkg/redis"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

const (
	serviceName = "ProductService"
	levelLogger = "debug"
)

func main() {
	env, err := config.NewEnv()
	if err != nil {
		slog.Error("Lỗi khi tải biến môi trường", logger.Attr("error", err))
		return
	}

	rootLog, err := newLogger(env)
	if err != nil {
		slog.Error("Lỗi khi khởi tạo logger", slog.String("error", err.Error()))
		return
	}
	defer rootLog.Close()

	log := rootLog.WithComponent("Main")
	log.Info("Starting Product Service...")

	lis, err := newListener(env)
	if err != nil {
		log.Error("Lỗi khi lắng nghe cổng", logger.Attr("port", env.ServerPort), logger.Attr("error", err))
		return
	}

	v := validation.New()
	validation.RegisterFieldTagName(v.Validator)
	s := newGRPCServer(rootLog, v)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := newDBPool(ctx, rootLog, env)
	if err != nil {
		log.Error("Lỗi khi kết nối cơ sở dữ liệu", logger.Attr("error", err))
		return
	}
	defer db.CloseDB(pool)

	cldClient, err := cloudinary.NewClient(cloudinary.Config{
		CloudName: env.CloudinaryCloudName,
		APIKey:    env.CloudinaryAPIKey,
		APISecret: env.CloudinaryAPISecret,
	})
	if err != nil {
		log.Error("Lỗi khi khởi tạo Cloudinary client", logger.Attr("error", err))
		return
	}

	redisClient, err := sharedRedis.NewClient(ctx, sharedRedis.Config{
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

	modules.RegisterAllServices(modules.RegisterAllServicesDeps{
		Server:       s,
		Pool:         pool,
		Validation:   v,
		Cloudinary:   cldClient,
		Redis:        redisClient,
		TryOnBaseUrl: env.TryOnBaseUrl,
	})

	log.Info("gRPC server started on port " + env.ServerPort)
	if err := s.Serve(lis); err != nil {
		log.Error("Lỗi khi chạy server", logger.Attr("error", err))
	}
}
