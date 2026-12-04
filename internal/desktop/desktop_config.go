package desktop

import "github.com/wt68/runcode/internal/protocol"

// desktopConfig 是兼容旧 JSON 的私有存储模型，不是前端命令。
type desktopConfig struct {
	ModelContexts   []protocol.ModelContextPreference `json:"modelContexts,omitempty"`
	Vision          protocol.VisionSettings           `json:"vision,omitempty"`
	VisionRevision  uint64                            `json:"visionRevision,omitempty"`
	CWD             string                            `json:"cwd"`
	Provider        string                            `json:"provider"`
	Model           string                            `json:"model"`
	CustomModelName string                            `json:"customModelName,omitempty"`
	TenantID        string                            `json:"tenantId"`
	BaseURL         string                            `json:"baseURL"`
	APIKey          string                            `json:"apiKey"`
	AuthToken       string                            `json:"authToken"`
	// 加密列只在后端落盘/解密，公共视图没有对应字段。
	APIKeyProtected    string `json:"apiKeyProtected,omitempty"`
	AuthTokenProtected string `json:"authTokenProtected,omitempty"`
	PermissionMode     string `json:"permissionMode"`
	ReasoningScenario  string `json:"reasoningScenario"`
	ThinkingEffort     string `json:"thinkingEffort"`
	HarmJudgeModel     string `json:"harmJudgeModel"`
	HarmJudgeVotes     int    `json:"harmJudgeVotes"`
	Resume             string `json:"resume"`
	Continue           bool   `json:"continue"`
	// 这些字段不属于启动请求，启动保存必须在原配置上保留它们。
	RecentWorkspaces []string      `json:"recentWorkspaces,omitempty"`
	CustomModels     []CustomModel `json:"customModels,omitempty"`
	WebProxy         string        `json:"webProxy,omitempty"`
	SkipLogin        bool          `json:"skipLogin,omitempty"`
	ContextAudit     bool          `json:"contextAudit,omitempty"`
	// VaultEntries 用户级密码保险箱。密文只属于本机配置；列表只返回元数据。
	// 旧文件无此字段视为空列表。配置读取或解析失败不得当作空配置覆盖原文件。
	VaultEntries []vaultEntry `json:"vaultEntries,omitempty"`
	// VaultOfferSave 控制是否允许 offer_vault_save 弹窗（提示保存密码和密钥）。
	// nil 表示默认开启（true）。不再用于 Composer 发送前启发式。
	VaultOfferSave *bool `json:"vaultOfferSave,omitempty"`
}

// vaultEntry 是 desktop.json 私有落盘形态；valueProtected 永不进入 protocol 视图。
type vaultEntry struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	URL            string `json:"url,omitempty"`
	Username       string `json:"username,omitempty"`
	Notes          string `json:"notes,omitempty"`
	EnvKey         string `json:"envKey,omitempty"` // Bash 注入变量名；空则派生 VAULT_<NAME>
	ValueProtected string `json:"valueProtected,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
}

func configFromRequest(req StartSessionRequest) desktopConfig {
	return desktopConfig{
		CWD:               req.CWD,
		Provider:          req.Provider,
		Model:             req.Model,
		CustomModelName:   req.CustomModelName,
		TenantID:          req.TenantID,
		BaseURL:           req.BaseURL,
		APIKey:            req.APIKey,
		AuthToken:         req.AuthToken,
		PermissionMode:    req.PermissionMode,
		ReasoningScenario: req.ReasoningScenario,
		ThinkingEffort:    req.ThinkingEffort,
		HarmJudgeModel:    req.HarmJudgeModel,
		HarmJudgeVotes:    req.HarmJudgeVotes,
		Resume:            req.Resume,
		Continue:          req.Continue,
	}
}

// startRequest 仅供后端接线，凭据解密不经过前端。
func (cfg desktopConfig) startRequest() StartSessionRequest {
	cfg = unprotectConfigSecrets(cfg)
	return StartSessionRequest{
		CWD:               cfg.CWD,
		Provider:          cfg.Provider,
		Model:             cfg.Model,
		CustomModelName:   cfg.CustomModelName,
		TenantID:          cfg.TenantID,
		BaseURL:           cfg.BaseURL,
		APIKey:            cfg.APIKey,
		AuthToken:         cfg.AuthToken,
		PermissionMode:    cfg.PermissionMode,
		ReasoningScenario: cfg.ReasoningScenario,
		ThinkingEffort:    cfg.ThinkingEffort,
		HarmJudgeModel:    cfg.HarmJudgeModel,
		HarmJudgeVotes:    cfg.HarmJudgeVotes,
		Resume:            cfg.Resume,
		Continue:          cfg.Continue,
	}
}

func (cfg desktopConfig) view() SettingsView {
	return SettingsView{
		CWD:               cfg.CWD,
		Provider:          cfg.Provider,
		Model:             cfg.Model,
		CustomModelName:   cfg.CustomModelName,
		TenantID:          cfg.TenantID,
		BaseURL:           cfg.BaseURL,
		PermissionMode:    cfg.PermissionMode,
		ReasoningScenario: cfg.ReasoningScenario,
		ThinkingEffort:    cfg.ThinkingEffort,
		HarmJudgeModel:    cfg.HarmJudgeModel,
		HarmJudgeVotes:    cfg.HarmJudgeVotes,
		RecentWorkspaces:  cfg.RecentWorkspaces,
		WebProxy:          cfg.WebProxy,
		SkipLogin:         cfg.SkipLogin,
		ContextAudit:      cfg.ContextAudit,
	}
}
