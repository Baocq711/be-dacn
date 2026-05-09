package functions

import (
	"context"
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/mold/v4"
)

func TimeModifier(_ context.Context, fl mold.FieldLevel) error {
	params := strings.Split(fl.Param(), " ")
	if len(params) >= 2 {
		return nil
	}
	switch fl.Field().Kind() {
	case reflect.String:
		s := fl.Field().String()
		layout := time.RFC3339
		if len(params) == 1 {
			layout = params[0]
		}
		t, err := time.Parse(layout, s)
		if err != nil {
			return nil
		}
		fl.Field().SetString(t.Format(time.RFC3339))
	}
	return nil
}
