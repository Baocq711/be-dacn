package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Baocq711/be-dacn/order-service/cmd/main/modules"
	"github.com/Baocq711/be-dacn/order-service/config"
	"github.com/Baocq711/be-dacn/order-service/internal/jobs/reconciliation"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

const (
	serviceName = "OrderService"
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
	log.Info("Starting Order Service...")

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

	productConn, err := newGRPCClientConn(env.ProductServiceAddr)
	if err != nil {
		log.Error("Lỗi khi kết nối product-service", logger.Attr("error", err))
		return
	}
	defer productConn.Close()

	cartConn, err := newGRPCClientConn(env.CartServiceAddr)
	if err != nil {
		log.Error("Lỗi khi kết nối cart-service", logger.Attr("error", err))
		return
	}
	defer cartConn.Close()

	authConn, err := newGRPCClientConn(env.AuthServiceAddr)
	if err != nil {
		log.Error("Lỗi khi kết nối auth-service", logger.Attr("error", err))
		return
	}
	defer authConn.Close()

	natsPub, err := newNatsLazyPublisher(env, rootLog)
	if err != nil {
		log.Error("Lỗi khi khởi tạo NATS lazy publisher", logger.Attr("error", err))
		return
	}
	defer natsPub.Close()

	orderService := modules.RegisterAllServices(modules.RegisterAllServicesDeps{
		Server:        s,
		Pool:          pool,
		ProductConn:   productConn,
		CartConn:      cartConn,
		AuthConn:      authConn,
		Validation:    v,
		Env:           env,
		NatsPublisher: natsPub,
		Logger:        rootLog,
	})

	// Background reconciliation worker — closes payment/order desync gaps.
	// Run with a cancellable context so SIGINT/SIGTERM stops it cleanly.
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	reconciler := reconciliation.NewReconciler(orderService, rootLog)
	go reconciler.Run(workerCtx, 5*time.Minute)

	// Listen for OS signals to gracefully stop the gRPC server + workers.
	stopSignal := make(chan os.Signal, 1)
	signal.Notify(stopSignal, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-stopSignal
		log.Info("Received signal, shutting down", logger.Attr("signal", sig.String()))
		stopWorkers()
		s.GracefulStop()
	}()

	log.Info("gRPC server started on port " + env.ServerPort)
	if err := s.Serve(lis); err != nil {
		log.Error("Lỗi khi chạy server", logger.Attr("error", err))
	}
}
