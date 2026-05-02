package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Baocq711/be-dacn/address-service/cmd/main/modules"
	"github.com/Baocq711/be-dacn/address-service/config"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

const (
	serviceName = "AddressService"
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
	log.Info("Starting Address Service...")

	lis, err := newListener(env)
	if err != nil {
		log.Error("Lỗi khi lắng nghe cổng", logger.Attr("port", env.ServerPort), logger.Attr("error", err))
		return
	}

	ghnClient := newGhnClient(env)
	log.Info("Khởi tạo thành công GHN client")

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

	modules.RegisterAllServices(modules.RegisterAllServicesDeps{
		Server:     s,
		Pool:       pool,
		Validation: v,
		GhnClient:  ghnClient,
	})

	log.Info("gRPC server started on port " + env.ServerPort)
	if err := s.Serve(lis); err != nil {
		log.Error("Lỗi khi chạy server", logger.Attr("error", err))
	}
}
