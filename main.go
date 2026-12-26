// MoWen is a local first API client: it builds requests, runs them, checks
// them with assertions, and asks a model to write the documentation.
package main

import (
	"log"

	"github.com/egoist/mygo"

	"mowen/internal/app"
)

// Version is the version of the app.
const Version = "0.1.0"

func main() {
	a := app.New()

	mygo.BindAs("Workspace", app.Workspace{App: a})
	mygo.BindAs("Requests", app.Requests{App: a})
	mygo.BindAs("Environments", app.Environments{App: a})
	mygo.BindAs("HTTP", app.HTTP{App: a})
	mygo.BindAs("History", app.History{App: a})
	mygo.BindAs("Runner", app.RunnerService{App: a})
	mygo.BindAs("AI", app.AI{App: a})
	mygo.BindAs("ImportExport", app.ImportExport{App: a})
	mygo.BindAs("Desktop", app.Desktop{App: a})

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "MoWen 莫问",
			Width:           1320,
			Height:          840,
			MinWidth:        960,
			MinHeight:       600,
			BackgroundColor: "#0B1118",
			StateKey:        "main",
			URL:             "/",
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
