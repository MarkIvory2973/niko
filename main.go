package main

import (
	"embed"
	"niko/internal/services"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

var app *application.App
var window *application.WebviewWindow
var character services.Character
var cutscene services.Cutscene

func init() {
	app = application.New(application.Options{
		Name: "Niko",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Niko",
		Width:            48,
		Height:           70,
		URL:              "/",
		DisableResize:    true,
		Frameless:        true,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{
			DisableFramelessWindowDecorations: true,
		},
	})

	character = services.Character{
		Window:  window,
		Skin:    "niko",
		Walking: false,
		Facing:  "front",
		Speed:   100,
	}
	cutscene = services.Cutscene{
		Character: character,
	}
	app.RegisterService(application.NewService(&character))
	app.RegisterService(application.NewService(&cutscene))
}

func main() {
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(event *application.WindowEvent) {
		cutscene.Init()
	})

	err := app.Run()
	if err != nil {
		panic(err)
	}
}
