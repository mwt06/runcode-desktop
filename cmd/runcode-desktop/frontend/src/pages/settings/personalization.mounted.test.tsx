// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  MemoryScope,
  PersonalizationContents,
  PersonalizationSettings,
} from '@/core/bridge'
import { PersonalizationSection } from './personalization'

const bridge = vi.hoisted(() => ({
  getSettings: vi.fn(),
  readContents: vi.fn(),
  saveSettings: vi.fn(),
  saveContents: vi.fn(),
}))

vi.mock('@/core/bridge', () => ({
  getPersonalizationSettings: bridge.getSettings,
  readPersonalizationContents: bridge.readContents,
  savePersonalizationSettings: bridge.saveSettings,
  savePersonalizationContents: bridge.saveContents,
  errText: (error: unknown) => error instanceof Error ? error.message : String(error),
  PersonalizationContentScopes: {
    Global: 'user',
    Workspace: 'project',
  },
}))

const SETTINGS: PersonalizationSettings = {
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

let roots: Root[] = []

function mount(element: React.ReactNode) {
  const container = document.createElement('div')
  document.body.appendChild(container)
  const root = createRoot(container)
  roots.push(root)
  act(() => root.render(element))
  return {
    container,
    rerender(next: React.ReactNode) {
      act(() => root.render(next))
    },
  }
}

async function waitFor<T>(probe: () => T, timeoutMs = 1500): Promise<T> {
  const started = Date.now()
  let lastError: unknown
  while (Date.now() - started < timeoutMs) {
    try {
      return probe()
    } catch (error) {
      lastError = error
    }
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0))
    })
  }
  throw lastError
}

function buttonByLabel(container: HTMLElement, label: string) {
  return Array.from(container.querySelectorAll<HTMLButtonElement>('button'))
    .find((button) => button.getAttribute('aria-label') === label)
}

function click(element: Element | null | undefined) {
  if (!element) throw new Error('click target missing')
  act(() => {
    ;(element as HTMLElement).click()
  })
}

function press(element: Element, key: string) {
  act(() => {
    element.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
  })
}

function enterValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')?.set
  if (!setter) throw new Error('input value setter missing')
  act(() => {
    setter.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

beforeEach(() => {
  ;(globalThis as typeof globalThis & { IS_REACT_ACT_ENVIRONMENT?: boolean })
    .IS_REACT_ACT_ENVIRONMENT = true
  bridge.getSettings.mockReset().mockResolvedValue(SETTINGS)
  bridge.readContents.mockReset().mockResolvedValue(EMPTY_CONTENTS)
  bridge.saveSettings.mockReset().mockImplementation(async (settings: PersonalizationSettings) => settings)
  bridge.saveContents.mockReset().mockImplementation(async (scope: MemoryScope, entries: string[]) => ({
    global: scope === 'user' ? entries : [],
    workspace: scope === 'project' ? entries : [],
  }))
})

afterEach(async () => {
  await act(async () => {
    roots.forEach((root) => root.unmount())
  })
  roots = []
  document.body.innerHTML = ''
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

function rect(left: number, top: number, width: number, height: number): DOMRect {
  return {
    x: left,
    y: top,
    left,
    top,
    width,
    height,
    right: left + width,
    bottom: top + height,
    toJSON: () => ({}),
  }
}

function mockPickerGeometry(anchorTop: number, panelHeight = 300) {
  const anchor = rect(340, anchorTop, 160, 32)
  const panel = rect(280, 0, 220, panelHeight)
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
    if (this.getAttribute('aria-haspopup') === 'listbox') return anchor
    if (this.hasAttribute('data-viewport-popover')) return panel
    if (this.getAttribute('role') === 'listbox') return panel
    return rect(0, 0, 0, 0)
  })
}

describe('mounted personalization settings', () => {
  it('keeps style controls disabled until settings resolve when content loading fails', async () => {
    const settingsLoad = deferred<PersonalizationSettings>()
    bridge.getSettings.mockReturnValue(settingsLoad.promise)
    bridge.readContents.mockRejectedValue(new Error('content failed'))
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)

    await waitFor(() => {
      expect(view.container.textContent).toContain('content failed')
    })
    const disabledTrigger = buttonByLabel(view.container, '基础风格和语气，当前默认')
    expect(disabledTrigger?.disabled).toBe(true)

    settingsLoad.resolve({ ...SETTINGS, style: 'professional' })
    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前专业可靠')?.disabled).toBe(false)
    })
  })

  it('invokes saving from a mounted style selection and focuses the opened listbox', async () => {
    const save = deferred<PersonalizationSettings>()
    bridge.saveSettings.mockReturnValue(save.promise)
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)

    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前默认')?.disabled).toBe(false)
    })
    click(buttonByLabel(view.container, '基础风格和语气，当前默认'))
    const listbox = await waitFor(() => {
      const element = document.body.querySelector<HTMLElement>('[role="listbox"]')
      expect(element).toBeTruthy()
      return element
    })
    expect(document.activeElement).toBe(listbox)

    click(document.body.querySelector('#style-option-professional'))
    expect(bridge.saveSettings).toHaveBeenCalledWith({ ...SETTINGS, style: 'professional' })
    expect(buttonByLabel(view.container, '基础风格和语气，当前专业可靠')).toBeTruthy()

    await act(async () => {
      save.resolve({ ...SETTINGS, style: 'professional' })
      await save.promise
    })
  })

  it('rolls the mounted style value back and shows its linked error after a failed save', async () => {
    bridge.saveSettings.mockRejectedValue(new Error('保存失败'))
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)

    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前默认')?.disabled).toBe(false)
    })
    click(buttonByLabel(view.container, '基础风格和语气，当前默认'))
    await waitFor(() => {
      expect(document.body.querySelector('#style-option-professional')).toBeTruthy()
    })
    click(document.body.querySelector('#style-option-professional'))

    await waitFor(() => {
      const trigger = buttonByLabel(view.container, '基础风格和语气，当前默认')
      expect(trigger?.getAttribute('aria-invalid')).toBe('true')
      const describedBy = trigger?.getAttribute('aria-describedby')
      expect(describedBy).toBeTruthy()
      expect(view.container.querySelector(`#${describedBy}`)?.textContent).toContain('保存失败')
    })
  })

  it('reloads on workspace changes and discards a stale content load', async () => {
    const readA = deferred<PersonalizationContents>()
    const readB = deferred<PersonalizationContents>()
    bridge.readContents
      .mockReturnValueOnce(readA.promise)
      .mockReturnValueOnce(readB.promise)
    const view = mount(<PersonalizationSection workspace="A" />)

    await waitFor(() => expect(bridge.readContents).toHaveBeenCalledTimes(1))
    view.rerender(<PersonalizationSection workspace="B" />)
    await waitFor(() => expect(bridge.readContents).toHaveBeenCalledTimes(2))

    await act(async () => {
      readB.resolve({ global: [], workspace: ['B content'] })
      await readB.promise
    })
    await waitFor(() => expect(view.container.textContent).toContain('B content'))

    await act(async () => {
      readA.resolve({ global: [], workspace: ['A content'] })
      await readA.promise
    })
    expect(view.container.textContent).toContain('B content')
    expect(view.container.textContent).not.toContain('A content')
  })

  it('discards a mounted content save that completes after a workspace switch', async () => {
    const readB = deferred<PersonalizationContents>()
    const saveA = deferred<PersonalizationContents>()
    bridge.readContents
      .mockResolvedValueOnce({ global: [], workspace: ['A content'] })
      .mockReturnValueOnce(readB.promise)
    bridge.saveContents.mockReturnValue(saveA.promise)
    const view = mount(<PersonalizationSection workspace="A" />)
    await waitFor(() => expect(view.container.textContent).toContain('A content'))

    click(buttonByLabel(view.container, '编辑个性化内容：A content'))
    const input = await waitFor(() => {
      const element = view.container.querySelector<HTMLInputElement>('input')
      if (!element) throw new Error('input missing')
      return element
    })
    enterValue(input, 'old edit')
    press(input, 'Enter')
    await waitFor(() => expect(bridge.saveContents).toHaveBeenCalledOnce())

    view.rerender(<PersonalizationSection workspace="B" />)
    await act(async () => {
      readB.resolve({ global: [], workspace: ['B content'] })
      await readB.promise
    })
    await waitFor(() => expect(view.container.textContent).toContain('B content'))

    await act(async () => {
      saveA.resolve({ global: [], workspace: ['old edit'] })
      await saveA.promise
    })
    expect(view.container.textContent).toContain('B content')
    expect(view.container.textContent).not.toContain('old edit')
  })

  it('edits and deletes mounted content rows through their real controls', async () => {
    bridge.readContents.mockResolvedValue({ global: [], workspace: ['第一条', '第二条'] })
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)
    await waitFor(() => expect(view.container.textContent).toContain('第二条'))

    click(buttonByLabel(view.container, '编辑个性化内容：第一条'))
    const input = await waitFor(() => {
      const element = view.container.querySelector<HTMLInputElement>('input')
      if (!element) throw new Error('input missing')
      return element
    })
    enterValue(input, '更新后')
    press(input, 'Enter')

    await waitFor(() => {
      expect(bridge.saveContents).toHaveBeenLastCalledWith('project', ['更新后', '第二条'])
      expect(view.container.textContent).toContain('更新后')
    })
    click(buttonByLabel(view.container, '删除个性化内容：第二条'))
    await waitFor(() => {
      expect(bridge.saveContents).toHaveBeenLastCalledWith('project', ['更新后'])
      expect(view.container.textContent).not.toContain('第二条')
    })
  })

  it('moves a visible active style with the keyboard while keeping the saved selection checked', async () => {
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)
    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前默认')?.disabled).toBe(false)
    })
    click(buttonByLabel(view.container, '基础风格和语气，当前默认'))
    const listbox = await waitFor(() => {
      const element = document.body.querySelector<HTMLElement>('[role="listbox"]')
      if (!element) throw new Error('listbox missing')
      return element
    })

    expect(listbox.className).toContain('focus:ring-2')
    expect(document.activeElement).toBe(listbox)
    press(listbox, 'ArrowDown')

    await waitFor(() => {
      expect(listbox.getAttribute('aria-activedescendant')).toBe('style-option-professional')
      const active = document.body.querySelector('#style-option-professional')
      const saved = document.body.querySelector('#style-option-default')
      expect(active?.className).toContain('bg-primary/10')
      expect(saved?.className).not.toContain('bg-primary/10')
      expect(saved?.getAttribute('aria-selected')).toBe('true')
    })
  })

  it('portals a top-edge reply-style menu below the trigger and still selects an option', async () => {
    vi.spyOn(window, 'innerHeight', 'get').mockReturnValue(600)
    vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(1024)
    mockPickerGeometry(10)
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)

    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前默认')?.disabled).toBe(false)
    })
    click(buttonByLabel(view.container, '基础风格和语气，当前默认'))
    const panel = await waitFor(() => {
      const element = document.body.querySelector<HTMLElement>('[data-viewport-popover]')
      if (!element) throw new Error('viewport popover missing')
      return element
    })

    expect(panel.parentElement).toBe(document.body)
    expect(panel.className).toContain('fixed')
    const top = Number.parseFloat(panel.style.top)
    expect(top).toBeGreaterThanOrEqual(42)
    expect(top + 300).toBeLessThanOrEqual(600)

    click(document.body.querySelector('#style-option-professional'))
    await waitFor(() => {
      expect(bridge.saveSettings).toHaveBeenCalledWith({ ...SETTINGS, style: 'professional' })
      expect(buttonByLabel(view.container, '基础风格和语气，当前专业可靠')).toBeTruthy()
    })
  })

  it('portals a bottom-edge reply-style menu above the trigger and still selects an option', async () => {
    vi.spyOn(window, 'innerHeight', 'get').mockReturnValue(600)
    vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(1024)
    mockPickerGeometry(540)
    const view = mount(<PersonalizationSection workspace="C:\\workspace" />)

    await waitFor(() => {
      expect(buttonByLabel(view.container, '基础风格和语气，当前默认')?.disabled).toBe(false)
    })
    click(buttonByLabel(view.container, '基础风格和语气，当前默认'))
    const panel = await waitFor(() => {
      const element = document.body.querySelector<HTMLElement>('[data-viewport-popover]')
      if (!element) throw new Error('viewport popover missing')
      return element
    })

    expect(panel.parentElement).toBe(document.body)
    expect(panel.className).toContain('fixed')
    const top = Number.parseFloat(panel.style.top)
    expect(top).toBeGreaterThanOrEqual(0)
    expect(top + 300).toBeLessThanOrEqual(540)

    click(document.body.querySelector('#style-option-friendly'))
    await waitFor(() => {
      expect(bridge.saveSettings).toHaveBeenCalledWith({ ...SETTINGS, style: 'friendly' })
      expect(buttonByLabel(view.container, '基础风格和语气，当前亲和友善')).toBeTruthy()
    })
  })
})
