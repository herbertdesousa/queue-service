package app

import (
	"slices"

	"go.uber.org/fx"

	"queue-service/internals/app/controllers"
)

func Module() fx.Option {
	controllers := []fx.Option{
		fx.Invoke(controllers.QueueController{}.Register),
	}

	options := slices.Concat(controllers)

	return fx.Module("internals", options...)
}
