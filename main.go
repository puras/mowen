// MoWen is a local first API client: it builds requests, runs them, checks
// them with assertions, and asks a model to write the documentation.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mowen/internal/app"
	mowenui "mowen/internal/ui"
)

// Version is the version of the app.
const Version = "0.1.0"

func main() {
	a := app.New()
	state := mowenui.NewState(a)
	state.OpenWorkspace()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "MoWen 莫问",
			Width:           1320,
			Height:          840,
			MinWidth:        960,
			MinHeight:       600,
			BackgroundColor: "#0B1118",
			StateKey:        "main",
			Content:         ui.View(mowenui.View(state)),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
