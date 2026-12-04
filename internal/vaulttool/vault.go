// Package vaulttool implements offer_vault_save：把登录凭据写入本机保险箱。
//
// 两种入口同一工具：
//   - 对话里已有密码：传 secret（须为近期用户原文片段）+ url/username；
//   - 对话里没有密码：省略 secret，只传 url（与可选 username），由弹窗收密。
//
// 模型只传 url / username / secret；name 与 envKey 由宿主派生。
package vaulttool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gitlab.ouc-online.com.cn/aibase/agentloop/tool"
)

// Name is the wire name the model calls.
const Name = "offer_vault_save"

// Offer is one proposed vault entry (login row).
type Offer struct {
	URL      string
	Username string
	Secret   string // empty → UI collects password
}

// Offerer is the desktop side: validate, prompt the user, save.
type Offerer interface {
	OfferVaultSave(ctx context.Context, sessionID string, offer Offer) (string, error)
}

type input struct {
	URL      string `json:"url"`
	Username string `json:"username"`
	Secret   string `json:"secret"`
}

// Tool is offer_vault_save.
type Tool struct{ offer Offerer }

// New returns the tool backed by offer.
func New(offer Offerer) tool.Tool { return Tool{offer: offer} }

func (Tool) Name() string { return Name }

func (Tool) InputPresentation() tool.InputPresentation {
	return tool.InputPresentation{PrimaryField: "url"}
}

func (Tool) Description() string {
	return `Propose saving one login credential into the local password vault (user confirms in-app).

Pass only url, username, and optionally secret. Do NOT invent name/envKey — the host derives them. One call = one site login. Do NOT put the username into secret.

Two modes:
- Chat already contains the password: pass secret as the exact substring from a recent user message, plus url/username when known.
- Chat has no password: omit secret, pass url (required). The app dialog collects the password; never put it in tool args.

After success the host injects into this session's Bash env when possible. Refer to 【本机凭据：NAME】 and do not repeat plaintext. If inject was skipped, call use_vault_env.`
}

func (Tool) InputSchema() tool.Schema {
	return tool.Schema{
		Type: tool.SchemaTypeObject,
		Properties: map[string]tool.Schema{
			"url": {
				Type:        tool.SchemaTypeString,
				Description: `Website or server, e.g. "http://127.0.0.1:8765/". Required when secret is omitted.`,
			},
			"username": {
				Type:        tool.SchemaTypeString,
				Description: "Login username (not the password).",
			},
			"secret": {
				Type:        tool.SchemaTypeString,
				Description: "Exact password/key from a recent user message. Omit when the user must type it in the dialog.",
			},
		},
		AdditionalProperties: false,
	}
}

func (Tool) IsConcurrencySafe() bool { return false }

func (t Tool) Run(ctx context.Context, raw json.RawMessage, tc *tool.Context, _ chan<- tool.Event) (tool.Result, error) {
	in, err := parse(raw)
	if err != nil {
		return softErr(err.Error())
	}
	if t.offer == nil {
		return softErr("本机会话未启用密码保险箱提议工具")
	}
	sessionID := ""
	if tc != nil {
		sessionID = tc.SessionID
	}
	out, err := t.offer.OfferVaultSave(ctx, sessionID, in)
	if err != nil {
		return softErr(err.Error())
	}
	return tool.Result{Content: []tool.ResultContent{{Type: tool.ResultContentTypeText, Text: out}}}, nil
}

func parse(raw json.RawMessage) (Offer, error) {
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		return Offer{}, fmt.Errorf("invalid offer_vault_save input: %w", err)
	}
	o := Offer{
		URL:      strings.TrimSpace(in.URL),
		Username: strings.TrimSpace(in.Username),
		Secret:   in.Secret,
	}
	if o.Secret == "" {
		if o.URL == "" {
			return Offer{}, errors.New("缺密收密时 url 必填；若对话已有密码请传 secret")
		}
		return o, nil
	}
	if o.Username != "" && o.Secret == o.Username {
		return Offer{}, errors.New("secret 必须是密码，不能是用户名；请把登录名放在 username")
	}
	if o.URL == "" {
		return Offer{}, errors.New("请提供 url（网站或服务器）")
	}
	return o, nil
}

func softErr(msg string) (tool.Result, error) {
	return tool.Result{
		IsError: true,
		Content: []tool.ResultContent{{Type: tool.ResultContentTypeText, Text: msg}},
	}, nil
}
