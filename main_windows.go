package main

import (
	"context"
	"io/fs"
	"os"
	"os/exec"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

func main() {
	var ctx context.Context
	api := &API{
		choose: func() string {
			p, _ := wr.OpenDirectoryDialog(ctx, wr.OpenDialogOptions{Title: "Choose a photo folder"})
			return p
		},
		reveal: func(p string) error { return exec.Command("explorer.exe", p).Start() },
	}
	if len(os.Args) > 1 {
		api.start = os.Args[1]
	}
	files, _ := fs.Sub(assets, "frontend")
	err := wails.Run(&options.App{
		Title:            "Pick123",
		Width:            1280,
		Height:           820,
		WindowStartState: options.Maximised,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: &options.RGBA{R: 43, G: 43, B: 42, A: 255},
		AssetServer:      &assetserver.Options{Assets: files, Handler: api},
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true},
		OnStartup:        func(c context.Context) { ctx = c },
		Windows:          &windows.Options{Theme: windows.Dark},
	})
	if err != nil {
		os.Exit(1)
	}
}
