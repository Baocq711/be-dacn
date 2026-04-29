package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Baocq711/be-dacn/auth-service/cmd/main/modules"
	"github.com/Baocq711/be-dacn/auth-service/config"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/redis/go-redis/v9"
)

const (
	serviceName = "AuthService"
	levelLogger = "debug"
)

func main() {
	rootLog, err := newLogger()
	if err != nil {
		slog.Error("Lỗi khi khởi tạo logger", slog.String("error", err.Error()))
		return
	}
	defer rootLog.Close()

	log := rootLog.WithComponent("Main")
	log.Info("Starting Auth Service...")

	env, err := config.NewEnv()
	if err != nil {
		log.Error("Lỗi khi tải biến môi trường", logger.Attr("error", err))
		return
	}

	token, err := newTokenMaker(env)
	if err != nil {
		log.Error("Lỗi khi khởi tạo paseto", logger.Attr("error", err))
		return
	}

	hasher, err := newHasher()
	if err != nil {
		log.Error("Lỗi khi khởi tạo hasher", logger.Attr("error", err))
		return
	}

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

	natsPublisher, err := newLazyNATSPublisher(env, rootLog)
	if err != nil {
		log.Error("Lỗi khi khởi tạo NATS publisher", logger.Attr("error", err))
		return
	}
	defer natsPublisher.Close()

	// Redis is intentionally disabled for local runs without Redis.
	// redisClient, err := redis.NewClient(ctx, redis.Config{
	// 	Host:     env.RedisHost,
	// 	Port:     env.RedisPort,
	// 	Password: env.RedisPassword,
	// 	DB:       env.RedisDB,
	// })
	// if err != nil {
	// 	log.Error("Lỗi khi kết nối Redis", logger.Attr("error", err))
	// 	return
	// }
	// defer redisClient.Close()
	// log.Info("Redis connected")
	var redisClient = (*redis.Client)(nil)

	modules.RegisterAllServices(modules.RegisterAllServicesDeps{
		Server:     s,
		Pool:       pool,
		Env:        env,
		Hasher:     hasher,
		Logger:     rootLog,
		Publisher:  natsPublisher,
		Token:      token,
		Validation: v,
		Redis:      redisClient,
	})

	log.Info("gRPC server started on port " + env.ServerPort)
	if err := s.Serve(lis); err != nil {
		log.Error("Lỗi khi chạy server", logger.Attr("error", err))
	}
}
