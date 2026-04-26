package converter

import (
	"net/http"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GRPCErrorToHTTP(err error) (int, string, map[string][]string) {
	st, ok := status.FromError(err)
	if !ok {
		return http.StatusInternalServerError, "Internal Server Error", nil
	}

	var httpStatus int
	var msg string = st.Message()

	switch st.Code() {
	case codes.OK:
		httpStatus = http.StatusOK
	case codes.Canceled:
		httpStatus = 499
	case codes.Unknown:
		httpStatus = http.StatusInternalServerError
	case codes.InvalidArgument:
		httpStatus = http.StatusBadRequest
	case codes.DeadlineExceeded:
		httpStatus = http.StatusGatewayTimeout
	case codes.NotFound:
		httpStatus = http.StatusNotFound
	case codes.AlreadyExists:
		httpStatus = http.StatusConflict
	case codes.PermissionDenied:
		httpStatus = http.StatusForbidden
	case codes.ResourceExhausted:
		httpStatus = http.StatusTooManyRequests
	case codes.FailedPrecondition:
		httpStatus = http.StatusBadRequest
	case codes.Aborted:
		httpStatus = http.StatusConflict
	case codes.OutOfRange:
		httpStatus = http.StatusBadRequest
	case codes.Unimplemented:
		httpStatus = http.StatusNotImplemented
	case codes.Internal:
		httpStatus = http.StatusInternalServerError
	case codes.Unavailable:
		httpStatus = http.StatusServiceUnavailable
	case codes.DataLoss:
		httpStatus = http.StatusInternalServerError
	case codes.Unauthenticated:
		httpStatus = http.StatusUnauthorized
	default:
		httpStatus = http.StatusInternalServerError
	}

	errorMessages := make(map[string][]string)
	for _, detail := range st.Details() {
		switch t := detail.(type) {
		case *errdetails.BadRequest:
			for _, violation := range t.GetFieldViolations() {
				if errorMessages == nil {
					errorMessages = make(map[string][]string)
				}
				errorMessages[violation.GetField()] = append(errorMessages[violation.GetField()], violation.GetDescription())
			}
		}
	}

	return httpStatus, msg, errorMessages
}
