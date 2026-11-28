package pkg

import (
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func FormatValidationErrors(err error) []FieldError {
	var errors []FieldError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			errors = append(errors, FieldError{
				Field:   fe.Field(),
				Message: mapValidationMessage(fe),
			})
		}
		return errors
	}

	errors = append(errors, FieldError{
		Field:   "body",
		Message: err.Error(),
	})

	return errors
}

func mapValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email"
	case "min":
		return fmt.Sprintf("must be at least %s%s", fe.Param(), lengthUnit(fe))
	case "max":
		return fmt.Sprintf("must be at most %s%s", fe.Param(), lengthUnit(fe))
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	default:
		return fmt.Sprintf("failed on %s validation", fe.Tag())
	}
}

// lengthUnit returns " characters" for strings; numeric min/max compare values, not lengths.
func lengthUnit(fe validator.FieldError) string {
	if fe.Kind() == reflect.String {
		return " characters"
	}
	return ""
}
