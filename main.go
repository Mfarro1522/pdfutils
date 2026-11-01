// Command pdfutils is the Wails desktop shell: it embeds the frontend
// and binds the app package to the webview.
package main

import (
	"context"
	"embed"
	"log/slog"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"pdfutils/app"
)

//go:embed all:frontend/dist
var assets embed.FS

var startedAt = time.Now()

func main() {
	a := app.New()

	err := wails.Run(&options.App{
		Title:            "pdfutils",
		Width:            1120,
		Height:           760,
		MinWidth:         800,
		MinHeight:        560,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 247, G: 247, B: 248, A: 1},
		OnStartup: func(ctx context.Context) {
			a.Startup(ctx)
			slog.Info("startup ready", "elapsed", time.Since(startedAt).String())
		},
		OnShutdown: a.Shutdown,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
			// Must stay false: on Linux it calls gtk_drag_dest_unset on the
			// webview, which also kills the native drop signals Wails uses.
			// The Wails runtime already prevents the browser navigation.
			DisableWebViewDrop: false,
			CSSDropProperty:    "--wails-drop-target",
			CSSDropValue:       "drop",
		},
		Bind: []interface{}{a},
	})
	if err != nil {
		slog.Error("run", "err", err)
	}
}
