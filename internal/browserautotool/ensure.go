package browserautotool

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gitlab.ouc-online.com.cn/aibase/agentloop/executil"
)

var ensureMu sync.Mutex

// EnsureSidecar returns a directory with server.mjs + playwright installed.
// Prefer an already-ready tree (EXE-adjacent / env / install dir / source);
// otherwise materialize embedded scripts under UserConfigDir and run npm ci.
func EnsureSidecar(ctx context.Context) (string, error) {
	ensureMu.Lock()
	defer ensureMu.Unlock()

	if dir, err := ResolveSidecarDir(); err == nil && sidecarReady(dir) {
		return dir, nil
	}

	installDir, err := DefaultSidecarInstallDir()
	if err != nil {
		return "", coded(CodeDependency, "无法确定 sidecar 安装目录："+err.Error())
	}
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return "", coded(CodeDependency, "创建 sidecar 安装目录失败："+err.Error())
	}
	if err := materializeSidecar(installDir); err != nil {
		return "", coded(CodeDependency, "写出 sidecar 脚本失败："+err.Error())
	}
	if sidecarReady(installDir) {
		return installDir, nil
	}
	if err := npmCI(ctx, installDir); err != nil {
		return "", err
	}
	if !sidecarReady(installDir) {
		return "", coded(CodeDependency, "sidecar 自动配置后仍缺少 playwright 模块："+installDir)
	}
	return installDir, nil
}

// DefaultSidecarInstallDir is <UserConfigDir>/runcode/browser-sidecar.
func DefaultSidecarInstallDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return "", fmt.Errorf("UserConfigDir: %w", err)
	}
	return filepath.Join(base, "runcode", "browser-sidecar"), nil
}

func sidecarReady(dir string) bool {
	if dir == "" {
		return false
	}
	if st, err := os.Stat(filepath.Join(dir, "server.mjs")); err != nil || st.IsDir() {
		return false
	}
	module := filepath.Join(dir, "node_modules", "playwright")
	if st, err := os.Stat(filepath.Join(module, "package.json")); err != nil || st.IsDir() {
		return false
	}
	for _, entry := range []string{
		filepath.Join(module, "index.mjs"),
		filepath.Join(module, "index.js"),
	} {
		if st, err := os.Stat(entry); err == nil && !st.IsDir() {
			if st, err := os.Stat(filepath.Join(dir, "node_modules", "playwright-core", "package.json")); err == nil && !st.IsDir() {
				return true
			}
			return false
		}
	}
	return false
}

func materializeSidecar(dir string) error {
	for _, name := range []string{"server.mjs", "package.json", "package-lock.json"} {
		data, err := fs.ReadFile(sidecarEmbed, "sidecar/"+name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func npmCI(ctx context.Context, dir string) error {
	node, err := ResolveNodeBin("")
	if err != nil {
		return coded(CodeDependency, "自动配置 sidecar 需要 Node.js："+err.Error())
	}
	npm, err := resolveNPM(node)
	if err != nil {
		return coded(CodeDependency, "找不到 npm："+err.Error())
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, npm, "ci", "--omit=dev")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"NPM_CONFIG_FETCH_TIMEOUT=120000",
		"NPM_CONFIG_FETCH_RETRIES=3",
	)
	executil.HideConsoleWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := string(out)
		if len(msg) > 800 {
			msg = msg[len(msg)-800:]
		}
		return coded(CodeDependency, fmt.Sprintf("自动安装 sidecar 依赖失败（npm ci）：%v；输出尾部：%s", err, msg))
	}
	return nil
}

// ResolveNodeBin finds node for the sidecar (PATH, then app runtime packs).
func ResolveNodeBin(explicit string) (string, error) {
	if explicit != "" {
		if st, err := os.Stat(explicit); err == nil && !st.IsDir() {
			return explicit, nil
		}
		if p, err := exec.LookPath(explicit); err == nil {
			return p, nil
		}
	}
	names := []string{"node"}
	if runtime.GOOS == "windows" {
		names = []string{"node.exe", "node"}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	for _, p := range runtimeNodeBins() {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("未找到 node；请安装 Node.js ≥20，或在设置页安装 Node 运行时")
}

func resolveNPM(nodeBin string) (string, error) {
	dir := filepath.Dir(nodeBin)
	if runtime.GOOS == "windows" {
		for _, name := range []string{"npm.cmd", "npm.exe", "npm"} {
			p := filepath.Join(dir, name)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
		if p, err := exec.LookPath("npm.cmd"); err == nil {
			return p, nil
		}
	}
	if p, err := exec.LookPath("npm"); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("与 node 同目录或 PATH 中无 npm")
}

func runtimeNodeBins() []string {
	var out []string
	for _, baseFn := range []func() (string, error){os.UserCacheDir, os.UserConfigDir} {
		base, err := baseFn()
		if err != nil || base == "" {
			continue
		}
		root := filepath.Join(base, "runcode", "runtimes", "node")
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil {
				return nil
			}
			want := "node"
			if runtime.GOOS == "windows" {
				want = "node.exe"
			}
			if d.Name() == want && !d.IsDir() {
				out = append(out, path)
				return fs.SkipDir
			}
			return nil
		})
	}
	return out
}

// ResolveSidecarDir finds an existing sidecar tree (no network).
// Order: RUNCODE_PW_SIDECAR_DIR → <exe>/sidecar → install dir → source next to this package.
func ResolveSidecarDir() (string, error) {
	if v := os.Getenv(SidecarDirEnv); v != "" {
		return filepath.Clean(v), nil
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "sidecar"))
	}
	if install, err := DefaultSidecarInstallDir(); err == nil {
		candidates = append(candidates, install)
	}
	if _, thisFile, _, ok := runtime.Caller(0); ok && thisFile != "" {
		candidates = append(candidates, filepath.Join(filepath.Dir(thisFile), "sidecar"))
	}
	tried := make([]string, 0, len(candidates))
	for _, c := range candidates {
		script := filepath.Join(c, "server.mjs")
		tried = append(tried, script)
		if st, err := os.Stat(script); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("无法定位 sidecar（将尝试自动配置）。已尝试：%s", strings.Join(tried, "; "))
}
