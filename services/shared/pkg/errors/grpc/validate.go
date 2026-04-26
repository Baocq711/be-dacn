package grpc

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

func translateValidationError(fe validator.FieldError, trans ut.Translator) string {
	if trans != nil {
		return fe.Translate(trans)
	} else {
		return fe.Error()
	}
}

func HandleValidateErrors(ctx context.Context, err error) error {
	var grpcErr *Error = New()
	trans := metadata.GetTranslatorFromContext(ctx)
	if ve, ok := errors.AsType[validator.ValidationErrors](err); ok {
		for _, fe := range ve {
			grpcErr = grpcErr.WithFieldViolation(
				fe.Field(),
				translateValidationError(fe, trans),
			)
		}
		return grpcErr.WithPublicMessages("Validation failed").InvalidArgument()
	}
	return New().WithErr(err).Internal()
}
