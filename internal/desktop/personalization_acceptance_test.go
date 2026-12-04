package desktop

import (
	"strings"
	"testing"

	engine "gitlab.ouc-online.com.cn/aibase/agentloop"
	"gitlab.ouc-online.com.cn/aibase/agentloop/host"
)

func TestSavedPersonalizationReachesNewSessionMainSystemPrompt(t *testing.T) {
	isolateConfigDir(t)
	prompts := make(chan string, 2)
	app := newWithBuild(&recordingSink{}, func(cfg engine.Config, opts engine.Options) (host.Session, error) {
		prompts <- opts.MainSystemPromptAppend
		session := newFakeHostSession()
		session.id, session.cwd = cfg.SessionID, cfg.CWD
		return session, nil
	})
	t.Cleanup(func() {
		for _, id := range app.mgr.List() {
			_ = app.CloseSession(id)
		}
	})

	if _, err := app.SavePersonalizationSettings(PersonalizationSettings{
		Style:         PersonalizationStyleProfessional,
		Emoji:         PersonalizationLevelReduced,
		HeadingsLists: PersonalizationLevelEnhanced,
	}); err != nil {
		t.Fatalf("SavePersonalizationSettings() error = %v", err)
	}

	startSession := func() string {
		t.Helper()
		if _, err := app.StartSession(StartSessionRequest{
			CWD:            t.TempDir(),
			Provider:       "openai",
			Model:          "acceptance",
			PermissionMode: "safe",
		}); err != nil {
			t.Fatalf("StartSession() error = %v", err)
		}
		return <-prompts
	}

	styledPrompt := startSession()
	for _, want := range []string{
		"## 回复个性化",
		"专业可靠",
		"不使用 emoji",
		"较长或分点内容使用清晰标题和小节",
		"个性化内容",
		"全局个性化",
		"当前工作区个性化",
	} {
		if !strings.Contains(styledPrompt, want) {
			t.Fatalf("MainSystemPromptAppend missing %q:\n%s", want, styledPrompt)
		}
	}
	assertNoLegacyPersonalizationTerms(t, styledPrompt)

	if _, err := app.SavePersonalizationSettings(defaultPersonalizationSettings()); err != nil {
		t.Fatalf("SavePersonalizationSettings(defaults) error = %v", err)
	}
	defaultPrompt := startSession()
	if strings.Contains(defaultPrompt, "## 回复个性化") {
		t.Fatalf("all-default MainSystemPromptAppend contains reply personalization section:\n%s", defaultPrompt)
	}
	for _, want := range []string{"个性化内容", "全局个性化", "当前工作区个性化"} {
		if !strings.Contains(defaultPrompt, want) {
			t.Fatalf("all-default MainSystemPromptAppend missing %q:\n%s", want, defaultPrompt)
		}
	}
	assertNoLegacyPersonalizationTerms(t, defaultPrompt)
}

func assertNoLegacyPersonalizationTerms(t *testing.T, prompt string) {
	t.Helper()
	for _, old := range []string{"记忆", "用户记忆", "项目记忆", "记忆库", "长期记忆"} {
		if strings.Contains(prompt, old) {
			t.Fatalf("MainSystemPromptAppend still contains legacy term %q:\n%s", old, prompt)
		}
	}
}
