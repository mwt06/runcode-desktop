package desktop

import (
	"context"
	"strings"
	"testing"
	"time"

	"gitlab.ouc-online.com.cn/aibase/agentloop/host"
	"gitlab.ouc-online.com.cn/aibase/agentloop/turn"
)

func (s *fakeHostSession) RunQuestion(ctx context.Context, input turn.UserInput) (turn.Result, error) {
	if input.OnPersisted != nil {
		input.OnPersisted(nil)
	}
	return s.RunTurn(ctx, input.Text)
}

func (s *fakeHostSession) InjectQuestion(turn.UserInput) error { return nil }

func TestSubmitQuestionRedactsStoredVaultSecret(t *testing.T) {
	isolateConfigDir(t)
	const secret = "vault-question-marker-NOT-REAL"
	if _, ok := protectSecret(secret); !ok {
		t.Skip("本机无法 protectSecret")
	}

	app, _, built := newParallelApp(t)
	defer func() { _ = app.mgr.CloseAll(context.Background()) }()
	id, sess := openParallelSession(t, app, built)

	if _, err := app.SaveVaultEntry(SaveVaultEntryRequest{
		Name:   "SITE_LOGIN",
		URL:    "http://127.0.0.1:8765/",
		EnvKey: "VAULT_SITE_LOGIN",
		Value:  secret,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SubmitQuestion(SubmitQuestionRequest{
		SessionID: id,
		Text:      "请用 " + secret + " 登录",
	}); err != nil {
		t.Fatal(err)
	}

	select {
	case text := <-sess.started:
		if strings.Contains(text, secret) {
			t.Fatalf("SubmitQuestion leaked the stored secret to the model: %q", text)
		}
		if !strings.Contains(text, "【本机凭据：SITE_LOGIN】") {
			t.Fatalf("SubmitQuestion did not preserve a vault marker: %q", text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("question turn did not start")
	}

	app.mu.Lock()
	raw := app.sessions[id].lastUserTextRaw
	app.mu.Unlock()
	if !strings.Contains(raw, secret) {
		t.Fatalf("raw user text was not retained for offer_vault_save validation: %q", raw)
	}
	close(sess.release)
}

func TestInjectFallbackRedactsStoredVaultSecret(t *testing.T) {
	isolateConfigDir(t)
	const secret = "vault-inject-marker-NOT-REAL"
	if _, ok := protectSecret(secret); !ok {
		t.Skip("本机无法 protectSecret")
	}

	app, _, built := newParallelApp(t)
	defer func() { _ = app.mgr.CloseAll(context.Background()) }()
	id, sess := openParallelSession(t, app, built)
	sess.injectErr = host.ErrNoActiveTurn
	if _, err := app.SaveVaultEntry(SaveVaultEntryRequest{
		Name:   "INJECT_LOGIN",
		URL:    "http://127.0.0.1:8765/",
		EnvKey: "VAULT_INJECT_LOGIN",
		Value:  secret,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.InjectMessage(id, "请用 "+secret+" 登录"); err != nil {
		t.Fatal(err)
	}

	select {
	case text := <-sess.started:
		if strings.Contains(text, secret) {
			t.Fatalf("inject fallback leaked the stored secret to the model: %q", text)
		}
		if !strings.Contains(text, "【本机凭据：INJECT_LOGIN】") {
			t.Fatalf("inject fallback did not preserve a vault marker: %q", text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("inject fallback did not start a turn")
	}
	app.mu.Lock()
	raw := app.sessions[id].lastUserTextRaw
	app.mu.Unlock()
	if !strings.Contains(raw, secret) {
		t.Fatalf("inject fallback lost raw text needed to validate offer_vault_save: %q", raw)
	}
	close(sess.release)
}

func TestCloseEntryClearsRawUserText(t *testing.T) {
	app, _, built := newParallelApp(t)
	defer func() { _ = app.mgr.CloseAll(context.Background()) }()
	id, sess := openParallelSession(t, app, built)
	close(sess.release)

	app.mu.Lock()
	e := app.sessions[id]
	e.lastUserTextRaw = "vault-close-marker-NOT-REAL"
	app.mu.Unlock()
	if err := app.closeEntryHeld(context.Background(), e, false); err != nil {
		t.Fatal(err)
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	if e.lastUserTextRaw != "" {
		t.Fatalf("closed session retained raw user text: %q", e.lastUserTextRaw)
	}
}

func TestVaultRevokeWaitsForRunningTurn(t *testing.T) {
	app, _, built := newParallelApp(t)
	defer func() { _ = app.mgr.CloseAll(context.Background()) }()
	id, sess := openParallelSession(t, app, built)
	close(sess.release)

	live := map[string]string{"VAULT_SITE_LOGIN": "vault-revoke-marker-NOT-REAL"}
	app.mu.Lock()
	e := app.sessions[id]
	e.turnActive = true
	e.toolEnvLive = live
	e.vaultEnvKeys = map[string]struct{}{"VAULT_SITE_LOGIN": {}}
	app.mu.Unlock()

	app.clearAllVaultInjects()
	app.mu.Lock()
	_, stillPresent := live["VAULT_SITE_LOGIN"]
	pending := e.vaultEnvRevoke
	app.mu.Unlock()
	if !stillPresent || !pending {
		t.Fatalf("revoke mutated a running session map: present=%v pending=%v", stillPresent, pending)
	}

	app.noteTurnDone(id)
	app.mu.Lock()
	defer app.mu.Unlock()
	if _, ok := live["VAULT_SITE_LOGIN"]; ok {
		t.Fatal("revoked vault env survived turn end")
	}
	if e.vaultEnvRevoke {
		t.Fatal("pending revoke flag was not cleared")
	}
}
