package validation

import (
	"github.com/go-playground/mold/v4"
)

func NewModifier() *mold.Transformer {
	m := mold.New()

	return m
}
