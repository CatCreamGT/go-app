//go:build !preview

package main

import (
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
	err := wails.Run(&options.App{
		Title: "RoLive (percobaan Go)", Width: 1100, Height: 760, MinWidth: 720, MinHeight: 520,
		AssetServer: &assetserver.Options{Handler: newHandler()},
	})
	if err != nil {
		log.Fatal(err)
	}
}
