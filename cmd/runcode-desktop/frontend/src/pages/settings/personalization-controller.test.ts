import { describe, expect, it, vi } from 'vitest'
import {
  PersonalizationContentScopes,
  type PersonalizationContents,
  type PersonalizationSettings,
} from '@/core/bridge'
import {
  PersonalizationController,
  type PersonalizationControllerDependencies,
} from './personalization-controller'
import { PERSONALIZATION_ROWS } from './personalization-options'

const INITIAL_SETTINGS: PersonalizationSettings = {
  style: 'default',
  friendliness: 'default',
  enthusiasm: 'default',
  emoji: 'default',
  visualization: 'default',
  headingsLists: 'default',
}

const EMPTY_CONTENTS: PersonalizationContents = {
  global: [],
  workspace: [],
}

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((resolvePromise, rejectPromise) => {
    resolve = resolvePromise
    reject = rejectPromise
  })
  return { promise, resolve, reject }
}

function makeDependencies(
  overrides: Partial<PersonalizationControllerDependencies> = {},
): PersonalizationControllerDependencies {
  return {
    getSettings: vi.fn(async () => INITIAL_SETTINGS),
    readContents: vi.fn(async () => EMPTY_CONTENTS),
    saveSettings: vi.fn(async (settings) => settings),
    saveContents: vi.fn(async (scope, entries) => ({
      global: scope === PersonalizationContentScopes.Global ? entries : [],
      workspace: scope === PersonalizationContentScopes.Workspace ? entries : [],
    })),
    errorText: (error) => error instanceof Error ? error.message : String(error),
    ...overrides,
  }
}

describe('personalization controller', () => {
  it('keeps successfully loaded reply settings usable when content loading fails', async () => {
    const savedSettings = { ...INITIAL_SETTINGS, style: 'professional' as const }
    const controller = new PersonalizationController(makeDependencies({
      getSettings: vi.fn(async () => savedSettings),
      readContents: vi.fn(async () => {
        throw new Error('content failed')
      }),
    }))

    expect(controller.getSnapshot().settingsReady).toBe(false)
    await controller.loadWorkspace('C:\\workspace')

    expect(controller.getSnapshot()).toMatchObject({
      settings: savedSettings,
      settingsReady: true,
      settingsError: '',
      contentsError: 'content failed',
      contentsLoading: false,
    })
  })

  it('invokes settings saving immediately and reflects the optimistic value before completion', async () => {
    const save = deferred<PersonalizationSettings>()
    const saveSettings = vi.fn(() => save.promise)
    const controller = new PersonalizationController(makeDependencies({ saveSettings }))
    await controller.loadWorkspace('C:\\workspace')

    const pending = controller.selectSetting(PERSONALIZATION_ROWS[0], 'professional')

    expect(saveSettings).toHaveBeenCalledOnce()
    expect(saveSettings).toHaveBeenCalledWith({ ...INITIAL_SETTINGS, style: 'professional' })
    expect(controller.getSnapshot()).toMatchObject({
      settings: { ...INITIAL_SETTINGS, style: 'professional' },
      savingRow: 'style',
    })

    save.resolve({ ...INITIAL_SETTINGS, style: 'professional' })
    await pending
    expect(controller.getSnapshot().savingRow).toBeNull()
  })

  it('rolls the mounted settings state back and retains the picker error when saving fails', async () => {
    const controller = new PersonalizationController(makeDependencies({
      saveSettings: vi.fn(async () => {
        throw new Error('保存失败')
      }),
    }))
    await controller.loadWorkspace('C:\\workspace')

    await controller.selectSetting(PERSONALIZATION_ROWS[0], 'professional')

    expect(controller.getSnapshot()).toMatchObject({
      settings: INITIAL_SETTINGS,
      savingRow: null,
      pickerError: { key: 'style', message: '保存失败' },
    })
  })

  it('discards a stale content load after the workspace changes', async () => {
    const readA = deferred<PersonalizationContents>()
    const readB = deferred<PersonalizationContents>()
    const readContents = vi.fn()
      .mockReturnValueOnce(readA.promise)
      .mockReturnValueOnce(readB.promise)
    const controller = new PersonalizationController(makeDependencies({ readContents }))

    const loadA = controller.loadWorkspace('A')
    const loadB = controller.loadWorkspace('B')

    readB.resolve({ global: ['B'], workspace: ['B'] })
    await loadB
    readA.resolve({ global: ['A'], workspace: ['A'] })
    await loadA

    expect(controller.getSnapshot().contents).toEqual({ global: ['B'], workspace: ['B'] })
  })

  it('discards a content save that finishes after a workspace switch', async () => {
    const saveA = deferred<PersonalizationContents>()
    const readB = deferred<PersonalizationContents>()
    const saveContents = vi.fn(() => saveA.promise)
    const readContents = vi.fn()
      .mockResolvedValueOnce({ global: [], workspace: ['A'] })
      .mockReturnValueOnce(readB.promise)
    const controller = new PersonalizationController(makeDependencies({
      readContents,
      saveContents,
    }))
    await controller.loadWorkspace('A')

    const pendingSave = controller.persistContents(
      PersonalizationContentScopes.Workspace,
      ['old workspace edit'],
    )
    const pendingLoad = controller.loadWorkspace('B')
    readB.resolve({ global: [], workspace: ['B'] })
    await pendingLoad

    saveA.resolve({ global: [], workspace: ['old workspace edit'] })
    await pendingSave

    expect(controller.getSnapshot()).toMatchObject({
      contents: { global: [], workspace: ['B'] },
      contentBusy: false,
    })
  })

  it('edits and deletes personalized content through the mounted controller actions', async () => {
    const saveContents = vi.fn(async (scope, entries) => ({
      global: scope === PersonalizationContentScopes.Global ? entries : [],
      workspace: scope === PersonalizationContentScopes.Workspace ? entries : [],
    }))
    const controller = new PersonalizationController(makeDependencies({
      readContents: vi.fn(async () => ({ global: [], workspace: ['第一条', '第二条'] })),
      saveContents,
    }))
    await controller.loadWorkspace('C:\\workspace')

    await controller.editContent(PersonalizationContentScopes.Workspace, 0, '  更新后  ')
    expect(saveContents).toHaveBeenLastCalledWith(
      PersonalizationContentScopes.Workspace,
      ['更新后', '第二条'],
    )
    expect(controller.getSnapshot().contents.workspace).toEqual(['更新后', '第二条'])

    await controller.deleteContent(PersonalizationContentScopes.Workspace, 1)
    expect(saveContents).toHaveBeenLastCalledWith(
      PersonalizationContentScopes.Workspace,
      ['更新后'],
    )
    expect(controller.getSnapshot().contents.workspace).toEqual(['更新后'])
  })
})
