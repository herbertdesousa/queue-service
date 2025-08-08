package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type QueueController struct {
}

func (c QueueController) Register(e *echo.Echo) error {

	queuesGroup := e.Group("/v1/queues")

	queuesGroup.GET("", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!")
	})

	return nil
}
