package browserautotool

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"gitlab.ouc-online.com.cn/aibase/agentloop/executil"
)

// SidecarDirEnv overrides where server.mjs lives.
const SidecarDirEnv = "RUNCODE_PW_SIDECAR_DIR"

var sidecarReadyTimeout = 30 * time.Second

// Driver is a Session backed by the Node Playwright sidecar (JSONL).
// Start is lazy on first Navigate/Snapshot.
type Driver struct {
	sidecarDir string
	nodeBin    string
	userData   string

	mu       sync.Mutex
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	stdout   *bufio.Scanner
	seq      atomic.Uint64
	pending  map[string]chan driverReply
	readErr  error
	started  bool
	closing  bool
	closed   bool
	runID    uint64
	readDone chan struct{}
}

type driverReply struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewDriver builds a not-yet-started sidecar session.
func NewDriver(sidecarDir, nodeBin, userData string) *Driver {
	return &Driver{
		sidecarDir: sidecarDir,
		nodeBin:    nodeBin,
		userData:   userData,
		pending:    make(map[string]chan driverReply),
	}
}

// Close implements Session (idempotent).
func (d *Driver) Close(ctx context.Context) error {
	d.mu.Lock()
	if d.closed || d.closing {
		d.mu.Unlock()
		return nil
	}
	cmd := d.cmd
	stdin := d.stdin
	started := d.started
	readDone := d.readDone
	d.closing = true
	d.mu.Unlock()

	if started {
		// Let the sidecar close its Playwright context before falling back to kill.
		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, _ = d.call(shutdownCtx, "shutdown", map[string]any{})
		cancel()
	}
	if stdin != nil {
		_ = stdin.Close()
	}
	if cmd != nil {
		if !waitForReader(readDone, 5*time.Second) {
			_ = killBrowserProcessTree(cmd)
			_ = waitForReader(readDone, 2*time.Second)
		}
	}
	d.mu.Lock()
	d.cmd = nil
	d.stdin = nil
	d.stdout = nil
	d.readDone = nil
	d.started = false
	d.closing = false
	d.closed = true
	d.mu.Unlock()
	return nil
}

func (d *Driver) Navigate(ctx context.Context, rawURL string) (NavigateResult, error) {
	if err := AllowURL(rawURL); err != nil {
		return NavigateResult{}, err
	}
	raw, err := d.call(ctx, "navigate", map[string]any{"url": rawURL})
	if err != nil {
		return NavigateResult{}, err
	}
	var res struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	}
	_ = json.Unmarshal(raw, &res)
	return NavigateResult{URL: res.URL, Title: res.Title}, nil
}

func (d *Driver) Snapshot(ctx context.Context, maxNodes int) (SnapshotResult, error) {
	args := map[string]any{}
	if maxNodes > 0 {
		args["maxNodes"] = maxNodes
	}
	raw, err := d.call(ctx, "snapshot", args)
	if err != nil {
		return SnapshotResult{}, err
	}
	var res struct {
		SnapshotID string `json:"snapshotId"`
		URL        string `json:"url"`
		Title      string `json:"title"`
		Truncated  bool   `json:"truncated"`
		BodyText   string `json:"bodyText"`
		Nodes      []struct {
			Ref     string `json:"ref"`
			Role    string `json:"role"`
			Name    string `json:"name"`
			Value   string `json:"value"`
			Enabled bool   `json:"enabled"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return SnapshotResult{}, coded(CodeInternal, err.Error())
	}
	out := SnapshotResult{
		SnapshotID: res.SnapshotID,
		URL:        res.URL,
		Title:      res.Title,
		Truncated:  res.Truncated,
		BodyText:   res.BodyText,
	}
	for _, n := range res.Nodes {
		out.Nodes = append(out.Nodes, SnapshotNode{
			Ref: n.Ref, Role: n.Role, Name: n.Name, Value: n.Value, Enabled: n.Enabled,
		})
	}
	return out, nil
}

func (d *Driver) Click(ctx context.Context, snapshotID, ref string) error {
	_, err := d.call(ctx, "click", map[string]any{"snapshotId": snapshotID, "ref": ref})
	return err
}

func (d *Driver) Type(ctx context.Context, snapshotID, ref, text string, clear bool) (TypeResult, error) {
	raw, err := d.call(ctx, "type", map[string]any{
		"snapshotId": snapshotID,
		"ref":        ref,
		"text":       text,
		"clear":      clear,
	})
	if err != nil {
		return TypeResult{}, err
	}
	var res struct {
		TypedChars int `json:"typedChars"`
	}
	_ = json.Unmarshal(raw, &res)
	if res.TypedChars == 0 && text != "" {
		res.TypedChars = utf8.RuneCountInString(text)
	}
	return TypeResult{TypedChars: res.TypedChars}, nil
}

func (d *Driver) call(ctx context.Context, op string, args map[string]any) (json.RawMessage, error) {
	if err := d.ensureStarted(ctx); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, coded(CodeCancelled, err.Error())
	}
	id := fmt.Sprintf("g%d", d.seq.Add(1))
	ch := make(chan driverReply, 1)
	d.mu.Lock()
	if d.closed || (d.closing && op != "shutdown") || d.stdin == nil {
		d.mu.Unlock()
		return nil, coded(CodeInternal, "浏览器驱动已关闭")
	}
	d.pending[id] = ch
	line, _ := json.Marshal(map[string]any{"id": id, "op": op, "args": args})
	_, err := d.stdin.Write(append(line, '\n'))
	d.mu.Unlock()
	if err != nil {
		return nil, coded(CodeInternal, "写入 sidecar 失败："+err.Error())
	}
	select {
	case <-ctx.Done():
		d.mu.Lock()
		delete(d.pending, id)
		d.mu.Unlock()
		return nil, coded(CodeCancelled, ctx.Err().Error())
	case rep, ok := <-ch:
		if !ok {
			return nil, coded(CodeInternal, "sidecar 已退出")
		}
		if !rep.OK {
			code, msg := CodeInternal, "sidecar error"
			if rep.Error != nil {
				if rep.Error.Code != "" {
					code = rep.Error.Code
				}
				if rep.Error.Message != "" {
					msg = rep.Error.Message
				}
			}
			return nil, coded(code, msg)
		}
		return rep.Result, nil
	}
}

func (d *Driver) ensureStarted(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || (d.closing && !d.started) {
		return coded(CodeInternal, "浏览器驱动已关闭")
	}
	if d.started {
		return d.readErr
	}
	dir, err := d.ensureSidecarDir(ctx)
	if err != nil {
		return err
	}
	d.sidecarDir = dir
	script := filepath.Join(dir, "server.mjs")
	node, err := ResolveNodeBin(d.nodeBin)
	if err != nil {
		return coded(CodeDependency, "找不到 node（请先安装 Node ≥20 或在设置页安装 Node 运行时）："+err.Error())
	}
	d.nodeBin = node
	userData := d.userData
	if userData == "" {
		userData = filepath.Join(os.TempDir(), fmt.Sprintf("runcode-pw-%d", os.Getpid()))
	}
	_ = os.MkdirAll(userData, 0o700)

	cmd := exec.CommandContext(context.Background(), node, script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"RUNCODE_PW_USER_DATA="+userData,
		"RUNCODE_PW_HEADLESS="+envOrHeadless(),
	)
	prepareBrowserProcess(cmd)
	executil.HideConsoleWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return coded(CodeInternal, err.Error())
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return coded(CodeInternal, err.Error())
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return coded(CodeDependency, "启动 sidecar 失败："+err.Error())
	}
	d.runID++
	runID := d.runID
	readDone := make(chan struct{})
	scanner := bufio.NewScanner(stdout)
	// Large snapshot lines.
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)
	d.cmd = cmd
	d.stdin = stdin
	d.stdout = scanner
	d.readDone = readDone
	d.started = true
	d.readErr = nil

	readyCh := make(chan error, 1)
	go d.readLoop(readyCh, readDone, runID, cmd, scanner)

	select {
	case <-ctx.Done():
		d.stopFailedStart(cmd, stdin, readDone)
		return coded(CodeCancelled, ctx.Err().Error())
	case err := <-readyCh:
		if err != nil {
			d.stopFailedStart(cmd, stdin, readDone)
			return err
		}
		return nil
	case <-time.After(sidecarReadyTimeout):
		d.stopFailedStart(cmd, stdin, readDone)
		return coded(CodeTimeout, "等待 sidecar ready 超时")
	}
}

func (d *Driver) stopFailedStart(cmd *exec.Cmd, stdin io.WriteCloser, readDone <-chan struct{}) {
	if stdin != nil {
		_ = stdin.Close()
	}
	_ = killBrowserProcessTree(cmd)
	_ = waitForReader(readDone, 5*time.Second)
	d.cmd = nil
	d.stdin = nil
	d.stdout = nil
	d.readDone = nil
	d.started = false
}

func waitForReader(done <-chan struct{}, timeout time.Duration) bool {
	if done == nil {
		return true
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

func (d *Driver) ensureSidecarDir(ctx context.Context) (string, error) {
	if d.sidecarDir != "" && sidecarReady(d.sidecarDir) {
		return d.sidecarDir, nil
	}
	dir, err := EnsureSidecar(ctx)
	if err != nil {
		return "", err
	}
	if !sidecarReady(dir) {
		return "", coded(CodeDependency, "sidecar 自动配置后仍不完整："+dir)
	}
	return dir, nil
}

func envOrHeadless() string {
	if v := os.Getenv("RUNCODE_PW_HEADLESS"); v != "" {
		return v
	}
	return "0" // headed by default
}

func (d *Driver) readLoop(readyCh chan<- error, done chan<- struct{}, runID uint64, cmd *exec.Cmd, scanner *bufio.Scanner) {
	readySent := false
	sendReady := func(err error) {
		if !readySent {
			readySent = true
			readyCh <- err
		}
	}
	for scanner.Scan() {
		line := scanner.Bytes()
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(line, &probe); err != nil {
			continue
		}
		if typ, ok := probe["type"]; ok {
			var t string
			_ = json.Unmarshal(typ, &t)
			if t == "ready" {
				sendReady(nil)
				continue
			}
		}
		var env struct {
			ID string `json:"id"`
			driverReply
		}
		if err := json.Unmarshal(line, &env); err != nil {
			continue
		}
		if env.ID == "" {
			continue
		}
		d.mu.Lock()
		ch := d.pending[env.ID]
		delete(d.pending, env.ID)
		d.mu.Unlock()
		if ch != nil {
			ch <- env.driverReply
		}
	}
	err := scanner.Err()
	if err == nil {
		err = io.EOF
	}
	_ = cmd.Wait()
	close(done)
	sendReady(coded(CodeInternal, "sidecar stdout 结束："+err.Error()))
	d.mu.Lock()
	if d.runID == runID {
		d.readErr = coded(CodeInternal, "sidecar stdout 结束："+err.Error())
		d.started = false
		d.cmd = nil
		d.stdin = nil
		d.stdout = nil
		d.readDone = nil
		for id, ch := range d.pending {
			close(ch)
			delete(d.pending, id)
		}
	}
	d.mu.Unlock()
}
