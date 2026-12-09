// Command fbstudio is a desktop IDE for Firebird developers.
package main

import (
	"embed"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/demen1n/fbstudio/internal/api"
	"github.com/demen1n/fbstudio/internal/config"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("fbstudio", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	path, err := config.DefaultPath()
	if err != nil {
		return err
	}
	profiles, err := config.Open(path)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	app := api.New(api.Stores{
		Profiles:  profiles,
		Passwords: config.Keyring{},
		History:   config.NewHistory(filepath.Join(dir, "history"), config.DefaultHistoryLimit),
		Drafts:    config.NewDrafts(filepath.Join(dir, "drafts")),
	}, log)

	return wails.Run(&options.App{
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
		OnShutdown:       app.Shutdown,
		Bind:             []any{app},
	})
}
