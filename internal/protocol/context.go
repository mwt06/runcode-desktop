package protocol

// ProjectContextInfo is the workspace's project-instructions file (RUNCODE.md or
// AGENT.md), for viewing and editing.
type ProjectContextInfo struct {
	Path    string `json:"path"`    // absolute path (where a save writes); empty only when no workspace
	Name    string `json:"name"`    // basename shown in the UI
	Content string `json:"content"` // current file text ("" when the file doesn't exist yet)
	Exists  bool   `json:"exists"`  // whether the file exists on disk
}

// MemoryInfo is the agent's persistent memory, split by scope.
// The agent writes via Remember; the desktop also lets the user edit/delete entries.
type MemoryInfo struct {
	User    []string `json:"user"`
	Project []string `json:"project"`
}

// MemoryScope is user vs project memory.md.
type MemoryScope string

const (
	MemoryScopeUser    MemoryScope = "user"
	MemoryScopeProject MemoryScope = "project"
)

// SaveMemoryRequest replaces one scope's entry list (edit/delete from the memory page).
type SaveMemoryRequest struct {
	Scope   MemoryScope `json:"scope"`
	Entries []string    `json:"entries"`
}
