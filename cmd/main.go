package main

import (
	"queue-service/internals"

	"go.uber.org/fx"
)

func main() {
	modules := internals.Module()

	app := fx.New(
		modules,
	)

	app.Run()
}
