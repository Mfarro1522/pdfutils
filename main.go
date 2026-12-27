// Command pdfutils is the Wails desktop shell: it embeds the frontend
// and binds the app package to the webview.
package main

import (
	"context"
	"embed"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"pdfutils/app"
)

//go:embed all:frontend/dist
var assets embed.FS

var startedAt = time.Now()

func main() {
	a, err := app.New()
	if err != nil {
		slog.Error("init", "err", err)
		os.Exit(1)
	}

	err = wails.Run(&options.App{
		Title:       "pdfutils",
		Width:       1120,
		Height:      760,
		MinWidth:    800,
		MinHeight:   560,
		AssetServer: &assetserver.Options{Assets: assets, Handler: app.FileHandler()},
		// Fully transparent so the glass theme can show the desktop; every
		// other theme paints an opaque canvas over it.
		BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 0},
		Linux:            &linux.Options{WindowIsTranslucent: true},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			BackdropType:         windows.Acrylic,
		},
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
