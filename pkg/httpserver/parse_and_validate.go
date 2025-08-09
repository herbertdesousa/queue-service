package httpserver

import (
	"github.com/labstack/echo/v4"
)

func ParseAndValidateRequest[T any](c echo.Context) (T, error) {
	var request T

	err := c.Bind(&request)

	if err != nil {
		return request, err
	}

	err = c.Validate(&request)

	return request, err
}
