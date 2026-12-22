// TODO: Validate

// The Stream Channeler Custom Media Importer app is a window for writing the JSON that
// Stream Channeler's custom media import reads, from the video files under a folder.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// The page is plain HTML, CSS, and JavaScript, so it needs no build step.
//
//go:embed all:frontend/dist
var pageAssets embed.FS

// TODO: Validate
func main() {
	app := newApp()
	runError := wails.Run(&options.App{
		Title:            "Stream Channeler Custom Media Importer",
		Width:            900,
		Height:           760,
		MinWidth:         640,
		MinHeight:        520,
		AssetServer:      &assetserver.Options{Assets: pageAssets},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		BackgroundColour: &options.RGBA{R: 248, G: 249, B: 251, A: 1},
	})
	if runError != nil {
		log.Fatal(runError)
	}
}
