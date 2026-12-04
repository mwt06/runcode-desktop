package desktop

// 会话级保险箱 → Bash ToolEnv 注入。
//
// engine.Config.ToolEnv 的 map 引用会挂到会话工具上下文；保险箱只在非并发工具确认后
// 原地增删本会话条目，关闭会话时删除本会话注入的键。只注入密码对应的一个环境变量。

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wt68/runcode/internal/protocol"
)

const vaultEnvTimeout = 5 * time.Minute

var (
	errVaultEnvCanceled = errors.New("用户取消了环境变量注入")
	errVaultEnvTimeout  = errors.New("等待确认注入超时")
	errVaultEnvMissing  = errors.New("保险箱中没有该凭据或无法解密")
	errVaultEnvNoLive   = errors.New("本会话工具环境尚未就绪，请重新打开会话后再试")
)

type vaultEnvBroker struct {
	prompt *vaultPromptBroker[bool]
}

func newVaultEnvBroker(emit func(string, any)) *vaultEnvBroker {
	return &vaultEnvBroker{
		prompt: newVaultPromptBroker(
			emit,
			protocol.EventVaultEnvRequest,
			protocol.EventVaultEnvDone,
			vaultEnvTimeout,
			errVaultEnvTimeout,
			errVaultEnvCanceled,
			func(accept bool) bool { return accept },
		),
	}
}

func (b *vaultEnvBroker) ask(ctx context.Context, sessionID string, view protocol.VaultEntryView, envKey string) error {
	id := randomID()
	_, err := b.prompt.ask(ctx, id, protocol.VaultEnvRequest{
		ID: id, SessionID: sessionID, Name: view.Name,
		URL: view.URL, Username: view.Username, EnvKey: envKey,
	})
	return err
}

func (b *vaultEnvBroker) answer(id string, accept bool) {
	b.prompt.answer(id, accept)
}

type vaultEnvUser struct{ app *App }

func (v vaultEnvUser) UseVaultEnv(ctx context.Context, sessionID, nameOrURL string) (string, error) {
	a := v.app
	if a == nil || a.vaultEnv == nil {
		return "", errors.New("保险箱环境注入通道未就绪")
	}
	nameOrURL = strings.TrimSpace(nameOrURL)
	if nameOrURL == "" {
		return "", errors.New("name 或 url 必填")
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		sessionID = a.liveSessionIDOrEmpty()
	}
	view, err := a.lookupVaultView(nameOrURL)
	if err != nil {
		return "", err
	}
	envKey, err := vaultEnvKeyForView(view)
	if err != nil {
		return "", err
	}
	if err := a.vaultEnv.ask(ctx, sessionID, view, envKey); err != nil {
		return "", err
	}
	if err := a.grantVaultEnv(sessionID, view.Name); err != nil {
		return "", err
	}
	return fmt.Sprintf("已将凭据 %s 注入本会话 Bash 环境变量 $%s。模型看不到明文；新开会话不会自动继承。", view.Name, envKey), nil
}

func (a *App) AnswerVaultEnv(id string) error {
	if a == nil || a.vaultEnv == nil {
		return wireError(errors.New("保险箱环境注入通道未就绪"))
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return wireError(errors.New("缺少请求 id"))
	}
	a.vaultEnv.answer(id, true)
	return nil
}

func (a *App) CancelVaultEnv(id string) error {
	if a == nil || a.vaultEnv == nil {
		return wireError(errors.New("保险箱环境注入通道未就绪"))
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return wireError(errors.New("缺少请求 id"))
	}
	a.vaultEnv.answer(id, false)
	return nil
}

func (a *App) lookupVaultView(nameOrURL string) (protocol.VaultEntryView, error) {
	cfg := loadRawConfig()
	idx, err := findVaultByEndpoint(cfg.VaultEntries, nameOrURL)
	if err != nil {
		return protocol.VaultEntryView{}, err
	}
	if idx < 0 {
		return protocol.VaultEntryView{}, errVaultEnvMissing
	}
	return vaultEntryView(cfg.VaultEntries[idx]), nil
}

func (a *App) loadVaultPlaintext(name string) (plain string, err error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errVaultEnvMissing
	}
	cfg := loadRawConfig()
	idx := findVaultByNameCI(cfg.VaultEntries, name, "")
	if idx < 0 {
		return "", errVaultEnvMissing
	}
	plain, ok := unprotectSecret(cfg.VaultEntries[idx].ValueProtected)
	if !ok || plain == "" {
		return "", errVaultEnvMissing
	}
	return plain, nil
}

// grantVaultEnv decrypts entry name into the session's live ToolEnv map (in-place).
func (a *App) grantVaultEnv(sessionID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errVaultEnvMissing
	}
	plain, err := a.loadVaultPlaintext(name)
	if err != nil {
		return err
	}

	cfg := loadRawConfig()
	idx := findVaultByNameCI(cfg.VaultEntries, name, "")
	if idx < 0 {
		return errVaultEnvMissing
	}
	envKey, err := vaultEnvKeyForEntry(cfg.VaultEntries[idx])
	if err != nil {
		return err
	}
	for i, e := range cfg.VaultEntries {
		if i == idx {
			continue
		}
		otherKey, err := vaultEnvKeyForEntry(e)
		if err != nil {
			continue
		}
		if strings.EqualFold(envKey, otherKey) {
			return fmt.Errorf("环境变量名 %s 已被凭据 %s 占用", envKey, e.Name)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	e := a.entryLocked(sessionID)
	if e == nil || e.closed {
		return errVaultEnvNoLive
	}
	if e.toolEnvLive == nil {
		return errVaultEnvNoLive
	}
	if e.vaultEnvKeys == nil {
		e.vaultEnvKeys = map[string]struct{}{}
	}
	if _, owned := e.vaultEnvKeys[envKey]; !owned {
		if _, occupied := e.toolEnvLive[envKey]; occupied {
			return fmt.Errorf("环境变量 %s 已被本会话占用，保险箱不会覆盖它", envKey)
		}
	}
	e.toolEnvLive[envKey] = plain
	e.vaultEnvKeys[envKey] = struct{}{}
	e.vaultEnvRevoke = false
	return nil
}

func (a *App) clearAllVaultInjects() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.sessions {
		if e == nil {
			continue
		}
		if e.turnActive && !e.closed {
			if len(e.vaultEnvKeys) > 0 {
				e.vaultEnvRevoke = true
			}
			continue
		}
		a.clearVaultInjectLocked(e)
		e.vaultEnvRevoke = false
	}
}

func (a *App) clearVaultInjectLocked(e *sessionEntry) {
	if e == nil || e.toolEnvLive == nil {
		return
	}
	for k := range e.vaultEnvKeys {
		delete(e.toolEnvLive, k)
	}
	e.vaultEnvKeys = nil
	e.vaultEnvRevoke = false
}
