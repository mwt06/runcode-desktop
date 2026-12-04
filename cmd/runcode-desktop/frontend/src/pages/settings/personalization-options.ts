import type { PersonalizationLevel, PersonalizationStyle } from '@/core/bridge'

export type PersonalizationRowKey =
  | 'style'
  | 'friendliness'
  | 'enthusiasm'
  | 'emoji'
  | 'visualization'
  | 'headingsLists'

export type PersonalizationOptionValue = PersonalizationStyle | PersonalizationLevel

export interface PersonalizationOption {
  value: PersonalizationOptionValue
  label: string
  description: string
}

export interface PersonalizationRowSpec {
  key: PersonalizationRowKey
  label: string
  description: string
  options: readonly PersonalizationOption[]
  menuPlacement: 'down-right' | 'up-right'
}

export const STYLE_OPTIONS = [
  { value: 'default', label: '默认', description: '预设风格和语调' },
  { value: 'professional', label: '专业可靠', description: '精雕细琢' },
  { value: 'friendly', label: '亲和友善', description: '温和健谈' },
  { value: 'direct', label: '直言不讳', description: '直率乐观' },
  { value: 'imaginative', label: '天马行空', description: '趣味幻境' },
  { value: 'efficient', label: '高效务实', description: '简练直白' },
  { value: 'sarcastic', label: '吐槽达人', description: '犀利毒舌' },
] as const satisfies readonly PersonalizationOption[]

export const LEVEL_OPTIONS = [
  { value: 'enhanced', label: '增强', description: '更突出这一偏好' },
  { value: 'default', label: '默认', description: '保持自然平衡' },
  { value: 'reduced', label: '减弱', description: '减少这一偏好' },
] as const satisfies readonly PersonalizationOption[]

export const PERSONALIZATION_ROWS = [
  {
    key: 'style',
    label: '基础风格和语气',
    description: '选择回复的整体语气。',
    options: STYLE_OPTIONS,
    menuPlacement: 'down-right',
  },
  {
    key: 'friendliness',
    label: '亲切程度',
    description: '选择回复语气的亲和友善程度。',
    options: LEVEL_OPTIONS,
    menuPlacement: 'down-right',
  },
  {
    key: 'enthusiasm',
    label: '热情程度',
    description: '选择回复语气的热情程度。',
    options: LEVEL_OPTIONS,
    menuPlacement: 'down-right',
  },
  {
    key: 'emoji',
    label: '表情符号',
    description: '选择在回复中使用表情符号的频率。',
    options: LEVEL_OPTIONS,
    menuPlacement: 'down-right',
  },
  {
    key: 'visualization',
    label: '可视化回答',
    description: '在标准回复和包含更多视觉或互动内容的回复之间选择。',
    options: LEVEL_OPTIONS,
    menuPlacement: 'up-right',
  },
  {
    key: 'headingsLists',
    label: '标题和列表',
    description: '选择回复中标题和列表的使用频率。',
    options: LEVEL_OPTIONS,
    menuPlacement: 'up-right',
  },
] as const satisfies readonly PersonalizationRowSpec[]
