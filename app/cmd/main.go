package main

import (
	"github.com/deozza/discord-to-matrix/internal/bootstrap"
)

func main() {
	app, err := bootstrap.Boot()

	if err != nil {
		app.Logger.Error(err.Error())
	}

	err = app.Run()

	if err != nil {
		app.Logger.Error(err.Error())
	}
}
