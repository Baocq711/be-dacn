package functions

import (
	"context"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var getUuidv7Regex = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-7[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
})

func UuidV7Validator(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	return getUuidv7Regex().MatchString(val)
}

func UuidV7Modifier(_ context.Context, fl mold.FieldLevel) error {
	switch fl.Field().Kind() {
	case reflect.String:
		s := fl.Field().String()
		s = strings.TrimSpace(s)
		s = strings.ToLower(s)
		if s, err := uuid.Parse(s); err == nil {
			fl.Field().SetString(s.String())
		}
	}
	return nil
}
