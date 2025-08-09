package httpserver

import (
	"errors"
	"net/http"
	"reflect"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/labstack/echo/v4"
	"schneider.vip/problem"
)

func getJSONFieldName(s interface{}, fieldName string) string {
	t := reflect.TypeOf(s)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if field, found := t.FieldByName(fieldName); found {
		tags := []string{"json", "param", "query", "header", "form", "xml"}

		for _, tag := range tags {
			tagValue := field.Tag.Get(tag)

			if tagValue != "" {
				if comma := findComma(tagValue); comma != -1 {
					return tagValue[:comma]
				}
				return tagValue
			}
		}
	}

	return fieldName
}

func findComma(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			return i
		}
	}
	return -1
}

type customValidator struct {
	validator  *validator.Validate
	translator ut.Translator
}

func (cv *customValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		validationErrors, ok := err.(validator.ValidationErrors)

		if !ok {
			return err
		}
		errorMessages := make(map[string]string)

		for _, e := range validationErrors {
			errorMessages[getJSONFieldName(i, e.Field())] = e.Translate(cv.translator)
		}

		problemDetails := problem.Of(http.StatusBadRequest).Append(
			problem.Status(http.StatusBadRequest),
			problem.Detail("Request validation error"),
			problem.Custom("errors", errorMessages),
		)

		return echo.NewHTTPError(http.StatusBadRequest, problemDetails)
	}
	return nil
}

func newValidation() (*customValidator, error) {
	validate := validator.New()

	ptbr := en.New()
	uni := ut.New(ptbr, ptbr)

	trans, ok := uni.GetTranslator("en")

	if !ok {
		return nil, errors.New("translator not found")
	}

	err := translations.RegisterDefaultTranslations(validate, trans)

	if err != nil {
		return nil, err
	}

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		tags := []string{"json", "param", "query", "header", "form", "xml"}

		for _, tagName := range tags {
			name := fld.Tag.Get(tagName)
			if name != "" {
				if comma := findComma(name); comma != -1 {
					return name[:comma]
				}
				return name
			}
		}

		return fld.Name
	})

	return &customValidator{
		validator:  validate,
		translator: trans,
	}, nil
}
