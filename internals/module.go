package internals

import (
	"queue-service/internals/app"
	"queue-service/pkg/httpserver"

	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module("internals",
		app.Module(),
		httpserver.Module(),
	)
}
