//go:build windows && !kylin

package main

import (
	_ "embed"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wt68/runcode/internal/desktop"
)

//go:embed build/appicon.png
var brandedTrayIcon []byte

func installAutomationTray(
	app *application.App,
	_ *application.WebviewWindow,
	life *desktop.WindowLifecycle,
	title string,
	restore func(),
) {
	tray := app.SystemTray.New()
	menu := app.NewMenu()
	menu.Add("打开" + title).OnClick(func(*application.Context) { restore() })
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(*application.Context) {
		if err := life.RequestAppExit(); err != nil {
			app.Dialog.Error().SetTitle("无法退出").SetMessage(err.Error()).Show()
		}
	})
	tray.SetIcon(brandedTrayIcon)
	tray.SetMenu(menu)
	tray.SetTooltip(title)
	tray.OnClick(restore).OnDoubleClick(restore)
}
