// Command smoke opens the window of MoWen for a few seconds and says how
// it went. It is the check to run before a release: the window opens, the
// app stays alive, and it says so on the standard error.
//
//	go run ./cmd/smoke
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mowen/internal/app"
	mowenui "mowen/internal/ui"
)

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
		fmt.Fprintln(os.Stderr, "smoke: 窗口打开了")

		go func() {
			time.Sleep(3 * time.Second)
			fmt.Fprintln(os.Stderr, "smoke: 应用还活着")
			mygo.App.Quit()
		}()
	})

	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "smoke: "+err.Error())
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "smoke: 正常结束")
}
