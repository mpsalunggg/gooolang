package app

import "github.com/go-playground/validator/v10"

// validator.New punya parameter variadic (...Option). Wire akan mencari provider
// untuk []validator.Option, jadi dibungkus supaya tidak butuh parameter.
func NewValidator() *validator.Validate {
	return validator.New()
}
