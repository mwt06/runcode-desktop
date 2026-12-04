// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, expectTypeOf, it, vi } from 'vitest'
import type { View } from '@/App'
import { Sidebar } from '@/shell/sidebar'

let root: Root | null = null
let container: HTMLDivElement | null = null

function profileMenuItems(trigger: HTMLButtonElement) {
  return Array.from(trigger.parentElement!.querySelectorAll<HTMLButtonElement>('button'))
    .filter((button) => button !== trigger)
}

function click(element: Element | null | undefined) {
  if (!element) throw new Error('click target missing')
  act(() => {
    ;(element as HTMLElement).click()
  })
}

beforeEach(() => {
  ;(globalThis as typeof globalThis & { IS_REACT_ACT_ENVIRONMENT?: boolean })
    .IS_REACT_ACT_ENVIRONMENT = true
  container = document.createElement('div')
  document.body.appendChild(container)
  root = createRoot(container)
})

afterEach(async () => {
  await act(async () => root?.unmount())
  root = null
  container = null
  document.body.innerHTML = ''
})

describe('project-instructions navigation', () => {
  it('keeps the profile project-instructions entry wired to the memory view', () => {
    expectTypeOf<View>().toEqualTypeOf<'chat' | 'settings' | 'plugins' | 'market' | 'permissions' | 'memory'>()
    const onNav = vi.fn()

    act(() => {
      root!.render(
        <Sidebar
          collapsed={false}
          recents={[]}
          openSessions={[]}
          onFocusSession={() => {}}
          onCloseSession={() => {}}
          recentWorkspaces={[]}
          onPickWorkspace={() => {}}
          onSwitchWorkspace={() => {}}
          onDelete={() => {}}
          view="chat"
          onNav={onNav}
          onNew={() => {}}
          onResume={() => {}}
          onLogout={() => {}}
        />,
      )
    })

    const trigger = Array.from(container!.querySelectorAll<HTMLButtonElement>('button'))
      .find((button) => button.textContent?.trim() === '设置')
    if (!trigger) throw new Error('profile trigger missing')
    click(trigger)

    const menuItems = profileMenuItems(trigger)
    expect(menuItems.map((item) => item.textContent?.trim())).toEqual(['项目指令', '权限', '设置'])

    click(menuItems.find((item) => item.textContent?.trim() === '项目指令'))
    expect(onNav).toHaveBeenCalledWith('memory')
  })
})
