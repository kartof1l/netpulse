package main

import (
"embed"

"github.com/wailsapp/wails/v2"
"github.com/wailsapp/wails/v2/pkg/options"
"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
app := NewApp()
err := wails.Run(&options.App{
Title:             "NetPulse",
Width:             1180,
Height:            760,
MinWidth:          1024,
MinHeight:         680,
Frameless:         true,
HideWindowOnClose: true,
AssetServer:       &assetserver.Options{Assets: assets},
BackgroundColour:  &options.RGBA{R: 5, G: 6, B: 15, A: 1},
OnStartup:         app.startup,
OnShutdown:        app.shutdown,
Bind:              []interface{}{app},
})
if err != nil {
println("Error:", err.Error())
}
}