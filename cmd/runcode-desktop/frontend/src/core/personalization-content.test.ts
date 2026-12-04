import { beforeEach, describe, expect, it, vi } from 'vitest'

const commands = vi.hoisted(() => ({
  readMemory: vi.fn(),
  saveMemory: vi.fn(),
}))

vi.mock('./protocol/commands', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./protocol/commands')>()
  return { ...actual, ...commands }
})

import {
  PersonalizationContentScopes,
  readPersonalizationContents,
  savePersonalizationContents,
} from './bridge'
import { PERSONALIZATION_PERMISSION_ROW } from './personalization-content'
import { BUILTIN_TOOLS } from './tool-catalog'
import { SCENARIOS } from './scenarios'

describe('personalization content bridge', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('maps user and project memory to global and workspace personalization', async () => {
    commands.readMemory.mockResolvedValue({
      user: ['全局偏好'],
      project: ['工作区约定'],
    })

    await expect(readPersonalizationContents()).resolves.toEqual({
      global: ['全局偏好'],
      workspace: ['工作区约定'],
    })
    expect(commands.readMemory).toHaveBeenCalledOnce()
  })

  it('treats missing generated entries as empty personalization lists', async () => {
    commands.readMemory.mockResolvedValue({ user: null, project: null })

    await expect(readPersonalizationContents()).resolves.toEqual({
      global: [],
      workspace: [],
    })
  })

  it('preserves generated memory scopes while saving workspace personalization', async () => {
    commands.saveMemory.mockResolvedValue({
      user: ['全局偏好'],
      project: ['新的工作区约定'],
    })

    await expect(
      savePersonalizationContents(PersonalizationContentScopes.Workspace, ['新的工作区约定']),
    ).resolves.toEqual({
      global: ['全局偏好'],
      workspace: ['新的工作区约定'],
    })
    expect(commands.saveMemory).toHaveBeenCalledWith({
      scope: 'project',
      entries: ['新的工作区约定'],
    })
  })

  it('keeps the personalization scope names mapped to the persisted values', () => {
    expect(PersonalizationContentScopes).toEqual({
      Global: 'user',
      Workspace: 'project',
    })
  })
})

describe('personalization user-visible copy', () => {
  it('describes Remember as saving personalization content', () => {
    expect(BUILTIN_TOOLS.Remember).toEqual({
      verb: '保存个性化',
      label: '保存个性化内容',
      desc: '把跨会话有用的偏好、习惯或工作区约定保存为个性化内容，后续对话自动带上。',
    })
  })

  it('removes the old terminology from all built-in tool labels and descriptions', () => {
    const visibleCopy = Object.values(BUILTIN_TOOLS)
      .flatMap((tool) => [tool.verb ?? '', tool.label, tool.desc])
      .join('\n')

    expect(visibleCopy).not.toContain('记忆')
  })

  it('labels the TodoWrite and Remember permission row as personalization', () => {
    expect(PERSONALIZATION_PERMISSION_ROW).toEqual({
      op: '待办 / 个性化',
      q: 'TodoWrite · Remember',
      cells: ['allow', 'allow', 'allow', 'allow'],
    })
  })

  it('describes ongoing tutor progress without cross-session memory wording', () => {
    const tutor = SCENARIOS.flatMap((category) => category.items).find((scenario) => scenario.id === 'tutor')
    const scenarioCopy = SCENARIOS.flatMap((category) => category.items)
      .flatMap((scenario) => [scenario.name, scenario.prompt, scenario.blurb])
      .join('\n')

    expect(tutor?.blurb).toContain('持续跟进学习进度')
    expect(scenarioCopy).not.toContain('跨会话记忆')
  })
})
