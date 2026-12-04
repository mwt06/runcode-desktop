package desktop

import "errors"

const windowUnavailableText = "当前环境不能关闭窗口或退出"

var errWindowUnavailable = errors.New(windowUnavailableText)

// WindowController is the native close and exit host. The Wails shell installs
// it. A nil controller is not success.
type WindowController interface {
	CloseMainWindow() error
	RequestAppExit() error
	BackgroundSupported() bool
}

// SetWindowController installs the native close/exit host. It is shell wiring,
// not a frontend command.
func (a *App) SetWindowController(w WindowController) {
	if a == nil {
		return
	}
	a.windowMu.Lock()
	a.windowCtrl = w
	a.windowMu.Unlock()
}

// GetWindowCapabilities 只读已安装的窗口宿主；不查任务库。
func (a *App) GetWindowCapabilities() (WindowCapabilitiesView, error) {
	a.windowMu.Lock()
	w := a.windowCtrl
	a.windowMu.Unlock()
	if w == nil {
		return WindowCapabilitiesView{Available: false, BackgroundSupported: false}, nil
	}
	return WindowCapabilitiesView{
		Available:           true,
		BackgroundSupported: w.BackgroundSupported(),
	}, nil
}

// CloseMainWindow asks the native host to hide or exit the main window.
func (a *App) CloseMainWindow() error {
	return a.callWindow(func(w WindowController) error { return w.CloseMainWindow() })
}

// RequestAppExit asks the native host to quit after confirmation.
func (a *App) RequestAppExit() error {
	return a.callWindow(func(w WindowController) error { return w.RequestAppExit() })
}

func (a *App) callWindow(fn func(WindowController) error) error {
	a.windowMu.Lock()
	w := a.windowCtrl
	a.windowMu.Unlock()
	if w == nil {
		return wireError(errWindowUnavailable)
	}
	if err := fn(w); err != nil {
		debugLog("window: %v", err)
		return wireError(errWindowUnavailable)
	}
	return nil
}
