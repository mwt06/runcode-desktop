package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveMemoryReplacesUserScope(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})

	info, err := app.SaveMemory(SaveMemoryRequest{
		Scope:   MemoryScopeUser,
		Entries: []string{"  先结论  ", "", "喵开头"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.User) != 2 || info.User[0] != "先结论" || info.User[1] != "喵开头" {
		t.Fatalf("user = %#v", info.User)
	}

	info, err = app.SaveMemory(SaveMemoryRequest{
		Scope:   MemoryScopeUser,
		Entries: []string{"只留这一条"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.User) != 1 || info.User[0] != "只留这一条" {
		t.Fatalf("after replace: %#v", info.User)
	}
	dir, _ := os.UserConfigDir()
	raw, err := os.ReadFile(filepath.Join(dir, "runcode", "memory.md")) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "- 只留这一条\n") {
		t.Fatalf("file = %q", raw)
	}
	if strings.Contains(string(raw), "喵开头") {
		t.Fatal("old entry must be gone")
	}
}

func TestSaveMemoryProjectRequiresWorkspace(t *testing.T) {
	isolateConfigDir(t)
	app := New(&recordingSink{})
	_, err := app.SaveMemory(SaveMemoryRequest{Scope: MemoryScopeProject, Entries: []string{"x"}})
	if err == nil || !strings.Contains(err.Error(), "工作区") {
		t.Fatalf("err = %v", err)
	}

	ws := t.TempDir()
	app.mu.Lock()
	app.workspace = ws
	app.mu.Unlock()
	info, err := app.SaveMemory(SaveMemoryRequest{Scope: MemoryScopeProject, Entries: []string{"项目约定"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Project) != 1 || info.Project[0] != "项目约定" {
		t.Fatalf("project = %#v", info.Project)
	}
}
