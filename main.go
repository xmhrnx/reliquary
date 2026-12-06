// Command reliquary is a vault for files, photos, videos and notes,
// encrypted on the device and opened with biometrics.
package main

import (
	_ "embed"
	"log"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/reliquary/internal/vault"
	"github.com/xmhrnx/reliquary/ui"
	"github.com/xmhrnx/reliquary/ui/platform"
)

//go:embed assets/icon.png
var icon []byte

func main() {
	giode.UseGofont()

	dirs, err := platform.AppDirs()
	if err != nil {
		log.Fatal(err)
	}
	key, storage, err := platform.LoadKey(dirs.Data, dirs.Vault)
	if err != nil {
		log.Fatal(err)
	}
	v, err := vault.Open(dirs.Vault, key)
	if err != nil {
		log.Fatal(err)
	}

	var shell *ui.Shell
	app := giode.New(giode.Config{
		Title:               "Reliquary",
		Resizable:           true,
		Background:          "theme.background",
		Icon:                icon,
		Orientation:         giode.OrientationPortrait,
		OnBackground:        func() { shell.LeftScreen() },
		OnForeground:        func() { shell.ReturnedToScreen() },
		OnSystemThemeChange: func(dark bool) { shell.SystemThemeChanged(dark) },
		OnFocusChange:       func(focused bool) { shell.FocusChanged(focused) },
		OnCaptureChange:     func(captured bool) { shell.CaptureChanged(captured) },
		SecureWindow:        true,
	})
	if shell, err = ui.NewShell(app, v, dirs, storage); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(shell.View); err != nil {
		log.Fatal(err)
	}
}
