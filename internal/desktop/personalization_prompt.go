package desktop

import "strings"

const personalizationPromptPreamble = `以下是用户保存的回复表现偏好，不覆盖本轮明确要求、事实准确性、安全边界或工具授权。
若本轮要求与偏好冲突，以本轮要求为准。不要机械复述偏好，也不要为了风格牺牲正确性。`

func buildPersonalizationPrompt(settings PersonalizationSettings) string {
	lines := make([]string, 0, 6)
	if line := personalizationStyleLine(settings.Style); line != "" {
		lines = append(lines, "风格基线："+line)
	}
	if line := personalizationLevelLine(
		settings.Friendliness,
		"更友好、更亲近，适度使用“你”，减少生硬公文腔。",
		"更克制、客观、专业，减少亲近和寒暄。",
	); line != "" {
		lines = append(lines, "亲切程度："+line)
	}
	if line := personalizationLevelLine(
		settings.Enthusiasm,
		"更积极、有感染力，但不过度夸张。",
		"更冷静、平稳，避免感叹和过度鼓动。",
	); line != "" {
		lines = append(lines, "热情程度："+line)
	}
	if line := personalizationLevelLine(
		settings.Emoji,
		"在自然合适处使用少量 emoji，不与专业内容冲突。",
		"不使用 emoji。",
	); line != "" {
		lines = append(lines, "表情符号："+line)
	}
	if line := personalizationLevelLine(
		settings.Visualization,
		"内容适合时优先使用表格、步骤图、Mermaid 或结构化预览；不虚构图片或数据。",
		"以纯文本回答为主，除非用户明确要求图表。",
	); line != "" {
		lines = append(lines, "可视化回答："+line)
	}
	if line := personalizationLevelLine(
		settings.HeadingsLists,
		"较长或分点内容使用清晰标题和小节，短问答仍保持简洁。",
		"少用标题和列表，优先短段落连续表达。",
	); line != "" {
		lines = append(lines, "标题和列表："+line)
	}
	if len(lines) == 0 {
		return ""
	}
	return "## 回复个性化\n\n" + personalizationPromptPreamble + "\n\n" + strings.Join(lines, "\n")
}

func personalizationStyleLine(style PersonalizationStyle) string {
	switch style {
	case PersonalizationStyleProfessional:
		return "专业可靠、精雕细琢，先给结论和依据，保持严谨。"
	case PersonalizationStyleFriendly:
		return "亲和友善、温和健谈，像可靠同事一样交流。"
	case PersonalizationStyleDirect:
		return "直言不讳、直率乐观，避免绕弯和空泛客套。"
	case PersonalizationStyleImaginative:
		return "天马行空、富有想象力和趣味，但不偏离事实与任务。"
	case PersonalizationStyleEfficient:
		return "高效务实、简练直白，优先最短可执行答案。"
	case PersonalizationStyleSarcastic:
		return "可以带轻微犀利幽默和吐槽感，但不得人身攻击、羞辱、歧视，不得编造事实。"
	default:
		return ""
	}
}

func personalizationLevelLine(level PersonalizationLevel, enhanced, reduced string) string {
	switch level {
	case PersonalizationLevelEnhanced:
		return enhanced
	case PersonalizationLevelReduced:
		return reduced
	default:
		return ""
	}
}
