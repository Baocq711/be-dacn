package modules

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// createConnection tạo một gRPC connection mới với auto-reconnect
func createConnection(addr string) (*grpc.ClientConn, error) {
	kaParams := keepalive.ClientParameters{
		Time:                30 * time.Second,
		Timeout:             10 * time.Second,
		PermitWithoutStream: true,
	}

	configMap := map[string]any{
		"loadBalancingPolicy": "round_robin",
		"methodConfig": []map[string]interface{}{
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

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(kaParams),
		grpc.WithDefaultServiceConfig(string(configBytes)),
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			ctx = metadata.AttachOutgoingMetadata(ctx, nil)
			return invoker(ctx, method, req, reply, cc, opts...)
		}),
	}

	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func closeConnection(conn *grpc.ClientConn, l *logger.Logger) {
	if err := conn.Close(); err != nil {
		l.Error("Lỗi đóng kết nối gRPC", logger.Attr("error", err))
	}
}

