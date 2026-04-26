package validation

import (
	"context"

	"github.com/go-playground/mold/v4"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type Validation struct {
	Validator  *validator.Validate
	Modifier   *mold.Transformer
	Translator *ut.UniversalTranslator
}

func New() *Validation {
	Validator, Translator := NewValidators()
	Modifier := NewModifier()
	return &Validation{
		Validator:  Validator,
		Modifier:   Modifier,
		Translator: Translator,
	}
}

func (v *Validation) Parse(ctx context.Context, dto any) error {
	if err := v.Modifier.Struct(ctx, dto); err != nil {
		return err
	}
	if err := v.Validator.Struct(dto); err != nil {
		return err
	}
	return nil
}
