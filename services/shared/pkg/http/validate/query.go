package validate

import (
	"fmt"

	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

func Query[T any](ctx *gin.Context, v *validation.Validation) (*T, error) {
	var req T
	if err := ctx.ShouldBindQuery(&req); err != nil {
		fmt.Printf("%+v\n", err)
		return nil, http.New().BadRequestError("Tham số truy vấn không hợp lệ")
	}

	if err := validateStruct(ctx, v, &req); err != nil {
		return nil, err
	}
	return &req, nil
}
