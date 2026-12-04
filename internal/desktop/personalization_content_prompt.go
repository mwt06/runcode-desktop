package desktop

import (
	"strings"

	engine "gitlab.ouc-online.com.cn/aibase/agentloop"
)

// personalizationContentGuidancePrompt 是主会话唯一的个性化内容策略段，经
// MainSystemPromptAppend 注入。引擎仍用 MemoryStore/Remember 保存，但产品文案
// 与模型沟通统一使用“个性化内容”。Remember 工具描述只讲能力；本段集中写清
// 何时写、写哪一层。
// 子代理没有 Remember，故不进 Config.SystemPromptAppend。
const personalizationContentGuidancePrompt = `个性化内容

用 Remember 保存跨会话仍然有用的偏好、习惯、沟通方式和工作区约定。界面与回答中统一使用“个性化”“个性化内容”“全局个性化”“当前工作区个性化”，不要使用旧称或容易混淆的替代词。

保存时机
1. 用户明确要求以后沿用、设为偏好、保存为个性化内容、下次也这样 → 本回合立刻保存，成功后只确认保存到“全局个性化”还是“当前工作区个性化”。
2. 出现稳定偏好或约定但用户没有要求保存 → 先复述并询问“要保存为全局个性化内容，还是仅当前工作区的个性化内容？”。同意后再保存，禁止先保存后询问。

范围
- 全局个性化：跨工作区适用，例如语言、语气、称呼、通用格式和长期偏好。
- 当前工作区个性化（默认）：只对当前工作区适用，例如技术栈、目录约定、接口命名和项目习惯。

不要保存
一次性任务细节、临时路径、调试过程、会话私有上下文、密钥密码、用户已拒绝的内容。

与用户交流时不要逐条复述已保存内容，也不要主动展示内部工具名。`

// appendMainSystemPrompt 合并进 opts.MainSystemPromptAppend（不覆盖已有段）。
func appendMainSystemPrompt(opts *engine.Options, section string) {
	if opts == nil || strings.TrimSpace(section) == "" {
		return
	}
	if strings.TrimSpace(opts.MainSystemPromptAppend) == "" {
		opts.MainSystemPromptAppend = section
		return
	}
	opts.MainSystemPromptAppend = strings.TrimRight(opts.MainSystemPromptAppend, "\n") + "\n\n" + section
}
