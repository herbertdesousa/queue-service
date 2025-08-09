package internals

import (
	"queue-service/internals/app"
	"queue-service/internals/infra"
	"queue-service/pkg/httpserver"
	"queue-service/pkg/logging"

	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module("internals",
		app.Module(),
		infra.Module(),
		httpserver.Module(),
		logging.Module(),
	)
}
