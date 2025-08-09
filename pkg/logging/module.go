package logging

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func Module() fx.Option {
	return fx.Module("logging",
		fx.Provide(func(lc fx.Lifecycle) *zap.Logger {
			cfg := zap.NewProductionConfig()

			logger, _ := cfg.Build()

			lc.Append(fx.Hook{
				OnStop: func(ctx context.Context) error {
					return logger.Sync()
				},
			})

			return logger
		}),
	)
}
