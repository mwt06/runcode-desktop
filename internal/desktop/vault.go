package desktop

import (
	"errors"
	"fmt"
	"net"
	neturl "net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wt68/runcode/internal/protocol"
)

// 密码保险箱：用户级本机凭据存储。
//
// 密文只属于本机配置；列表只返回元数据。未提供新值表示保留旧密文，不表示清空。
// 系统无法保护新值或配置写入失败时，保留旧条目并报错；不得降级为明文保存。
//
// 工具路径保存成功后会尝试注入本会话 ToolEnv；use_vault_env 仍可对已存条目再次确认注入。

const (
	vaultNameMaxLen  = 64
	vaultURLMaxLen   = 500
	vaultNotesMaxLen = 200
	vaultUserMaxLen  = 200
)

var vaultNameRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

// env keys that must never be overwritten by vault inject.
var vaultEnvKeyBlacklist = map[string]struct{}{
	"PATH": {}, "PATHEXT": {}, "SYSTEMROOT": {}, "WINDIR": {},
	"HOME": {}, "USERPROFILE": {}, "APPDATA": {}, "LOCALAPPDATA": {},
	"TEMP": {}, "TMP": {}, "COMSPEC": {}, "SYSTEMDRIVE": {}, "PROGRAMDATA": {},
	"SHELL": {}, "USER": {}, "USERNAME": {}, "LOGNAME": {}, "PWD": {}, "OLDPWD": {},
	"TERM": {}, "LANG": {}, "LC_ALL": {},
	"LD_LIBRARY_PATH": {}, "LD_PRELOAD": {}, "DYLD_LIBRARY_PATH": {}, "DYLD_INSERT_LIBRARIES": {},
	"PYTHONPATH": {}, "PYTHONHOME": {},
	"SSL_CERT_FILE": {}, "SSL_CERT_DIR": {}, "REQUESTS_CA_BUNDLE": {}, "CURL_CA_BUNDLE": {},
	"HTTP_PROXY": {}, "HTTPS_PROXY": {}, "ALL_PROXY": {}, "NO_PROXY": {},
	"http_proxy": {}, "https_proxy": {}, "all_proxy": {}, "no_proxy": {},
	"SUDO_ASKPASS": {}, "SSH_ASKPASS": {}, "DISPLAY": {}, "DBUS_SESSION_BUS_ADDRESS": {},
}

func vaultOfferSaveEnabled(cfg desktopConfig) bool {
	// 设置页「提示保存密码和密钥」：nil → 默认开启。
	if cfg.VaultOfferSave == nil {
		return true
	}
	return *cfg.VaultOfferSave
}

func vaultEntryURL(e vaultEntry) string {
	if u := strings.TrimSpace(e.URL); u != "" {
		return u
	}
	return e.Name
}

func vaultEntryView(e vaultEntry) protocol.VaultEntryView {
	v := protocol.VaultEntryView{
		ID:        e.ID,
		Name:      e.Name,
		URL:       vaultEntryURL(e),
		Username:  e.Username,
		Notes:     e.Notes,
		EnvKey:    strings.TrimSpace(e.EnvKey),
		UpdatedAt: e.UpdatedAt,
		HasValue:  e.ValueProtected != "",
	}
	if v.EnvKey == "" {
		v.EnvKey = deriveVaultEnvKey(v.Name)
	}
	return v
}

func effectiveVaultEnvKey(v protocol.VaultEntryView) string {
	if k := strings.TrimSpace(v.EnvKey); k != "" {
		return k
	}
	return deriveVaultEnvKey(v.Name)
}

func vaultEnvKeyForView(v protocol.VaultEntryView) (string, error) {
	envKey := effectiveVaultEnvKey(v)
	if err := validateVaultEnvKey(envKey); err != nil {
		return "", err
	}
	return envKey, nil
}

func vaultEnvKeyForEntry(e vaultEntry) (string, error) {
	return vaultEnvKeyForView(vaultEntryView(e))
}

func deriveVaultEnvKey(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	b.WriteString("VAULT_")
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToUpper(r))
		default:
			b.WriteByte('_')
		}
	}
	out := b.String()
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	out = strings.Trim(out, "_")
	if out == "" || out == "VAULT" {
		out = "VAULT_SECRET"
	}
	if len(out) > vaultNameMaxLen {
		out = out[:vaultNameMaxLen]
	}
	return out
}

func validateVaultEnvKey(key string) error {
	key = strings.TrimSpace(key)
	if err := validateVaultName(key); err != nil {
		return fmt.Errorf("环境变量名无效: %w", err)
	}
	if _, bad := vaultEnvKeyBlacklist[key]; bad {
		return fmt.Errorf("环境变量名 %s 不允许被保险箱覆盖", key)
	}
	upper := strings.ToUpper(key)
	if _, bad := vaultEnvKeyBlacklist[upper]; bad {
		return fmt.Errorf("环境变量名 %s 不允许被保险箱覆盖", key)
	}
	return nil
}

func normalizeVaultEnvKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", nil
	}
	if err := validateVaultEnvKey(key); err != nil {
		return "", err
	}
	return key, nil
}

func projectVaultList(entries []vaultEntry) protocol.VaultList {
	out := make([]protocol.VaultEntryView, 0, len(entries))
	for _, e := range entries {
		out = append(out, vaultEntryView(e))
	}
	return protocol.VaultList{Entries: out}
}

func validateVaultName(name string) error {
	if name == "" {
		return errors.New("凭据名称不能为空")
	}
	if len(name) > vaultNameMaxLen || !vaultNameRE.MatchString(name) {
		return errors.New("凭据名称须为字母/下划线开头的标识符（最多 64 字符，仅字母数字下划线）")
	}
	return nil
}

func normalizeVaultURL(url string) (string, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return "", errors.New("网站或服务器地址不能为空")
	}
	if utf8.RuneCountInString(url) > vaultURLMaxLen {
		return "", fmt.Errorf("地址最多 %d 个字符", vaultURLMaxLen)
	}
	candidate := url
	if !strings.Contains(candidate, "://") {
		candidate = "http://" + candidate
	}
	if parsed, err := neturl.Parse(candidate); err == nil && parsed.Hostname() != "" {
		if parsed.User != nil {
			return "", errors.New("地址中不能包含用户名或密码，请分别填写 username 与 secret")
		}
		for key := range parsed.Query() {
			if sensitiveVaultURLKey(key) {
				return "", fmt.Errorf("地址参数 %s 可能包含凭据，请把密钥放入密码字段", key)
			}
		}
	}
	return url, nil
}

func sensitiveVaultURLKey(key string) bool {
	key = strings.ToLower(key)
	for _, part := range []string{
		"password", "passwd", "token", "authorization", "secret",
		"api_key", "apikey", "credential", "cookie", "private_key",
	} {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}

func normalizeVaultNotes(notes string) (string, error) {
	if utf8.RuneCountInString(notes) > vaultNotesMaxLen {
		return "", fmt.Errorf("备注最多 %d 个字符", vaultNotesMaxLen)
	}
	return notes, nil
}

func normalizeVaultUsername(user string) (string, error) {
	if utf8.RuneCountInString(user) > vaultUserMaxLen {
		return "", fmt.Errorf("用户名最多 %d 个字符", vaultUserMaxLen)
	}
	return user, nil
}

// deriveVaultName 从 URL 生成 shell 安全标识符；冲突时由调用方加后缀。
func deriveVaultName(url string) string {
	s := strings.TrimSpace(url)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	var b strings.Builder
	b.WriteString("site_")
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteByte('_')
		}
	}
	out := b.String()
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	out = strings.Trim(out, "_")
	if out == "" || out == "site" {
		out = "site_entry"
	}
	if !strings.HasPrefix(out, "site") {
		out = "site_" + out
	}
	if len(out) > vaultNameMaxLen {
		out = out[:vaultNameMaxLen]
	}
	if !vaultNameRE.MatchString(out) {
		out = "site_entry"
	}
	return out
}

func uniqueVaultName(entries []vaultEntry, base, skipID string) string {
	name := base
	for n := 2; findVaultByNameCI(entries, name, skipID) >= 0; n++ {
		suffix := fmt.Sprintf("_%d", n)
		trim := vaultNameMaxLen - len(suffix)
		if trim < 1 {
			trim = 1
		}
		root := base
		if len(root) > trim {
			root = root[:trim]
		}
		name = root + suffix
	}
	return name
}

func findVaultByID(entries []vaultEntry, id string) int {
	for i, e := range entries {
		if e.ID == id {
			return i
		}
	}
	return -1
}

func findVaultByNameCI(entries []vaultEntry, name string, skipID string) int {
	want := strings.ToLower(name)
	for i, e := range entries {
		if skipID != "" && e.ID == skipID {
			continue
		}
		if strings.ToLower(e.Name) == want {
			return i
		}
	}
	return -1
}

type vaultEndpoint struct {
	scheme    string
	hostPort  string
	path      string
	hasScheme bool
}

func normalizeVaultEndpoint(raw string) (vaultEndpoint, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return vaultEndpoint{}, false
	}
	hasScheme := strings.Contains(raw, "://")
	candidate := raw
	if !hasScheme {
		candidate = "http://" + raw
	}
	u, err := neturl.Parse(candidate)
	if err != nil || u.Hostname() == "" {
		return vaultEndpoint{}, false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" {
		switch scheme {
		case "http":
			port = "80"
		case "https":
			port = "443"
		}
	}
	hostPort := host
	if port != "" {
		hostPort = net.JoinHostPort(host, port)
	}
	return vaultEndpoint{
		scheme:    scheme,
		hostPort:  hostPort,
		path:      strings.TrimRight(u.EscapedPath(), "/"),
		hasScheme: hasScheme,
	}, true
}

func vaultEndpointMatches(want, got vaultEndpoint) bool {
	if want.hostPort != got.hostPort || want.path != got.path {
		return false
	}
	return !want.hasScheme || want.scheme == got.scheme
}

func findVaultByEndpoint(entries []vaultEntry, raw string) (int, error) {
	if idx := findVaultByNameCI(entries, strings.TrimSpace(raw), ""); idx >= 0 {
		return idx, nil
	}
	want, ok := normalizeVaultEndpoint(raw)
	if !ok {
		return -1, nil
	}
	matches := make([]int, 0, 2)
	for i, e := range entries {
		got, ok := normalizeVaultEndpoint(vaultEntryURL(e))
		if ok && vaultEndpointMatches(want, got) {
			matches = append(matches, i)
		}
	}
	switch len(matches) {
	case 0:
		return -1, nil
	case 1:
		return matches[0], nil
	default:
		return -1, errors.New("保险箱中有多个凭据匹配该地址，请使用名称或完整 URL")
	}
}

// ListVaultEntries 返回保险箱元数据列表（无明文、无密文）。
func (a *App) ListVaultEntries() protocol.VaultList {
	return projectVaultList(loadRawConfig().VaultEntries)
}

// GetVaultSettings 返回提示保存开关与本机凭据存储状态。
func (a *App) GetVaultSettings() protocol.VaultSettingsView {
	cfg := loadRawConfig()
	return protocol.VaultSettingsView{
		OfferSave:     vaultOfferSaveEnabled(cfg),
		SecretStorage: a.SecretStorageStatus(),
	}
}

// SaveVaultSettings 写入「提示保存密码和密钥」开关。
func (a *App) SaveVaultSettings(req protocol.SaveVaultSettingsRequest) (protocol.VaultSettingsView, error) {
	offer := req.OfferSave
	if err := updateRawConfig(func(cfg *desktopConfig) error {
		cfg.VaultOfferSave = &offer
		return nil
	}); err != nil {
		return protocol.VaultSettingsView{}, wireError(fmt.Errorf("保存保险箱设置失败: %w", err))
	}
	return a.GetVaultSettings(), nil
}

// SaveVaultEntry 新建或更新一条保险箱记录，返回最新列表。
func (a *App) SaveVaultEntry(req protocol.SaveVaultEntryRequest) (protocol.VaultList, error) {
	list, _, _, err := a.saveVaultEntry(req)
	return list, err
}

func (a *App) saveVaultEntry(req protocol.SaveVaultEntryRequest) (protocol.VaultList, protocol.VaultEntryView, bool, error) {
	req.ID = strings.TrimSpace(req.ID)
	req.Name = strings.TrimSpace(req.Name)
	req.URL = strings.TrimSpace(req.URL)
	req.Username = strings.TrimSpace(req.Username)
	notes := strings.TrimSpace(req.Notes)
	// 工具路径可能只给 name：无 URL 时用 name 展示。
	if req.URL == "" && req.Name != "" {
		req.URL = req.Name
	}
	url, err := normalizeVaultURL(req.URL)
	if err != nil {
		return protocol.VaultList{}, protocol.VaultEntryView{}, false, wireError(err)
	}
	notes, err = normalizeVaultNotes(notes)
	if err != nil {
		return protocol.VaultList{}, protocol.VaultEntryView{}, false, wireError(err)
	}
	username, err := normalizeVaultUsername(req.Username)
	if err != nil {
		return protocol.VaultList{}, protocol.VaultEntryView{}, false, wireError(err)
	}
	envKey, err := normalizeVaultEnvKey(req.EnvKey)
	if err != nil {
		return protocol.VaultList{}, protocol.VaultEntryView{}, false, wireError(err)
	}

	var list protocol.VaultList
	var saved protocol.VaultEntryView
	var updated bool
	err = updateRawConfig(func(cfg *desktopConfig) error {
		idx := -1
		if req.ID != "" {
			idx = findVaultByID(cfg.VaultEntries, req.ID)
			if idx < 0 {
				return fmt.Errorf("保险箱条目不存在")
			}
		}

		name := req.Name
		if name == "" {
			if idx >= 0 {
				name = cfg.VaultEntries[idx].Name
			} else {
				name = uniqueVaultName(cfg.VaultEntries, deriveVaultName(url), "")
			}
		}
		if err := validateVaultName(name); err != nil {
			return err
		}
		if findVaultByNameCI(cfg.VaultEntries, name, req.ID) >= 0 {
			return fmt.Errorf("凭据名称已存在: %s", name)
		}

		entry := vaultEntry{
			Name:     name,
			URL:      url,
			Username: username,
			Notes:    notes,
			EnvKey:   envKey,
		}
		if idx >= 0 {
			entry.ID = cfg.VaultEntries[idx].ID
			entry.ValueProtected = cfg.VaultEntries[idx].ValueProtected
			if entry.EnvKey == "" {
				entry.EnvKey = cfg.VaultEntries[idx].EnvKey
			}
		} else {
			entry.ID = "vault_" + randomID()
		}
		key, err := vaultEnvKeyForEntry(entry)
		if err != nil {
			return err
		}
		for i, other := range cfg.VaultEntries {
			if idx >= 0 && i == idx {
				continue
			}
			otherKey, err := vaultEnvKeyForEntry(other)
			if err != nil {
				continue
			}
			if strings.EqualFold(key, otherKey) {
				return fmt.Errorf("环境变量名 %s 已被凭据 %s 占用", key, other.Name)
			}
		}

		switch {
		case req.Value != "":
			protected, ok := protectSecret(req.Value)
			if !ok {
				return errors.New("当前系统无法安全保存凭据，请配置系统凭据存储后重试")
			}
			entry.ValueProtected = protected
		case idx < 0:
			return errors.New("新建密码时必须提供密码或密钥")
		case entry.ValueProtected == "":
			return errors.New("该条目没有已保存的密钥，请提供新值")
		}

		entry.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		if idx >= 0 {
			cfg.VaultEntries[idx] = entry
			updated = true
		} else {
			cfg.VaultEntries = append(cfg.VaultEntries, entry)
		}
		list = projectVaultList(cfg.VaultEntries)
		saved = vaultEntryView(entry)
		return nil
	})
	if err != nil {
		return protocol.VaultList{}, protocol.VaultEntryView{}, false, wireError(err)
	}
	if updated {
		a.clearAllVaultInjects()
	}
	return list, saved, updated, nil
}

// DeleteVaultEntry 按 id 删除一条。
func (a *App) DeleteVaultEntry(req protocol.DeleteVaultEntryRequest) (protocol.VaultList, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return protocol.VaultList{}, wireError(errors.New("缺少条目 id"))
	}
	var list protocol.VaultList
	err := updateRawConfig(func(cfg *desktopConfig) error {
		idx := findVaultByID(cfg.VaultEntries, id)
		if idx < 0 {
			return fmt.Errorf("保险箱条目不存在")
		}
		cfg.VaultEntries = append(cfg.VaultEntries[:idx], cfg.VaultEntries[idx+1:]...)
		list = projectVaultList(cfg.VaultEntries)
		return nil
	})
	if err != nil {
		return protocol.VaultList{}, wireError(err)
	}
	a.clearAllVaultInjects()
	return list, nil
}

// DeleteAllVaultEntries 清空全部保险箱条目（设置页「删除全部」）。
func (a *App) DeleteAllVaultEntries() (protocol.VaultList, error) {
	var list protocol.VaultList
	if err := updateRawConfig(func(cfg *desktopConfig) error {
		cfg.VaultEntries = nil
		list = projectVaultList(nil)
		return nil
	}); err != nil {
		return protocol.VaultList{}, wireError(fmt.Errorf("清空保险箱失败: %w", err))
	}
	a.clearAllVaultInjects()
	return list, nil
}
