package validation

import (
	"github.com/Baocq711/be-dacn/shared/pkg/validation/functions"
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/mold/v4/modifiers"
)

func NewModifier() *mold.Transformer {
	m := modifiers.New()
	m.Register("uuid", functions.UuidV7Modifier)
	m.Register("time", functions.TimeModifier)

	return m
}
