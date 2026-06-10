package validators

import (
	"github.com/labstack/echo/v4"
)

type CustomValidator struct{}

func NewCustomValidator() *CustomValidator {
	return &CustomValidator{}
}

func (v *CustomValidator) Validate(i interface{}) error {
	return nil
}

func SetupValidator(e *echo.Echo) {
	e.Validator = NewCustomValidator()
}