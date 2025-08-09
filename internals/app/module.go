package app

import (
	"slices"

	"go.uber.org/fx"

	"queue-service/internals/app/controllers"
	"queue-service/internals/app/services"
)

func Module() fx.Option {
	controllers := []fx.Option{
		fx.Invoke(controllers.QueueController{}.Register),
	}

	services := []fx.Option{
		fx.Provide(services.NewQueueService),
	}

	options := slices.Concat(controllers, services)

	return fx.Module("internals", options...)
}
