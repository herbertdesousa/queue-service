package httpserver

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module("httpserver",
		fx.Provide(echo.New),
		fx.Invoke(func(server *echo.Echo) {
			go func() {
				server.Start(":8080")
			}()
		}),
	)
}
