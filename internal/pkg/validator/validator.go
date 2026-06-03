package validator

import (
	"errors"
	"reflect"
	"time"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	nullv5 "github.com/guregu/null/v5"
	nullv4 "gopkg.in/guregu/null.v4"
)

type Validator struct {
	*validator.Validate
	translator ut.Translator
}

// NewValidator func for create a new validator for model fields.
func NewValidator() *Validator {
	// Create a new validator for a Book model.
	validate := validator.New()
	enTranslation := en.New()
	uni := ut.New(enTranslation, enTranslation)
	translator, _ := uni.GetTranslator("en")

	// Custom validation for uuid.UUID fields.
	_ = validate.RegisterValidation("uuid", func(fl validator.FieldLevel) bool {
		field := fl.Field().String()
		_, err := uuid.Parse(field)
		return err == nil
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

	// Custom validation for date field.
	_ = validate.RegisterValidation("date", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		_, err := time.Parse(time.DateOnly, val)
		return err == nil
	})

	validate.RegisterCustomTypeFunc(func(field reflect.Value) interface{} {
		if !field.IsValid() {
			return nil
		}

		switch val := field.Interface().(type) {
		case nullv5.String:
			if !val.Valid {
				return nil
			}
			return val.String

		case nullv5.Int:
			if !val.Valid {
				return nil
			}
			return val.Int64

		case nullv5.Float:
			if !val.Valid {
				return nil
			}
			return val.Float64

		case nullv5.Bool:
			if !val.Valid {
				return nil
			}
			return val.Bool

		case nullv4.String:
			if !val.Valid {
				return nil
			}
			return val.String

		case nullv4.Int:
			if !val.Valid {
				return nil
			}
			return val.Int64

		case nullv4.Float:
			if !val.Valid {
				return nil
			}
			return val.Float64

		case nullv4.Bool:
			if !val.Valid {
				return nil
			}
			return val.Bool
		}

		return nil
	}, nullv5.String{}, nullv5.Int{}, nullv5.Float{}, nullv5.Bool{}, nullv4.String{}, nullv4.Int{}, nullv4.Float{}, nullv4.Bool{})

	return &Validator{Validate: validate, translator: translator}
}

func (v *Validator) ValidateStruct(s interface{}) validator.ValidationErrorsTranslations {
	err := v.Struct(s)
	if err == nil {
		return nil
	}

	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		return validator.ValidationErrorsTranslations{"error": err.Error()}
	}

	return errs.Translate(v.translator)
}

// ValidatorErrors func for show validation errors for each invalid fields.
func (v *Validator) ValidatorErrors(err error) map[string]string {
	// Define fields map.
	fields := map[string]string{}

	// Make error message for each invalid field.
	for _, err := range err.(validator.ValidationErrors) {
		fields[err.Field()] = err.Error()
	}

	return fields
}
