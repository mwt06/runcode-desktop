import { describe, expect, it } from 'vitest'
import {
  LEVEL_OPTIONS,
  PERSONALIZATION_ROWS,
  STYLE_OPTIONS,
} from './personalization-options'

describe('personalization reply-style options', () => {
  it('keeps the seven reply styles in display order with their persisted values', () => {
    expect(STYLE_OPTIONS.map(({ value, label, description }) => [value, label, description])).toEqual([
      ['default', '默认', '预设风格和语调'],
      ['professional', '专业可靠', '精雕细琢'],
      ['friendly', '亲和友善', '温和健谈'],
      ['direct', '直言不讳', '直率乐观'],
      ['imaginative', '天马行空', '趣味幻境'],
      ['efficient', '高效务实', '简练直白'],
      ['sarcastic', '吐槽达人', '犀利毒舌'],
    ])
  })

  it('keeps the three intensity levels in enhanced, default, reduced order', () => {
    expect(LEVEL_OPTIONS.map(({ value, label }) => [value, label])).toEqual([
      ['enhanced', '增强'],
      ['default', '默认'],
      ['reduced', '减弱'],
    ])
  })

  it('defines the six reply-style rows in settings order', () => {
    expect(PERSONALIZATION_ROWS.map(({ key }) => key)).toEqual([
      'style',
      'friendliness',
      'enthusiasm',
      'emoji',
      'visualization',
      'headingsLists',
    ])
    expect(new Set(PERSONALIZATION_ROWS.map(({ key }) => key)).size).toBe(6)
  })

  it('reuses the exact option lists for each row', () => {
    expect(PERSONALIZATION_ROWS[0].options).toBe(STYLE_OPTIONS)
    expect(PERSONALIZATION_ROWS.slice(1).every(({ options }) => options === LEVEL_OPTIONS)).toBe(true)
  })

  it('pins row copy for the settings UI', () => {
    expect(PERSONALIZATION_ROWS.map(({ label, description }) => [label, description])).toEqual([
      ['基础风格和语气', '选择回复的整体语气。'],
      ['亲切程度', '选择回复语气的亲和友善程度。'],
      ['热情程度', '选择回复语气的热情程度。'],
      ['表情符号', '选择在回复中使用表情符号的频率。'],
      ['可视化回答', '在标准回复和包含更多视觉或互动内容的回复之间选择。'],
      ['标题和列表', '选择回复中标题和列表的使用频率。'],
    ])
  })

  it('opens the first four menus downward and the last two upward', () => {
    expect(PERSONALIZATION_ROWS.map(({ menuPlacement }) => menuPlacement)).toEqual([
      'down-right',
      'down-right',
      'down-right',
      'down-right',
      'up-right',
      'up-right',
    ])
  })
})
