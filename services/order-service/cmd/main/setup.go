package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/Baocq711/be-dacn/order-service/config"
	natsClient "github.com/Baocq711/be-dacn/order-service/internal/clients/nats"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	interceptorsV1 "github.com/Baocq711/be-dacn/order-service/internal/transport/grpc/interceptors/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

func newNatsLazyPublisher(env *config.Env, rootLog *logger.Logger) (*natsClient.LazyPublisher, error) {
	return natsClient.NewLazyPublisher(natsClient.Config{
		Url:           env.NatsUrl,
		Name:          env.NatsName,
		Username:      env.NatsUsername,
		Password:      env.NatsPassword,
		Timeout:       30 * time.Second,
		ReconnectWait: 10 * time.Second,
		MaxReconnects: -1,
		Logger:        rootLog.WithComponent("Nats"),
	})
}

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

func newGRPCClientConn(addr string) (*grpc.ClientConn, error) {
	configMap := map[string]any{
		"loadBalancingPolicy": "round_robin",
		"methodConfig": []map[string]any{
			{
				"name":         []map[string]string{{"service": ""}},
				"waitForReady": true,
				"retryPolicy": map[string]any{
					"maxAttempts":          5,
					"initialBackoff":       "0.1s",
					"maxBackoff":           "5s",
					"backoffMultiplier":    2.0,
					"retryableStatusCodes": []string{"UNAVAILABLE", "DEADLINE_EXCEEDED"},
				},
			},
		},
	}

	configBytes, err := json.Marshal(configMap)
	if err != nil {
		configBytes = []byte("{}")
	}

	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second,
			Timeout:             10 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultServiceConfig(string(configBytes)),
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			ctx = metadata.AttachOutgoingMetadata(ctx, nil)
			return invoker(ctx, method, req, reply, cc, opts...)
		}),
	)
}
