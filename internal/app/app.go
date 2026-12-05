// Package app is the composition root: it wires modules together and
// registers the Wails services exposed to the frontend.
package app

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// App wraps the Wails application.
type App struct {
	wails *application.App
}

// New builds the application with all modules wired.
func New(assets fs.FS) (*App, error) {
	wa := application.New(application.Options{
		Name:        "21M",
		Description: "Sua jornada rumo a 1 bitcoin",
		Services:    []application.Service{},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	wa.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "21M",
		Width:            1200,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(11, 11, 15),
		URL:              "/",
	})

	return &App{wails: wa}, nil
}

// Run blocks until the application exits.
func (a *App) Run() error { return a.wails.Run() }
