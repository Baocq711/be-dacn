package functions

import (
	"regexp"
	"sync"

	"github.com/go-playground/validator/v10"
)

var getslugRegex = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[a-z0-9\-\.]+$`)
})

func SlugValidator(fl validator.FieldLevel) bool {
	slug := fl.Field().String()
	if slug == "" {
		return true
	}

	return getslugRegex().MatchString(slug)
}
