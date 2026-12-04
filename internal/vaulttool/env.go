package vaulttool

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gitlab.ouc-online.com.cn/aibase/agentloop/tool"
)

// UseEnv is the wire name for session-scoped Bash env injection.
const UseEnv = "use_vault_env"

// EnvUser grants a vault entry into the session ToolEnv after confirm.
type EnvUser interface {
	UseVaultEnv(ctx context.Context, sessionID, nameOrURL string) (string, error)
}

type envInput struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// EnvTool is use_vault_env.
type EnvTool struct{ user EnvUser }

// NewEnv returns the use_vault_env tool.
func NewEnv(user EnvUser) tool.Tool { return EnvTool{user: user} }

func (EnvTool) Name() string { return UseEnv }

func (EnvTool) InputPresentation() tool.InputPresentation {
	return tool.InputPresentation{PrimaryField: "name"}
}

func (EnvTool) Description() string {
	return `Inject one local-vault credential into this session's Bash tool environment (ToolEnv/ShellEnv) after the user confirms.

Pass the credential name or url. You never receive the plaintext. After success, scripts can read the password env var. This does not mean login already succeeded — only that the variable is available to Bash in this session.`
}

func (EnvTool) InputSchema() tool.Schema {
	return tool.Schema{
		Type: tool.SchemaTypeObject,
		Properties: map[string]tool.Schema{
			"name": {Type: tool.SchemaTypeString, Description: `Registered credential name, e.g. "site_127_0_0_1_8765".`},
			"url":  {Type: tool.SchemaTypeString, Description: "Website or server URL to match if name omitted."},
		},
		AdditionalProperties: false,
	}
}

func (EnvTool) IsConcurrencySafe() bool { return false }

func (t EnvTool) Run(ctx context.Context, raw json.RawMessage, tc *tool.Context, _ chan<- tool.Event) (tool.Result, error) {
	var in envInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return softErr(fmt.Sprintf("invalid use_vault_env input: %v", err))
	}
	key := strings.TrimSpace(in.Name)
	if key == "" {
		key = strings.TrimSpace(in.URL)
	}
	if key == "" {
		return softErr("name 或 url 必填")
	}
	if t.user == nil {
		return softErr("保险箱环境注入通道未就绪")
	}
	sessionID := ""
	if tc != nil {
		sessionID = tc.SessionID
	}
	out, err := t.user.UseVaultEnv(ctx, sessionID, key)
	if err != nil {
		return softErr(err.Error())
	}
	return tool.Result{Content: []tool.ResultContent{{Type: tool.ResultContentTypeText, Text: out}}}, nil
}
