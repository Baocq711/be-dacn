package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/Baocq711/be-dacn/address-service/config"
	v2 "github.com/Baocq711/be-dacn/address-service/internal/clients/ghn/v2"
	"github.com/Baocq711/be-dacn/address-service/internal/platform/db"
	interceptorsV1 "github.com/Baocq711/be-dacn/address-service/internal/transport/grpc/interceptors/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

func newLogger(env *config.Env) (*logger.Logger, error) {
	return logger.New(logger.Config{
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
	})
}

func newGRPCServer(rootLog *logger.Logger, v *validation.Validation) *grpc.Server {
	s := grpc.NewServer(
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             10 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     5 * time.Minute,
			MaxConnectionAge:      30 * time.Minute,
			MaxConnectionAgeGrace: 10 * time.Second,
			Time:                  30 * time.Second,
			Timeout:               10 * time.Second,
		}),
		grpc.ChainUnaryInterceptor(
			interceptorsV1.GetAllInterceptors(interceptorsV1.InterceptorsDeps{
				Uni:    v.Translator,
				Logger: rootLog,
			})...,
		),
	)
	reflection.Register(s)
	return s
}

func newDBPool(ctx context.Context, rootLog *logger.Logger, env *config.Env) (*pgxpool.Pool, error) {
	return db.New(ctx, db.Config{
		Logger: rootLog.WithComponent("DatabaseConnection"),
		Env:    env,
	})
}

func newListener(env *config.Env) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprint(":", env.ServerPort))
}

func newGhnClient(env *config.Env) v2.Client {
	return v2.NewClient(v2.ClientDeps{
		Url:    env.GhnShippingFeeUrl,
		Token:  env.GhnToken,
		ShopId: env.GhnShopId,
	})
}
