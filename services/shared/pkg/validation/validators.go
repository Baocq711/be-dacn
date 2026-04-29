package validation

import (
	"reflect"
	"strings"

	"github.com/Baocq711/be-dacn/shared/pkg/validation/functions"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/vi"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	vi_translations "github.com/go-playground/validator/v10/translations/vi"
)

func NewValidators() (*validator.Validate, *ut.UniversalTranslator) {
	v := validator.New()

	v.RegisterValidation("password_strong", functions.PasswordStrongValidator)
	v.RegisterValidation("uuidv7", functions.UuidV7Validator)
	v.RegisterValidation("slug", functions.SlugValidator)
	// v.RegisterValidation("search", searchValidator)

	vietnamese := vi.New()
	english := en.New()
	uni := ut.New(vietnamese, vietnamese, english)

	transVi, _ := uni.GetTranslator("vi")
	vi_translations.RegisterDefaultTranslations(v, transVi)

	transEn, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(v, transEn)

	return v, uni
}

func RegisterJsonTagName(v *validator.Validate) {
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

func RegisterFieldTagName(v *validator.Validate) {
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("field"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}
