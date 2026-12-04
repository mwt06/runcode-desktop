package desktop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

const defaultQuitFallbackWait = 2 * time.Second

// ExitConfirmation is the native prompt shown before process cleanup starts.
type ExitConfirmation struct {
	Message string
}

// CloseChoice is the user's response to the main-window close chooser.
type CloseChoice string

const (
	// CloseCancel keeps the main window visible.
	CloseCancel CloseChoice = "cancel"
	// CloseHide hides only the main window and leaves the tray process running.
	CloseHide CloseChoice = "hide"
	// CloseExit uses the same bounded cleanup pipeline as the tray Exit action.
	CloseExit CloseChoice = "exit"
)

// CloseConfirmation is shown for every main-window close on a background-capable host.
// The choices are hide, quit, and cancel.
type CloseConfirmation struct {
	Message string
}

// WindowLifecycleOptions are the platform-neutral lifecycle seams. The Wails
// shell supplies window operations, native confirmation and process quit.
// HoldAdmission is optional; a nil callback is a no-op so exit still proceeds.
type WindowLifecycleOptions struct {
	BackgroundSupported bool
	Hide                func() error
	UnMinimise          func()
	Show                func()
	Focus               func()
	ConfirmExit         func(ExitConfirmation, func(bool))
	ConfirmClose        func(CloseConfirmation, func(CloseChoice))
	HoldAdmission       func(reason string) (release func(), err error)
	PrepareExit         func(time.Duration) bool
	Quit                func()
	ForceQuit           func()
	QuitFallbackDelay   time.Duration
	ReportError         func(error)
}

// WindowHostOptions are the host-only half used by NewAppWindowLifecycle.
type WindowHostOptions struct {
	BackgroundSupported bool
	Hide                func() error
	UnMinimise          func()
	Show                func()
	Focus               func()
	ConfirmExit         func(ExitConfirmation, func(bool))
	ConfirmClose        func(CloseConfirmation, func(CloseChoice))
	Quit                func()
	ForceQuit           func()
	ReportError         func(error)
}

// WindowLifecycle implements the native close/exit policy. Closing a supported
// background host asks to hide, exit, or cancel. A real exit confirms, then
// runs the shared bounded cleanup and quits.
type WindowLifecycle struct {
	mu         sync.Mutex
	opts       WindowLifecycleOptions
	confirming bool
	quitting   bool
	// pending reports unfinished background work. The lifecycle does not know
	// which feature produced the count.
	pending func(context.Context) (int, error)
}

// NewWindowLifecycle builds the platform-neutral close and exit controller.
func NewWindowLifecycle(opts WindowLifecycleOptions) *WindowLifecycle {
	if opts.QuitFallbackDelay <= 0 {
		opts.QuitFallbackDelay = defaultQuitFallbackWait
	}
	return &WindowLifecycle{opts: opts}
}

// NewAppWindowLifecycle wires the native host to one desktop App. PrepareExit
// and Quit are the only process-cleanup seams; admission hold stays a no-op.
func NewAppWindowLifecycle(app *App, host WindowHostOptions) *WindowLifecycle {
	life := NewWindowLifecycle(WindowLifecycleOptions{
		BackgroundSupported: host.BackgroundSupported,
		Hide:                host.Hide,
		UnMinimise:          host.UnMinimise,
		Show:                host.Show,
		Focus:               host.Focus,
		ConfirmExit:         host.ConfirmExit,
		ConfirmClose:        host.ConfirmClose,
		PrepareExit: func(limit time.Duration) bool {
			if app == nil {
				return false
			}
			return app.PrepareExit(limit)
		},
		Quit:        host.Quit,
		ForceQuit:   host.ForceQuit,
		ReportError: host.ReportError,
	})
	if app != nil {
		life.SetPendingCount(app.automationPendingCount)
	}
	return life
}

// SetPendingCount installs the unfinished-work count used by the tray menu.
// A nil provider makes PendingCount fail closed.
func (l *WindowLifecycle) SetPendingCount(fn func(context.Context) (int, error)) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.pending = fn
	l.mu.Unlock()
}

// PendingCount is used by the tray menu. Only a positive count shows
// "查看待处理任务".
func (l *WindowLifecycle) PendingCount(ctx context.Context) (int, error) {
	if l == nil {
		return 0, errors.New("无法查询后台任务状态")
	}
	l.mu.Lock()
	fn := l.pending
	l.mu.Unlock()
	if fn == nil {
		return 0, errors.New("无法查询后台任务状态")
	}
	return fn(ctx)
}

// BackgroundSupported reports whether closing may hide instead of exit.
func (l *WindowLifecycle) BackgroundSupported() bool {
	return l != nil && l.opts.BackgroundSupported
}

// Quitting reports whether bounded process cleanup has started.
func (l *WindowLifecycle) Quitting() bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.quitting
}

// CloseMainWindow asks the user to hide, exit, or cancel. Hosts that cannot
// keep running in the background go straight to the exit confirmation.
func (l *WindowLifecycle) CloseMainWindow() error {
	if l == nil {
		return errors.New("窗口生命周期不可用")
	}
	if !l.opts.BackgroundSupported {
		return l.RequestAppExit()
	}
	l.mu.Lock()
	if l.quitting || l.confirming {
		l.mu.Unlock()
		return nil
	}
	l.confirming = true
	l.mu.Unlock()
	if l.opts.ConfirmClose == nil {
		l.cancelConfirmation()
		return errors.New("原生关闭确认不可用")
	}
	l.opts.ConfirmClose(closePrompt(), l.finishClose)
	return nil
}

func closePrompt() CloseConfirmation {
	return CloseConfirmation{
		Message: "请选择关闭方式：\n\n" +
			"“隐藏主窗/是”：隐藏主窗口，应用继续在后台运行。\n" +
			"“直接退出/否”：结束客户端。\n" +
			"“取消”、Esc 或关闭提示框：取消本次操作，继续使用客户端。",
	}
}

func (l *WindowLifecycle) finishClose(choice CloseChoice) {
	l.mu.Lock()
	if !l.confirming {
		l.mu.Unlock()
		return
	}
	if choice != CloseExit {
		l.confirming = false
	}
	l.mu.Unlock()
	switch choice {
	case CloseExit:
		// The close chooser already made the destructive choice explicit, so
		// exit runs once without a second prompt.
		l.finishExit(true)
	case CloseHide:
		if l.opts.Hide == nil {
			l.report(errors.New("无法隐藏主窗口"))
			return
		}
		if err := l.opts.Hide(); err != nil {
			_ = l.RestoreMainWindow()
			l.report(fmt.Errorf("隐藏主窗口失败: %w", err))
		}
	case CloseCancel:
	}
}

// RestoreMainWindow unminimises, shows and focuses the main window.
func (l *WindowLifecycle) RestoreMainWindow() error {
	if l == nil {
		return errors.New("窗口生命周期不可用")
	}
	if l.opts.UnMinimise == nil || l.opts.Show == nil || l.opts.Focus == nil {
		return errors.New("窗口恢复接口不可用")
	}
	l.opts.UnMinimise()
	l.opts.Show()
	l.opts.Focus()
	return nil
}

// RequestAppExit confirms and performs bounded process shutdown.
func (l *WindowLifecycle) RequestAppExit() error {
	if l == nil {
		return errors.New("窗口生命周期不可用")
	}
	l.mu.Lock()
	if l.quitting || l.confirming {
		l.mu.Unlock()
		return nil
	}
	l.confirming = true
	l.mu.Unlock()
	if l.opts.ConfirmExit == nil {
		l.cancelConfirmation()
		return errors.New("原生退出确认不可用")
	}
	l.opts.ConfirmExit(exitPrompt(), l.finishExit)
	return nil
}

func exitPrompt() ExitConfirmation {
	return ExitConfirmation{
		Message: "请选择退出方式：\n\n" +
			"“退出/是”：结束客户端。\n" +
			"“取消/否”、Esc 或关闭窗口：取消退出，继续使用客户端。",
	}
}

func (l *WindowLifecycle) finishExit(confirmed bool) {
	l.mu.Lock()
	if !l.confirming {
		l.mu.Unlock()
		return
	}
	if !confirmed {
		l.confirming = false
		l.mu.Unlock()
		return
	}
	if l.quitting {
		l.confirming = false
		l.mu.Unlock()
		return
	}
	var release func()
	if l.opts.HoldAdmission != nil {
		var err error
		release, err = l.opts.HoldAdmission("exit")
		if err != nil {
			l.confirming = false
			l.mu.Unlock()
			l.report(fmt.Errorf("无法停止新任务派发: %w", err))
			return
		}
	}
	if l.opts.PrepareExit == nil || l.opts.Quit == nil {
		if release != nil {
			release()
		}
		l.confirming = false
		l.mu.Unlock()
		l.report(errors.New("退出收尾接口不可用"))
		return
	}
	l.confirming = false
	l.quitting = true
	l.mu.Unlock()

	go func() {
		l.opts.PrepareExit(ExitTimeout)
		l.opts.Quit()
		// Quit 返回后事件循环理论上应立刻结束。若宿主仍存活，
		// 到点后改由外壳强退，避免隐藏窗口和托盘继续扣住单实例进程。
		if l.opts.ForceQuit != nil {
			time.AfterFunc(l.opts.QuitFallbackDelay, l.opts.ForceQuit)
		}
	}()
}

func (l *WindowLifecycle) cancelConfirmation() {
	l.mu.Lock()
	l.confirming = false
	l.mu.Unlock()
}

func (l *WindowLifecycle) report(err error) {
	if err != nil && l.opts.ReportError != nil {
		l.opts.ReportError(err)
	}
}
