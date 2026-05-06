package validation

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/mold/v4/modifiers"
)

func NewModifier() *mold.Transformer {
	m := modifiers.New()

	return m
}
