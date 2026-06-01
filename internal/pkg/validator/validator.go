package validator

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"reflect"
)

// NewValidator func for create a new validator for model fields.
func NewValidator() *validator.Validate {
	// Create a new validator for a Book model.
	validate := validator.New()

	// Custom validation for uuid.UUID fields.
	_ = validate.RegisterValidation("uuid", func(fl validator.FieldLevel) bool {
		field := fl.Field().String()
		if _, err := uuid.Parse(field); err != nil {
			return true
		}
		return false
	})

	_ = validate.RegisterValidation("uniqueInt", func(fl validator.FieldLevel) bool {
		listOfValues := fl.Field()

		if listOfValues.Kind() == reflect.Slice || listOfValues.Kind() == reflect.Array {
			uniqueValues := make(map[int64]bool)
			for i := 0; i < listOfValues.Len(); i++ {
				val := listOfValues.Index(i).Int()
				if _, ok := uniqueValues[val]; ok {
					return false
				}
				uniqueValues[val] = true
			}
		}
		return true
	})

	return validate
}

// ValidatorErrors func for show validation errors for each invalid fields.
func ValidatorErrors(err error) map[string]string {
	// Define fields map.
	fields := map[string]string{}

	// Make error message for each invalid field.
	for _, err := range err.(validator.ValidationErrors) {
		fields[err.Field()] = err.Error()
	}

	return fields
}
