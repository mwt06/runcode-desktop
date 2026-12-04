//go:build kylin

// 银河麒麟 V10 专用外壳，跑在 Wails v2 上。
//
// 为什么要单独一份：V10 的 WebKitGTK 只有 4.0 这个 ABI（基础版 2.28.1，打过 2403
// 更新的是 2.38.6），而 Wails v3 只有 4.1 与 6.0 两条路径，连它的 gtk3 老路走的也是
// 4.1；v3 还调用了 webkit_web_view_evaluate_javascript，那是 WebKitGTK 2.40 才引入的
// 函数。Wails v2 相反：它**默认**就编译到 webkit2gtk-4.0，用的二十个 WebKit 函数
// 全是老接口（JS 执行走的是 run_javascript），所以 V10 上能编译能跑。
//
// 共用的东西比分开的多：引擎、internal/desktop 那一整套业务逻辑、以及整个前端都
// 原样复用，两份外壳只差这一个文件。构建走 -tags kylin，v3 那份在 main.go 上挂了
// !kylin。go.mod 同时 require v2 与 v3，实测无依赖冲突；只有被编进去的那一套会进
// 二进制。
//
// 与主线的三处功能差异，都是 v2 的模型决定的，不是没做完：
//
//  1. 单窗口。v2 没有多窗口，录音窗因此不建——而录音采集本来就只有 Windows 有
//     （internal/audio 在别处是空实现），所以 Linux 上不损失任何已有能力。
//     RecorderWindow 的三个方法照旧绑上去，一律返回「本平台不支持」，让前端按既有
//     的失败路径优雅降级，而不是调用一个不存在的方法。
//  2. 无边框窗口保留，标题栏仍由前端自绘。
//  3. 拖放文件：v2 靠 options 里的 DragAndDrop 开启，语义与 v3 的 EnableFileDrop 一致。
package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"os"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/wt68/runcode/cmd/runcode-desktop/internal/audio"
	"github.com/wt68/runcode/internal/desktop"
)

//go:embed all:frontend/dist
var kylinAssets embed.FS

// 窗口尺寸，单位是界面设计用的 CSS 像素。
//
// 之所以要单独拎出来：整页放大之后窗口里放得下的 CSS 像素是「物理像素 / 倍数」，
// 所以 zoom_kylin.go 要按同一个倍数把这四个值放大回去，否则 150% 缩放下这个
// 1280 宽的窗口只剩 853 CSS 像素，低于界面 1024 的设计下限，一开预览面板就塌。
const (
	winWidth     = 1280
	winHeight    = 820
	winMinWidth  = 1024
	winMinHeight = 680
)

// kylinSink 把桌面核心的事件转给前端。
//
// 与 v3 那版的关键差异：v2 的事件必须带 runtime ctx，而 ctx 要等 OnStartup 才拿得到。
// 在那之前发生的 emit 只能丢掉——这也是 v3 把 App 提前给出来所修掉的那个问题。
// 实践上无碍：核心要到 Startup 之后才开始产生事件。
type kylinSink struct {
	mu  sync.RWMutex
	ctx context.Context
}

func (s *kylinSink) setCtx(ctx context.Context) {
	s.mu.Lock()
	s.ctx = ctx
	s.mu.Unlock()
}

func (s *kylinSink) Emit(event string, data any) {
	s.mu.RLock()
	ctx := s.ctx
	s.mu.RUnlock()
	if ctx != nil {
		wruntime.EventsEmit(ctx, event, data)
	}
}

// kylinDialog 实现 desktop.Dialoger，用 v2 的原生对话框。
type kylinDialog struct {
	mu  sync.RWMutex
	ctx context.Context
}

func (d *kylinDialog) setCtx(ctx context.Context) {
	d.mu.Lock()
	d.ctx = ctx
	d.mu.Unlock()
}

func (d *kylinDialog) get() context.Context {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.ctx
}

func (d *kylinDialog) PickFile(title string) (string, error) {
	ctx := d.get()
	if ctx == nil {
		return "", nil
	}
	return wruntime.OpenFileDialog(ctx, wruntime.OpenDialogOptions{
		Title:   title,
		Filters: []wruntime.FileFilter{{DisplayName: "SKILL.md / Markdown", Pattern: "SKILL.md;*.md"}},
	})
}

func (d *kylinDialog) PickFolder(title, defaultDir string) (string, error) {
	ctx := d.get()
	if ctx == nil {
		return "", nil
	}
	return wruntime.OpenDirectoryDialog(ctx, wruntime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: defaultDir,
	})
}

func (d *kylinDialog) PickImage(title string) (string, error) {
	ctx := d.get()
	if ctx == nil {
		return "", nil
	}
	return wruntime.OpenFileDialog(ctx, wruntime.OpenDialogOptions{
		Title: title,
		Filters: []wruntime.FileFilter{
			{DisplayName: "图片 (png, jpg, gif, webp)", Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.webp"},
		},
	})
}

// kylinQuit 实现 desktop.Quitter。版本更新装完要用它退出。
type kylinQuit struct {
	mu  sync.RWMutex
	ctx context.Context
}

func newKylinWindowLifecycle(deskApp *desktop.App, dlg *kylinDialog, quit *kylinQuit) *desktop.WindowLifecycle {
	confirm := func(prompt desktop.ExitConfirmation, decide func(bool)) {
		ctx := dlg.get()
		if ctx == nil {
			decide(false)
			return
		}
		result, err := wruntime.MessageDialog(ctx, wruntime.MessageDialogOptions{
			Type: wruntime.QuestionDialog, Title: "退出" + brandTitle, Message: prompt.Message,
			Buttons: []string{"取消", "退出"}, DefaultButton: "取消", CancelButton: "取消",
		})
		decide(err == nil && result == "退出")
	}
	report := func(err error) {
		ctx := dlg.get()
		if ctx == nil || err == nil {
			return
		}
		_, _ = wruntime.MessageDialog(ctx, wruntime.MessageDialogOptions{
			Type: wruntime.ErrorDialog, Title: "窗口操作失败", Message: err.Error(), Buttons: []string{"确定"},
		})
	}
	return desktop.NewAppWindowLifecycle(deskApp, desktop.WindowHostOptions{
		BackgroundSupported: false,
		Hide: func() error {
			ctx := dlg.get()
			if ctx == nil {
				return errors.New("窗口上下文尚未就绪")
			}
			wruntime.WindowHide(ctx)
			return nil
		},
		UnMinimise: func() {},
		Show: func() {
			if ctx := dlg.get(); ctx != nil {
				wruntime.WindowShow(ctx)
			}
		},
		Focus: func() {
			if ctx := dlg.get(); ctx != nil {
				wruntime.WindowShow(ctx)
			}
		},
		ConfirmExit: confirm,
		Quit:        quit.Quit,
		ReportError: report,
	})
}

func (q *kylinQuit) setCtx(ctx context.Context) {
	q.mu.Lock()
	q.ctx = ctx
	q.mu.Unlock()
}

func (q *kylinQuit) Quit() {
	q.mu.RLock()
	ctx := q.ctx
	q.mu.RUnlock()
	if ctx != nil {
		wruntime.Quit(ctx)
	}
}

// RecorderWindow 在这份外壳里是**明确的不支持**，不是没实现完。
//
// v2 只有一个窗口，开不出第二个;而录音采集在非 Windows 上本来就是空实现
// （internal/audio 的 stub_other.go），所以这里不损失任何原本可用的能力。
// 三个方法照旧绑给前端并返回错误——前端调用它们时走的是既有的失败提示路径，
// 比调用一个根本不存在的绑定方法（那会是一条看不懂的运行时错误）体面得多。
type RecorderWindow struct{}

var errNoRecorderWindow = errors.New("本平台不支持独立的录音窗")

func (r *RecorderWindow) Show() error          { return errNoRecorderWindow }
func (r *RecorderWindow) Hide() error          { return errNoRecorderWindow }
func (r *RecorderWindow) SetMode(string) error { return errNoRecorderWindow }

func main() {
	// 更新看门模式必须排在最前，理由同 v3 那份：它是同一个二进制的另一副面孔，
	// 一旦走到下面的单实例锁那里，轻则静默退出（没人拉起新版本），重则把用户真正
	// 那次启动挡在门外。
	if desktop.IsUpdateWatch(os.Args) {
		os.Exit(desktop.RunUpdateWatch(os.Args))
	}
	// sudo 的密码助手模式：sudo 要密码时会把本二进制当成 askpass 拉起来（见
	// internal/desktop/askpass.go）。与看门模式同理必须排在最前——走到单实例锁那里，
	// 它会被当成"又开了一个窗口"，把焦点让给主窗后退出，sudo 于是永远拿不到密码。
	if desktop.IsAskpass() {
		os.Exit(desktop.RunAskpass(os.Args))
	}
	if handled, err := printBuildInfo(os.Args, os.Stdout); handled {
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	// 关掉 WebKit 的加速合成，否则麒麟 V10 上**界面整个画不出来**。
	//
	// 症状极具欺骗性：窗口建出来了（纯白）、WebKitWebProcess 正常起来、终端里除了
	// GTK 的几条无关告警什么都没有、JS 的错误钩子也一声不吭——看上去和"资源根本没
	// 送到 WebView"完全一样，实际上文档加载与脚本执行都是好的，只是合成后的画面
	// 没有被呈现出来。真机实测（V10 SP1、2403 的 Wayland 会话、arm64）：单独设
	// GDK_BACKEND=x11 **无效**，只有这一条管用。
	//
	// 代价是合成走软件路径，滚动与动画会钝一些。对这个以文字为主的界面可以接受，
	// 而"看得见"与"快一点"之间没什么可犹豫的。
	//
	// 只在 V10 这份外壳里设。V11 走 v3 那条，WebKitGTK 与图形栈都更新，不受影响。
	// 用户显式设过就不覆盖——有人要在别的机器上试硬件合成，留这个口子。
	if os.Getenv("WEBKIT_DISABLE_COMPOSITING_MODE") == "" {
		_ = os.Setenv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
	}

	// Wayland 会话下固定走 XWayland。两个理由，都是 2026-09-20 在 V10 SP1 2403 的
	// Wayland 会话上实测的：
	//
	//  1. **双标题栏**。窗口是无边框的（Frameless，标题栏由前端自绘），GTK 也确实
	//     声明了不要装饰（_MOTIF_WM_HINTS 的 decorations 位是 0），可 UKUI 的
	//     kwin_wayland 仍会在上面再画一条系统标题栏，图标还是个通用齿轮。同一台机器
	//     同一个二进制，换到 XWayland 就只有一条，正常。
	//  2. **系统缩放被忽略**。GTK 的 Wayland 后端不读 Xft.dpi（那是 X 的资源库），
	//     gdk_screen_get_resolution 返回 96，于是 zoom_kylin.go 算出来的倍数恒为 1，
	//     150% 的系统缩放对这个应用完全不生效——界面比同屏的其它应用小一圈。
	//     走 XWayland 才拿得到 Xft.dpi=144，整页放大那条链路才真正起作用。
	//
	// 守卫两条：用户显式设过 GDK_BACKEND 就不覆盖；DISPLAY 为空说明这台机器压根没有
	// XWayland，硬指 x11 会让应用起不来，那种情况下宁可留着双标题栏。
	// 纯 X11 会话本来就没有 WAYLAND_DISPLAY，这里不会动它。
	if os.Getenv("GDK_BACKEND") == "" && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") != "" {
		_ = os.Setenv("GDK_BACKEND", "x11")
	}

	sink := &kylinSink{}
	dlg := &kylinDialog{}
	quit := &kylinQuit{}

	deskApp := desktop.New(sink)
	deskApp.SetDialoger(dlg)
	deskApp.SetQuitter(quit)
	windowLife := newKylinWindowLifecycle(deskApp, dlg, quit)

	// 麒麟是 Linux，麦克风与系统声音（PulseAudio 的 monitor 源）都录得到，所以这里
	// 与 v3 那份一样要把采集实现注进去。拿不到不算致命：没跑 PulseAudio 的环境下
	// 录音入口会置灰，其余功能照常。
	if capt, err := audio.New(); err != nil {
		log.Printf("runcode-desktop: 录音采集不可用: %v", err)
	} else {
		deskApp.SetCapturer(capt)
	}

	dist, err := fs.Sub(kylinAssets, "frontend/dist")
	if err != nil {
		log.Fatalf("runcode-desktop: 定位前端产物: %v", err)
	}

	err = wails.Run(&options.App{
		Title:     brandTitle,
		Width:     winWidth,
		Height:    winHeight,
		MinWidth:  winMinWidth,
		MinHeight: winMinHeight,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: dist,
		},
		// 单实例锁按品牌分，语义与 v3 那份一致：共用一把会让不同品牌互相挡住启动。
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: brandID,
			// 再次启动时把已经开着的窗口叫回来。麒麟没有托盘，但单实例锁仍会把后一次
			// 启动交出去；没有这次还原，用户看到的就是「双击了没反应」。
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				_ = windowLife.RestoreMainWindow()
			},
		},
		// 拖文件进输入框。v2 这边靠它开启，对应 v3 的 EnableFileDrop；前端那套
		// data-file-drop-target 的判定是同一份代码，不用改。
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		Linux: &linux.Options{
			// 无边框窗口下仍要让窗口管理器按普通应用对待。
			WindowIsTranslucent: false,
			ProgramName:         brandTitle,
		},
		OnStartup: func(ctx context.Context) {
			// 系统缩放不是 100% 时，WebKitGTK 只放大文字不放大布局（字比框大，按钮
			// 折行、标题截断）。换成整页放大，并把窗口按同一倍数放大，见 zoom_kylin.go。
			scheduleWebviewZoomFix(winWidth, winHeight, winMinWidth, winMinHeight)
			sink.setCtx(ctx)
			dlg.setCtx(ctx)
			quit.setCtx(ctx)
			deskApp.SetWindowController(windowLife)
			deskApp.Startup()
		},
		// 麒麟没有托盘，关闭即退出；仍先经同一生命周期确认。
		// 取消时返回 true 拦下关闭；确认后 Quitting 立即为 true，返回 false 允许系统退出。
		// 收尾仍在退出前完成：v2 在 Linux 上是先 gtk_main_quit、主循环停了才调 OnShutdown，
		// 那时窗口已经不会重绘。确认退出后 PrepareExit 由生命周期与 OnShutdown 共用，只跑一次。
		OnBeforeClose: func(ctx context.Context) bool {
			if windowLife.Quitting() {
				return false
			}
			if err := windowLife.RequestAppExit(); err != nil {
				_, _ = wruntime.MessageDialog(ctx, wruntime.MessageDialogOptions{
					Type: wruntime.ErrorDialog, Title: "无法退出", Message: err.Error(), Buttons: []string{"确定"},
				})
				return true
			}
			return !windowLife.Quitting()
		},
		// 兜底：万一有哪条路绕过了 OnBeforeClose，这里补做一次；已经做过的话
		// PrepareExit 直接返回同一个结果，不会重复收尾，也不会再等满时限。
		OnShutdown: func(context.Context) {
			deskApp.PrepareExit(desktop.ExitTimeout)
		},
		Bind: []any{
			deskApp,
			&RecorderWindow{},
		},
	})
	if err != nil {
		log.Fatalf("runcode-desktop: %v", err)
	}
}
