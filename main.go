package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := &App{}
	var win *windows.Options
	if runtime.GOOS == "windows" {
		// Keep the WebView2 profile (including localStorage) used before the EXE rename.
		if roaming := os.Getenv("APPDATA"); filepath.IsAbs(roaming) {
			win = &windows.Options{WebviewUserDataPath: filepath.Join(roaming, "PromptTree.exe")}
		}
	}
	err := wails.Run(&options.App{
		Title:     "PromptEdit · 提示词编辑器",
		Windows:   win,
		Frameless: runtime.GOOS == "windows",
		Width:     1360,
		Height:    880,
		MinWidth:  1080,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		OnStartup:     app.startup,
		OnShutdown:    app.shutdown,
		OnBeforeClose: app.beforeClose,
		Bind:          []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
