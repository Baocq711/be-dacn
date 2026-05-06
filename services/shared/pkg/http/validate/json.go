package validate

import (
	"errors"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	fieldError validator.FieldError
	translator ut.UniversalTranslator
	Language   string
}

func (e *ValidationError) Error() string {
	trans, _ := e.translator.GetTranslator(e.Language)
	return e.fieldError.Translate(trans)
}

func JSON[T any](ctx *gin.Context, v *validation.Validation) (*T, error) {
	if v == nil {
		v = &validation.Validation{}
	}
	if v.Validator == nil {
		v.Validator, v.Translator = validation.NewValidators()
	}
	if v.Modifier == nil {
		v.Modifier = validation.NewModifier()
	}

	var json T
	err := ctx.ShouldBindJSON(&json)
	if err != nil {
		return nil, http.New().BadRequestError("Lỗi định dạng JSON")
	}

	if err := validateStruct(ctx, v, &json); err != nil {
		return nil, err
	}
	return &json, nil
}

func validateStruct[T any](ctx *gin.Context, v *validation.Validation, data *T) error {
	if v == nil {
		v = &validation.Validation{}
	}
	if v.Validator == nil {
		v.Validator, v.Translator = validation.NewValidators()
	}
	if v.Modifier == nil {
		v.Modifier = validation.NewModifier()
	}

	err := v.Modifier.Struct(ctx, data)
	if err != nil {
		return http.New().InternalServerError("Lỗi khi xử lý dữ liệu").WithErr(err)
	}

	err = v.Validator.Struct(data)
	if err != nil {
		if ve, ok := errors.AsType[validator.ValidationErrors](err); ok {
			acceptLang := ctx.GetHeader("Accept-Language")
			if acceptLang == "" {
				acceptLang = "vi"
			}
			trans, _ := v.Translator.GetTranslator(acceptLang)

			var details http.ErrorDetail = http.ErrorDetail{
				Field: make(map[string][]string),
			}
			for _, fe := range ve {
				translated := fe.Translate(trans)
				details.Field[fe.Field()] = append(details.Field[fe.Field()], translated)
			}
			return http.New().BadRequestError("Validation Error").WithDetails(details)
		}
		return http.New().BadRequestError(err.Error())
	}
	return nil
}
