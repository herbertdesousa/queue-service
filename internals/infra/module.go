package infra

import (
	"queue-service/internals/infra/persistence/repositories"
	"slices"

	"go.uber.org/fx"
)

func Module() fx.Option {
	repositories := []fx.Option{
		fx.Provide(repositories.NewQueueRepository),
	}

	options := slices.Concat(repositories)

	return fx.Module("infra", options...)
}
