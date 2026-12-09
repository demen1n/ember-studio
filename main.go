// Command fbstudio is a desktop IDE for Firebird developers.
package main

import (
	"embed"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/demen1n/fbstudio/internal/api"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := api.New()

	err := wails.Run(&options.App{
		Title:     "fbstudio",
		Width:     1280,
		Height:    800,
		MinWidth:  800,
		MinHeight: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 30, A: 1},
		OnStartup:        app.Startup,
		Bind:             []any{app},
	})
	if err != nil {
		slog.Error("run application", "err", err)
		os.Exit(1)
	}
}
