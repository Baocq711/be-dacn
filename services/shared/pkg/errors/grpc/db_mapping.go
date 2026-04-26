package grpc

import (
	"errors"

	dbErr "github.com/Baocq711/be-dacn/shared/pkg/errors/db"
)

// MapDBToGRPC maps technical DB errors to appropriate gRPC errors with logging.
// Business-semantic errors (ErrNotFound, ErrUniqueViolation, ErrForeignKeyViolation)
// are NOT mapped here — the service/repository layer should handle those explicitly.
func (e *Error) MapDBToGRPC(err error, logMsg string) error {
	if err == nil {
		return nil
	}

	base := e.WithErr(err).WithLoggerMessage(logMsg)

	switch {
	case errors.Is(err, dbErr.ErrTimeout):
		return base.DeadlineExceeded().WithPublicMessage("Yêu cầu đã hết thời gian chờ, vui lòng thử lại")
	case errors.Is(err, dbErr.ErrDeadlock), errors.Is(err, dbErr.ErrSerialization):
		return base.Aborted().WithPublicMessage("Yêu cầu bị gián đoạn, vui lòng thử lại")
	default:
		return base.Internal().WithPublicMessage("Lỗi máy chủ nội bộ")
	}
}
