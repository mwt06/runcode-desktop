package protocol

// 密码保险箱 wire 类型与事件（本机元数据；密文不进列表投影）。

// VaultEntryView 是保险箱条目的公开投影。
//
// 密文只属于本机配置；列表只返回元数据。从未把 value / valueProtected 放进本结构。
// 无 URL 时 Url 填 Name（展示用），Name 仍供脱敏标记与工具引用。
type VaultEntryView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Username  string `json:"username,omitempty"`
	Notes     string `json:"notes,omitempty"`
	EnvKey    string `json:"envKey,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
	HasValue  bool   `json:"hasValue"`
}

// VaultList 是 ListVaultEntries 的返回值。
type VaultList struct {
	Entries []VaultEntryView `json:"entries"`
}

// VaultSettingsView 是保险箱设置 Tab 的只读视图（无条目密文）。
type VaultSettingsView struct {
	// OfferSave（文案：提示保存密码和密钥）为真时允许 offer_vault_save 弹窗。
	OfferSave     bool          `json:"offerSave"`
	SecretStorage SecretStorage `json:"secretStorage"`
}

// SaveVaultEntryRequest 新建或更新一条保险箱记录。
//
// Id 为空表示新建；非空表示编辑该 id。
// Value 为空且为编辑时表示保留旧密文，不表示清空。
// 新建时 Value 必填。
// Url 必填（展示用）；Name 可空，由服务端从 Url 派生。
// EnvKey 可空，空则派生 VAULT_<NAME>。
type SaveVaultEntryRequest struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Notes    string `json:"notes,omitempty"`
	EnvKey   string `json:"envKey,omitempty"`
	Value    string `json:"value,omitempty"`
}

// DeleteVaultEntryRequest 按 id 删除一条。
type DeleteVaultEntryRequest struct {
	ID string `json:"id"`
}

// SaveVaultSettingsRequest 写入保险箱设置开关。
type SaveVaultSettingsRequest struct {
	OfferSave bool `json:"offerSave"`
}

// --- offer_vault_save（含缺密收密）---

// EventVaultOfferRequest 是一次「存入保险箱」确认（对话已有密或弹窗收密）。
const EventVaultOfferRequest = "vault:offer_request"

// EventVaultOfferDone 撤回一次提议（已答、取消或超时）。
const EventVaultOfferDone = "vault:offer_done"

// VaultOfferRequest 发给前端的确认载荷（从不携带密码明文）。
// 模型只提供 url/username[/secret]；备注可由用户在弹窗补写。
type VaultOfferRequest struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	URL       string `json:"url"`
	Username  string `json:"username,omitempty"`
	// NeedsPassword 为真时，用户必须在弹窗输入密码；为假时密码已在宿主 pending（来自对话）。
	NeedsPassword bool `json:"needsPassword"`
}

// VaultOfferDone 撤回一次请求。
type VaultOfferDone struct {
	ID string `json:"id"`
}

// AnswerVaultOfferRequest 用户确认保存时带回的可编辑字段。
// Password 仅在 NeedsPassword 时必填；对话已捕获的密码仍以服务端 pending 为准。
type AnswerVaultOfferRequest struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Notes    string `json:"notes,omitempty"`
	Password string `json:"password,omitempty"`
}

// --- use_vault_env ---

// EventVaultEnvRequest 是一次「注入本会话环境变量」确认。
const EventVaultEnvRequest = "vault:env_request"

// EventVaultEnvDone 撤回一次注入确认。
const EventVaultEnvDone = "vault:env_done"

// VaultEnvRequest 发给前端（无明文）。只注入密码对应的一个环境变量。
type VaultEnvRequest struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	URL       string `json:"url,omitempty"`
	Username  string `json:"username,omitempty"`
	EnvKey    string `json:"envKey"`
}

// VaultEnvDone 撤回一次请求。
type VaultEnvDone struct {
	ID string `json:"id"`
}
