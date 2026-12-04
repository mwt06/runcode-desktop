package desktop

import (
	"strings"
	"testing"
)

func TestPersonalizationPromptEmptyForAllDefaults(t *testing.T) {
	tests := []struct {
		name     string
		settings PersonalizationSettings
	}{
		{name: "zero value"},
		{name: "explicit defaults", settings: defaultPersonalizationSettings()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildPersonalizationPrompt(tt.settings); got != "" {
				t.Fatalf("buildPersonalizationPrompt() = %q, want empty string", got)
			}
		})
	}
}

func TestPersonalizationPromptProfessionalAndLevels(t *testing.T) {
	tests := []struct {
		name     string
		settings PersonalizationSettings
		want     string
	}{
		{
			name: "exact layout",
			settings: PersonalizationSettings{
				Style:         PersonalizationStyleProfessional,
				Friendliness:  PersonalizationLevelEnhanced,
				Enthusiasm:    PersonalizationLevelReduced,
				Emoji:         PersonalizationLevelEnhanced,
				Visualization: PersonalizationLevelEnhanced,
				HeadingsLists: PersonalizationLevelReduced,
			},
			want: `## 回复个性化

以下是用户保存的回复表现偏好，不覆盖本轮明确要求、事实准确性、安全边界或工具授权。
若本轮要求与偏好冲突，以本轮要求为准。不要机械复述偏好，也不要为了风格牺牲正确性。

风格基线：专业可靠、精雕细琢，先给结论和依据，保持严谨。
亲切程度：更友好、更亲近，适度使用“你”，减少生硬公文腔。
热情程度：更冷静、平稳，避免感叹和过度鼓动。
表情符号：在自然合适处使用少量 emoji，不与专业内容冲突。
可视化回答：内容适合时优先使用表格、步骤图、Mermaid 或结构化预览；不虚构图片或数据。
标题和列表：少用标题和列表，优先短段落连续表达。`,
		},
		{
			name: "friendliness reduced",
			settings: PersonalizationSettings{
				Style:        PersonalizationStyleProfessional,
				Friendliness: PersonalizationLevelReduced,
			},
			want: "亲切程度：更克制、客观、专业，减少亲近和寒暄。",
		},
		{
			name: "enthusiasm enhanced",
			settings: PersonalizationSettings{
				Style:      PersonalizationStyleProfessional,
				Enthusiasm: PersonalizationLevelEnhanced,
			},
			want: "热情程度：更积极、有感染力，但不过度夸张。",
		},
		{
			name: "emoji reduced",
			settings: PersonalizationSettings{
				Style: PersonalizationStyleProfessional,
				Emoji: PersonalizationLevelReduced,
			},
			want: "表情符号：不使用 emoji。",
		},
		{
			name: "visualization reduced",
			settings: PersonalizationSettings{
				Style:         PersonalizationStyleProfessional,
				Visualization: PersonalizationLevelReduced,
			},
			want: "可视化回答：以纯文本回答为主，除非用户明确要求图表。",
		},
		{
			name: "headings enhanced",
			settings: PersonalizationSettings{
				Style:         PersonalizationStyleProfessional,
				HeadingsLists: PersonalizationLevelEnhanced,
			},
			want: "标题和列表：较长或分点内容使用清晰标题和小节，短问答仍保持简洁。",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPersonalizationPrompt(tt.settings)
			if tt.name == "exact layout" {
				if got != tt.want {
					t.Fatalf("buildPersonalizationPrompt() =\n%s\nwant:\n%s", got, tt.want)
				}
				return
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("buildPersonalizationPrompt() missing %q:\n%s", tt.want, got)
			}
		})
	}
}

func TestPersonalizationPromptStyleMappings(t *testing.T) {
	tests := []struct {
		style PersonalizationStyle
		want  string
	}{
		{
			style: PersonalizationStyleProfessional,
			want:  "风格基线：专业可靠、精雕细琢，先给结论和依据，保持严谨。",
		},
		{
			style: PersonalizationStyleFriendly,
			want:  "风格基线：亲和友善、温和健谈，像可靠同事一样交流。",
		},
		{
			style: PersonalizationStyleDirect,
			want:  "风格基线：直言不讳、直率乐观，避免绕弯和空泛客套。",
		},
		{
			style: PersonalizationStyleImaginative,
			want:  "风格基线：天马行空、富有想象力和趣味，但不偏离事实与任务。",
		},
		{
			style: PersonalizationStyleEfficient,
			want:  "风格基线：高效务实、简练直白，优先最短可执行答案。",
		},
		{
			style: PersonalizationStyleSarcastic,
			want:  "风格基线：可以带轻微犀利幽默和吐槽感，但不得人身攻击、羞辱、歧视，不得编造事实。",
		},
	}
	for _, tt := range tests {
		t.Run(string(tt.style), func(t *testing.T) {
			got := buildPersonalizationPrompt(PersonalizationSettings{Style: tt.style})
			if !strings.Contains(got, tt.want) {
				t.Fatalf("buildPersonalizationPrompt() missing %q:\n%s", tt.want, got)
			}
		})
	}
}

func TestPersonalizationPromptLevelMappings(t *testing.T) {
	tests := []struct {
		name     string
		settings PersonalizationSettings
		want     string
	}{
		{
			name:     "friendliness enhanced",
			settings: PersonalizationSettings{Friendliness: PersonalizationLevelEnhanced},
			want:     "亲切程度：更友好、更亲近，适度使用“你”，减少生硬公文腔。",
		},
		{
			name:     "friendliness reduced",
			settings: PersonalizationSettings{Friendliness: PersonalizationLevelReduced},
			want:     "亲切程度：更克制、客观、专业，减少亲近和寒暄。",
		},
		{
			name:     "enthusiasm enhanced",
			settings: PersonalizationSettings{Enthusiasm: PersonalizationLevelEnhanced},
			want:     "热情程度：更积极、有感染力，但不过度夸张。",
		},
		{
			name:     "enthusiasm reduced",
			settings: PersonalizationSettings{Enthusiasm: PersonalizationLevelReduced},
			want:     "热情程度：更冷静、平稳，避免感叹和过度鼓动。",
		},
		{
			name:     "emoji enhanced",
			settings: PersonalizationSettings{Emoji: PersonalizationLevelEnhanced},
			want:     "表情符号：在自然合适处使用少量 emoji，不与专业内容冲突。",
		},
		{
			name:     "emoji reduced",
			settings: PersonalizationSettings{Emoji: PersonalizationLevelReduced},
			want:     "表情符号：不使用 emoji。",
		},
		{
			name:     "visualization enhanced",
			settings: PersonalizationSettings{Visualization: PersonalizationLevelEnhanced},
			want:     "可视化回答：内容适合时优先使用表格、步骤图、Mermaid 或结构化预览；不虚构图片或数据。",
		},
		{
			name:     "visualization reduced",
			settings: PersonalizationSettings{Visualization: PersonalizationLevelReduced},
			want:     "可视化回答：以纯文本回答为主，除非用户明确要求图表。",
		},
		{
			name:     "headings enhanced",
			settings: PersonalizationSettings{HeadingsLists: PersonalizationLevelEnhanced},
			want:     "标题和列表：较长或分点内容使用清晰标题和小节，短问答仍保持简洁。",
		},
		{
			name:     "headings reduced",
			settings: PersonalizationSettings{HeadingsLists: PersonalizationLevelReduced},
			want:     "标题和列表：少用标题和列表，优先短段落连续表达。",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPersonalizationPrompt(tt.settings)
			if !strings.Contains(got, tt.want) {
				t.Fatalf("buildPersonalizationPrompt() missing %q:\n%s", tt.want, got)
			}
		})
	}
}

func TestPersonalizationPromptSarcasticHasSafetyGuard(t *testing.T) {
	got := buildPersonalizationPrompt(PersonalizationSettings{
		Style: PersonalizationStyleSarcastic,
	})
	for _, want := range []string{
		"## 回复个性化",
		"风格基线：可以带轻微犀利幽默和吐槽感，但不得人身攻击、羞辱、歧视，不得编造事实。",
		"不覆盖本轮明确要求、事实准确性、安全边界或工具授权",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("buildPersonalizationPrompt() missing %q:\n%s", want, got)
		}
	}
}
