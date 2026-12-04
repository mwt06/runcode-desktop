export type SettingsCategoryId = 'account' | 'models' | 'media' | 'environment' | 'about'
export type SettingsSectionId =
  | 'passport' | 'login' | 'mail' | 'session' | 'personalization' | 'custom-models'
  | 'model-context' | 'vision' | 'image-generation' | 'recorder' | 'proxy' | 'runtimes'
  | 'context-audit' | 'updates' | 'workspace'

export type SettingsCapabilities = {
  recorderEnabled: boolean
  auditSupported: boolean
  mailEnabled?: boolean
  imageGenerationEnabled?: boolean
}
export type SettingsSection = { id: SettingsSectionId; title: string }
export type SettingsCategory = {
  id: SettingsCategoryId
  title: string
  sections: readonly SettingsSection[]
}

export const SETTINGS_CATEGORIES: readonly SettingsCategory[] = [
  { id: 'account', title: '账号与登录', sections: [
    { id: 'passport', title: '账号（通行证）' },
    { id: 'login', title: '登录' },
    { id: 'mail', title: '邮箱' },
  ] },
  { id: 'models', title: '模型与对话', sections: [
    { id: 'session', title: '会话' },
    { id: 'personalization', title: '个性化' },
    { id: 'custom-models', title: '自定义模型' },
    { id: 'model-context', title: '模型上下文配置' },
  ] },
  { id: 'media', title: '图片与录音', sections: [
    { id: 'vision', title: '图片识别' },
    { id: 'image-generation', title: '图片生成' },
    { id: 'recorder', title: '录音纪要' },
  ] },
  { id: 'environment', title: '网络与运行环境', sections: [
    { id: 'proxy', title: '出网代理' },
    { id: 'runtimes', title: '运行时环境' },
  ] },
  { id: 'about', title: '关于与诊断', sections: [
    { id: 'context-audit', title: '上下文审核' },
    { id: 'updates', title: '关于与更新' },
    { id: 'workspace', title: '工作区' },
  ] },
]

export const SETTINGS_SECTION_ORDER: readonly SettingsSectionId[] =
  SETTINGS_CATEGORIES.flatMap((c) => c.sections.map((s) => s.id))

function sectionVisible(id: SettingsSectionId, caps: SettingsCapabilities): boolean {
  if (id === 'recorder') return caps.recorderEnabled
  if (id === 'context-audit') return caps.auditSupported
  if (id === 'mail') return !!caps.mailEnabled
  if (id === 'image-generation') return !!caps.imageGenerationEnabled
  return true
}

export function buildSettingsNavigation(caps: SettingsCapabilities): SettingsCategory[] {
  return SETTINGS_CATEGORIES
    .map((c) => ({ ...c, sections: c.sections.filter((s) => sectionVisible(s.id, caps)) }))
    .filter((c) => c.sections.length > 0)
}

export function visibleSectionIds(categories: readonly SettingsCategory[]): SettingsSectionId[] {
  return categories.flatMap((c) => c.sections.map((s) => s.id))
}

export function resolveVisibleSection(
  current: SettingsSectionId,
  visible: readonly SettingsSectionId[],
): SettingsSectionId | null {
  if (visible.length === 0) return null
  if (visible.includes(current)) return current
  const at = SETTINGS_SECTION_ORDER.indexOf(current)
  for (let i = at + 1; i < SETTINGS_SECTION_ORDER.length; i++) {
    if (visible.includes(SETTINGS_SECTION_ORDER[i])) return SETTINGS_SECTION_ORDER[i]
  }
  for (let i = at - 1; i >= 0; i--) {
    if (visible.includes(SETTINGS_SECTION_ORDER[i])) return SETTINGS_SECTION_ORDER[i]
  }
  return visible[0]
}
