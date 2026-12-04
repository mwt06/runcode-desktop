package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	engine "gitlab.ouc-online.com.cn/aibase/agentloop"
	"gitlab.ouc-online.com.cn/aibase/agentloop/host"
)

func TestPersonalizationContentPromptUsesNewTerms(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})
	ws := t.TempDir()
	sctx := host.SessionContext{
		ID:       "sess_personalization_content_terms",
		Approver: host.NewAsyncApprover(func(string, any) {}, ws),
		Emit:     func(string, any) {},
	}
	cfg := engine.Config{CWD: ws, PermissionMode: "interactive"}
	var opts engine.Options
	app.configureSession(sctx, &cfg, &opts)

	for _, want := range []string{"个性化内容", "全局个性化", "当前工作区个性化"} {
		if !strings.Contains(opts.MainSystemPromptAppend, want) {
			t.Fatalf("MainSystemPromptAppend missing %q:\n%s", want, opts.MainSystemPromptAppend)
		}
	}
	for _, old := range []string{"记忆", "用户记忆", "项目记忆", "记忆库"} {
		if strings.Contains(opts.MainSystemPromptAppend, old) {
			t.Fatalf("MainSystemPromptAppend still contains old term %q:\n%s", old, opts.MainSystemPromptAppend)
		}
	}
}

func TestInjectedRuntimeEnvironmentPromptUsesPersonalizationContentTerminology(t *testing.T) {
	got := promptSection([]string{"- Python 3.12 is ready."})
	for _, want := range []string{
		"supersedes older notes",
		"for example in saved personalization content",
		"missing or unusable interpreters",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("runtime environment prompt missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(strings.ToLower(got), "memory") {
		t.Fatalf("runtime environment prompt still uses legacy terminology:\n%s", got)
	}
}

func TestInjectedPrivilegePromptUsesPersonalizationContentTerminology(t *testing.T) {
	got := privilegePrompt()
	for _, want := range []string{
		"supersedes older notes",
		"for example in saved personalization content",
		"saying sudo is refused",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("privilege prompt missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(strings.ToLower(got), "memory") {
		t.Fatalf("privilege prompt still uses legacy terminology:\n%s", got)
	}
}

func TestPersonalizationContentErrorsAvoidOldTerms(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		run  func() error
		want string
	}{
		{
			name: "no active workspace",
			run: func() error {
				_, err := memoryScopePath(MemoryScopeProject, "", t.TempDir())
				return err
			},
			want: "没有活动工作区，无法保存当前工作区个性化内容",
		},
		{
			name: "directory creation failure",
			run: func() error {
				return writeMemoryFile(filepath.Join(blocker, "nested", "memory.md"), []string{"preference"})
			},
			want: "创建个性化内容目录失败",
		},
		{
			name: "invalid scope",
			run: func() error {
				_, err := memoryScopePath(MemoryScope("invalid"), t.TempDir(), t.TempDir())
				return err
			},
			want: "个性化内容范围无效",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			if err == nil {
				t.Fatalf("error = nil, want text containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want text containing %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "记忆") {
				t.Fatalf("error still contains old term: %q", err)
			}
		})
	}
}

func TestPersonalizationContentPromptStillDefinesSaveConsent(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})
	ws := t.TempDir()
	sctx := host.SessionContext{
		ID:       "sess_personalization_content_consent",
		Approver: host.NewAsyncApprover(func(string, any) {}, ws),
		Emit:     func(string, any) {},
	}
	cfg := engine.Config{CWD: ws, PermissionMode: "interactive"}
	var opts engine.Options
	app.configureSession(sctx, &cfg, &opts)

	for _, want := range []string{
		"用户明确要求以后沿用、设为偏好、保存为个性化内容、下次也这样",
		"出现稳定偏好或约定但用户没有要求保存",
		"先复述并询问",
		"同意后再保存，禁止先保存后询问",
	} {
		if !strings.Contains(opts.MainSystemPromptAppend, want) {
			t.Fatalf("MainSystemPromptAppend missing consent rule %q:\n%s", want, opts.MainSystemPromptAppend)
		}
	}
}
