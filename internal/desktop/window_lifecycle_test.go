package desktop

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleHarness struct {
	mu           sync.Mutex
	events       []string
	prompts      []ExitConfirmation
	closePrompts []CloseConfirmation
	hideErr      error
	holdErr      error
	prepare      chan bool
	quit         chan struct{}
	forceQuit    chan struct{}
	reported     chan error
}

func newLifecycleHarness(t *testing.T) (*WindowLifecycle, *lifecycleHarness) {
	t.Helper()
	h := &lifecycleHarness{
		prepare:   make(chan bool, 4),
		quit:      make(chan struct{}, 4),
		forceQuit: make(chan struct{}, 1),
		reported:  make(chan error, 1),
	}
	life := NewWindowLifecycle(WindowLifecycleOptions{
		BackgroundSupported: true,
		Hide: func() error {
			h.record("hide")
			return h.hideErr
		},
		UnMinimise: func() { h.record("unminimise") },
		Show:       func() { h.record("show") },
		Focus:      func() { h.record("focus") },
		ConfirmExit: func(prompt ExitConfirmation, decide func(bool)) {
			h.mu.Lock()
			h.prompts = append(h.prompts, prompt)
			h.mu.Unlock()
			decide(false)
		},
		ConfirmClose: func(prompt CloseConfirmation, decide func(CloseChoice)) {
			h.mu.Lock()
			h.closePrompts = append(h.closePrompts, prompt)
			h.mu.Unlock()
			decide(CloseHide)
		},
		HoldAdmission: func(string) (func(), error) {
			h.record("hold")
			if h.holdErr != nil {
				return nil, h.holdErr
			}
			return func() { h.record("release") }, nil
		},
		PrepareExit: func(time.Duration) bool {
			h.record("prepare")
			h.prepare <- true
			return true
		},
		Quit: func() {
			h.record("quit")
			h.quit <- struct{}{}
		},
		ReportError: func(err error) { h.reported <- err },
	})
	return life, h
}

func (h *lifecycleHarness) record(event string) {
	h.mu.Lock()
	h.events = append(h.events, event)
	h.mu.Unlock()
}

func (h *lifecycleHarness) eventList() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.events...)
}

func (h *lifecycleHarness) promptList() []ExitConfirmation {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]ExitConfirmation(nil), h.prompts...)
}

func (h *lifecycleHarness) closePromptList() []CloseConfirmation {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]CloseConfirmation(nil), h.closePrompts...)
}

func TestWindowCloseHidesWithoutCleanup(t *testing.T) {
	life, h := newLifecycleHarness(t)
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	prompts := h.closePromptList()
	if len(prompts) != 1 {
		t.Fatalf("close prompts = %d, want 1", len(prompts))
	}
	for _, want := range []string{"隐藏主窗/是", "直接退出/否", "取消"} {
		if !strings.Contains(prompts[0].Message, want) {
			t.Fatalf("close prompt %q missing %q", prompts[0].Message, want)
		}
	}
	if strings.Contains(prompts[0].Message, "自动化") || strings.Contains(prompts[0].Message, "待发邮件") {
		t.Fatalf("close prompt still mentions tasks: %q", prompts[0].Message)
	}
	if got := h.eventList(); len(got) != 1 || got[0] != "hide" {
		t.Fatalf("events = %v", got)
	}
	if life.Quitting() {
		t.Fatal("hiding the main window entered the quitting state")
	}
	select {
	case <-h.prepare:
		t.Fatal("hide started PrepareExit")
	case <-h.quit:
		t.Fatal("hide quit the app")
	default:
	}
}

func TestWindowCloseCancelKeepsVisible(t *testing.T) {
	life, h := newLifecycleHarness(t)
	life.opts.ConfirmClose = func(prompt CloseConfirmation, decide func(CloseChoice)) {
		h.mu.Lock()
		h.closePrompts = append(h.closePrompts, prompt)
		h.mu.Unlock()
		decide(CloseCancel)
	}
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	if len(h.closePromptList()) != 1 || life.Quitting() || len(h.eventList()) != 0 {
		t.Fatalf("cancel prompts=%d quitting=%v events=%v", len(h.closePromptList()), life.Quitting(), h.eventList())
	}
	select {
	case <-h.prepare:
		t.Fatal("cancel started PrepareExit")
	case <-h.quit:
		t.Fatal("cancel quit the app")
	default:
	}
}

func TestCloseWithoutBackgroundGoesToExitConfirm(t *testing.T) {
	life, h := newLifecycleHarness(t)
	life.opts.BackgroundSupported = false
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	prompts := h.promptList()
	if len(prompts) != 1 {
		t.Fatalf("exit prompts = %d, want 1", len(prompts))
	}
	for _, want := range []string{"退出/是", "取消/否", "关闭窗口"} {
		if !strings.Contains(prompts[0].Message, want) {
			t.Fatalf("exit prompt %q missing %q", prompts[0].Message, want)
		}
	}
	if strings.Contains(prompts[0].Message, "自动化") || strings.Contains(prompts[0].Message, "已开启任务") {
		t.Fatalf("exit prompt still mentions tasks: %q", prompts[0].Message)
	}
	if len(h.closePromptList()) != 0 {
		t.Fatal("background-incapable close showed the hide chooser")
	}
	if life.Quitting() || len(h.eventList()) != 0 {
		t.Fatalf("cancel quitting=%v events=%v", life.Quitting(), h.eventList())
	}
}

func TestDirectExitPreparesOnce(t *testing.T) {
	var prepares atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	quit := make(chan struct{}, 2)
	life := NewWindowLifecycle(WindowLifecycleOptions{
		BackgroundSupported: true,
		ConfirmClose: func(_ CloseConfirmation, decide func(CloseChoice)) {
			decide(CloseExit)
		},
		PrepareExit: func(time.Duration) bool {
			if prepares.Add(1) == 1 {
				once.Do(func() { close(started) })
			}
			<-release
			return true
		},
		Quit: func() { quit <- struct{}{} },
	})
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("direct exit did not start PrepareExit")
	}
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	close(release)
	select {
	case <-quit:
	case <-time.After(time.Second):
		t.Fatal("direct exit did not quit")
	}
	select {
	case <-quit:
		t.Fatal("direct exit quit more than once")
	case <-time.After(50 * time.Millisecond):
	}
	if got := prepares.Load(); got != 1 {
		t.Fatalf("PrepareExit calls = %d, want 1", got)
	}
	if !life.Quitting() {
		t.Fatal("direct exit did not mark quitting")
	}
}

func TestWindowRestoreKeepsState(t *testing.T) {
	life, h := newLifecycleHarness(t)
	if err := life.RestoreMainWindow(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(h.eventList(), ","); got != "unminimise,show,focus" {
		t.Fatalf("restore order = %s", got)
	}
}

func TestExitCancelKeepsVisible(t *testing.T) {
	life, h := newLifecycleHarness(t)
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	if len(h.promptList()) != 1 {
		t.Fatal("expected confirmation")
	}
	if life.Quitting() {
		t.Fatal("cancel set quitting")
	}
	for _, event := range h.eventList() {
		if event == "hide" || event == "hold" || event == "prepare" || event == "quit" {
			t.Fatalf("cancel changed lifecycle: %v", h.eventList())
		}
	}
}

func TestExitDoubleClickOneDialog(t *testing.T) {
	life, h := newLifecycleHarness(t)
	decide := make(chan func(bool), 1)
	life.opts.ConfirmExit = func(prompt ExitConfirmation, cb func(bool)) {
		h.mu.Lock()
		h.prompts = append(h.prompts, prompt)
		h.mu.Unlock()
		decide <- cb
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	if got := len(h.promptList()); got != 1 {
		t.Fatalf("dialogs = %d, want 1", got)
	}
	(<-decide)(false)
	if life.Quitting() {
		t.Fatal("cancelled dialog marked quitting")
	}
}

func TestExitHoldFailureKeepsProcessAlive(t *testing.T) {
	life, h := newLifecycleHarness(t)
	h.holdErr = errors.New("service unavailable")
	life.opts.ConfirmExit = func(_ ExitConfirmation, decide func(bool)) { decide(true) }
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-h.reported:
		if !strings.Contains(err.Error(), "停止新任务派发") {
			t.Fatalf("reported = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("hold failure was not reported")
	}
	if life.Quitting() {
		t.Fatal("hold failure still marked quitting")
	}
	select {
	case <-h.quit:
		t.Fatal("hold failure quit the process")
	default:
	}
}

func TestQuitFallbackWhenEventLoopDoesNotExit(t *testing.T) {
	life, h := newLifecycleHarness(t)
	life.opts.QuitFallbackDelay = 20 * time.Millisecond
	life.opts.ConfirmExit = func(_ ExitConfirmation, decide func(bool)) { decide(true) }
	life.opts.ForceQuit = func() {
		h.record("forcequit")
		h.forceQuit <- struct{}{}
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-h.prepare:
	case <-time.After(time.Second):
		t.Fatal("exit did not prepare cleanup")
	}
	select {
	case <-h.quit:
	case <-time.After(time.Second):
		t.Fatal("exit did not invoke Quit")
	}
	select {
	case <-h.forceQuit:
	case <-time.After(time.Second):
		t.Fatal("nonzero process survived without the forced-exit fallback")
	}
	if got := strings.Join(h.eventList(), ","); got != "hold,prepare,quit,forcequit" {
		t.Fatalf("exit fallback order = %s", got)
	}
}

func TestConfirmedExitQuitsAfterCleanupTimeout(t *testing.T) {
	life, h := newLifecycleHarness(t)
	life.opts.ConfirmExit = func(_ ExitConfirmation, decide func(bool)) { decide(true) }
	life.opts.PrepareExit = func(time.Duration) bool {
		h.record("prepare-timeout")
		h.prepare <- true
		return false
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-h.prepare:
	case <-time.After(time.Second):
		t.Fatal("exit did not prepare cleanup")
	}
	select {
	case <-h.quit:
	case <-time.After(time.Second):
		t.Fatal("cleanup timeout prevented the host Quit call")
	}
	if got := strings.Join(h.eventList(), ","); got != "hold,prepare-timeout,quit" {
		t.Fatalf("timeout exit order = %s", got)
	}
}

func TestNilHoldAdmissionStillPreparesOnce(t *testing.T) {
	var prepares atomic.Int32
	quit := make(chan struct{}, 2)
	life := NewWindowLifecycle(WindowLifecycleOptions{
		BackgroundSupported: false,
		ConfirmExit: func(_ ExitConfirmation, decide func(bool)) {
			decide(true)
		},
		PrepareExit: func(time.Duration) bool {
			prepares.Add(1)
			return true
		},
		Quit: func() { quit <- struct{}{} },
	})
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-quit:
	case <-time.After(time.Second):
		t.Fatal("exit without admission hold did not quit")
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-quit:
		t.Fatal("second exit quit again")
	case <-time.After(50 * time.Millisecond):
	}
	if got := prepares.Load(); got != 1 {
		t.Fatalf("PrepareExit calls = %d, want 1", got)
	}
}

func TestNewAppWindowLifecycleExitPreparesOnce(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})
	quit := make(chan struct{}, 2)
	prompts := 0
	life := NewAppWindowLifecycle(app, WindowHostOptions{
		BackgroundSupported: false,
		UnMinimise:          func() {},
		Show:                func() {},
		Focus:               func() {},
		ConfirmExit: func(_ ExitConfirmation, decide func(bool)) {
			prompts++
			decide(true)
		},
		Quit: func() { quit <- struct{}{} },
	})
	if err := life.CloseMainWindow(); err != nil {
		t.Fatal(err)
	}
	if prompts != 1 {
		t.Fatalf("exit prompts = %d, want 1", prompts)
	}
	select {
	case <-quit:
	case <-time.After(3 * time.Second):
		t.Fatal("app exit did not quit after PrepareExit")
	}
	if !life.Quitting() {
		t.Fatal("app exit was not marked quitting")
	}
	if err := life.RequestAppExit(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-quit:
		t.Fatal("second app exit quit again")
	case <-time.After(200 * time.Millisecond):
	}
	if prompts != 1 {
		t.Fatalf("second exit opened another dialog: %d", prompts)
	}
}

func TestWindowControllerCapabilities(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})
	view, err := app.GetWindowCapabilities()
	if err != nil {
		t.Fatal(err)
	}
	if view.Available || view.BackgroundSupported {
		t.Fatalf("missing controller = %+v", view)
	}
	if err := app.CloseMainWindow(); err == nil || !strings.Contains(err.Error(), "当前环境不能关闭窗口或退出") {
		t.Fatalf("CloseMainWindow = %v", err)
	}
	if err := app.RequestAppExit(); err == nil || !strings.Contains(err.Error(), "当前环境不能关闭窗口或退出") {
		t.Fatalf("RequestAppExit = %v", err)
	}

	life, _ := newLifecycleHarness(t)
	app.SetWindowController(life)
	view, err = app.GetWindowCapabilities()
	if err != nil {
		t.Fatal(err)
	}
	if !view.Available || !view.BackgroundSupported {
		t.Fatalf("installed controller = %+v", view)
	}
}

func TestMailExitHintStaysQuietWithoutPending(t *testing.T) {
	if got := mailExitHint(MailExitSummary{}, nil); got != "" {
		t.Fatalf("empty summary = %q", got)
	}
	if got := mailExitHint(MailExitSummary{PendingCount: 2}, nil); !strings.Contains(got, "待发邮件：2") {
		t.Fatalf("pending = %q", got)
	}
	if got := mailExitHint(MailExitSummary{}, errors.New("mail unavailable")); !strings.Contains(got, "无法确认待发邮件") {
		t.Fatalf("error = %q", got)
	}
}
