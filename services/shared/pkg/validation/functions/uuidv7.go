package functions

import (
	"regexp"
	"sync"

	"github.com/go-playground/validator/v10"
)

var getUuidv7Regex = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-7[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
})

func UuidV7Validator(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	return getUuidv7Regex().MatchString(val)
}
