// MoWen is a local first API client: it builds requests, runs them, checks
// them with assertions, and asks a model to write the documentation.
package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mowen/internal/app"
	mowenui "mowen/internal/ui"
)

// iconPNG is the app icon. It is embedded so that the Dock tile shows it
// even when the app runs from the sources, where there is no bundle to
// take the icon from.
//
//go:embed resources/icon.png
var iconPNG []byte

// Version is the version of the app.
const Version = "0.1.0"

func main() {
	a := app.New()
	state := mowenui.NewState(a)
	state.OpenWorkspace()

	mygo.App.WhenReady(func() {
		// The Dock tile of a bundle takes the icon from Info.plist; an app
		// run from the sources has no bundle, so it gets one here.
		if err := mygo.App.Dock.SetIcon(iconPNG); err != nil {
			log.Printf("设置 Dock 图标失败：%v", err)
		}

		mygo.NewWindow(mygo.WindowOptions{
			Title:           "MoWen 莫问",
			Width:           1320,
			Height:          840,
			MinWidth:        960,
			MinHeight:       600,
			BackgroundColor: "#0B1118",
			StateKey:        "main",
			// The title bar is hidden: the traffic lights of macOS
			// sit over the bar of the app, as they do in MoCo.
			TitleBarStyle: mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{
				X: 12,
				Y: 12,
			},
			Content: ui.View(mowenui.View(state)),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
