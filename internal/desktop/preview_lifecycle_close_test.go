package desktop

import (
	"context"
	"errors"
	"testing"
	"time"

	engine "gitlab.ouc-online.com.cn/aibase/agentloop"
	"gitlab.ouc-online.com.cn/aibase/agentloop/host"

	desktopproto "github.com/wt68/runcode/internal/protocol"
)

// closeFailSession refuses engine Close so the desktop entry stays open.
type closeFailSession struct {
	*fakeHostSession
}

func (s *closeFailSession) Close(context.Context) error {
	return errors.New("close refused")
}

func newCloseFailApp(t *testing.T) (*App, *recordingSink, string, *sessionEntry) {
	t.Helper()
	ws := t.TempDir()
	appSink := &recordingSink{}
	a := newWithBuild(appSink, func(cfg engine.Config, _ engine.Options) (host.Session, error) {
		fake := newFakeHostSession()
		fake.id, fake.cwd = cfg.SessionID, cfg.CWD
		return &closeFailSession{fake}, nil
	})
	id, _, err := a.mgr.Create(context.Background(), engine.Config{CWD: ws, Model: "fixture", PermissionMode: "safe"})
	if err != nil {
		t.Fatal(err)
	}
	e := focusOn(a, id, ws)
	events := &recordingSink{}
	a.mu.Lock()
	e.emit = events.Emit
	a.config.Model = "fixture"
	a.workspace = ws
	a.mu.Unlock()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.mgr.CloseAll(ctx)
	})
	return a, events, id, e
}

func previewLifecyclePhases(s *recordingSink) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, ev := range s.events {
		if ev.name != desktopproto.EventPreviewLifecycle {
			continue
		}
		payload, ok := ev.data.(desktopproto.PreviewLifecycle)
		if !ok {
			out = append(out, "bad-payload")
			continue
		}
		out = append(out, payload.Phase)
	}
	return out
}

func TestPreviewLifecycleFollowsSuccessfulClose(t *testing.T) {
	ws := t.TempDir()
	a, id := previewFixture(t, ws)
	events := &recordingSink{}
	a.mu.Lock()
	e := a.sessions[id]
	e.emit = events.Emit
	a.mu.Unlock()
	if err := a.closeEntryHeld(context.Background(), e, false); err != nil {
		t.Fatal(err)
	}
	phases := previewLifecyclePhases(events)
	if len(phases) != 2 || phases[0] != "invalidating" || phases[1] != "closed" {
		t.Fatalf("successful close emitted %v, want [invalidating closed]", phases)
	}
}

func TestPreviewStaysOpenWhenCloseFails(t *testing.T) {
	a, events, _, e := newCloseFailApp(t)
	err := a.closeEntryHeld(context.Background(), e, false)
	if err == nil {
		t.Fatal("close must fail when the engine refuses it")
	}
	a.mu.Lock()
	closed := e.closed
	a.mu.Unlock()
	if closed {
		t.Fatal("failed close marked the desktop entry closed")
	}
	if phases := previewLifecyclePhases(events); len(phases) != 0 {
		t.Fatalf("failed close emitted preview lifecycle %v; a still-open session must stay unblocked", phases)
	}
}

func TestPreviewReloadDoesNotCloseLiveSession(t *testing.T) {
	a, events, id, e := newCloseFailApp(t)
	reloaded, err := a.ReloadMCPServers()
	if reloaded || err == nil {
		t.Fatalf("reload = (%v, %v), want failure while the old session is still open", reloaded, err)
	}
	a.mu.Lock()
	closed := e.closed
	live := a.entryLocked(id)
	a.mu.Unlock()
	if closed || live == nil || live.closed {
		t.Fatal("failed reload closed a session the engine refused to close")
	}
	if phases := previewLifecyclePhases(events); len(phases) != 0 {
		t.Fatalf("failed reload emitted preview lifecycle %v; closed would block preview on a live session", phases)
	}
}
