package httpserver

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func Module() fx.Option {
	return fx.Module("httpserver",
		fx.Provide(echo.New),
		fx.Provide(newValidation),
		fx.Invoke(func(server *echo.Echo, validator *customValidator, logger *zap.Logger) {
			server.Validator = validator

			go func() {
				err := server.Start(":8080")

				if err != nil {
					logger.Panic("error to start httpserver", zap.Error(err))
				}
			}()
		}),
	)
}
