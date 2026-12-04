import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'
import {
  commitPersonalizationEntry,
  persistPersonalizationSelection,
  updatePersonalizationSettings,
} from './personalization-controller'
import { PersonalizationSection } from './personalization'
import { PersonalizationContentSection } from './personalization-content-section'
import {
  focusPickerListbox,
  pickerKeyAction,
  PersonalizationPicker,
} from './personalization-picker'
import { PERSONALIZATION_ROWS } from './personalization-options'

describe('personalization settings section', () => {
  it('renders the unified section, reply-style groups, empty content, and new-conversation notice', () => {
    const html = renderToStaticMarkup(<PersonalizationSection workspace="" />)

    expect(html).toContain('个性化')
    expect(html).toContain('用于新对话')
    expect(html).toContain('回复风格')
    expect(html).toContain('个性化内容')
    expect(html.match(/aria-haspopup="listbox"/g)).toHaveLength(6)
    expect(html).toContain('全局个性化')
    expect(html).toContain('所有工作区')
    expect(html).toContain('当前工作区个性化')
    expect(html).toContain('仅本工作区')
    expect(html).toContain('暂无个性化内容')
    expect(html).toContain('启动一个会话后可编辑当前工作区个性化内容。')
    expect(html).toContain('新对话生效')
    expect(html).toContain('回复风格更改会在新建对话时生效；当前对话不会被强制重建。')
    expect(html).not.toMatch(/记忆|用户记忆|项目记忆/)
  })

  it('renders each picker with the row options, selected state, and menu placement', () => {
    PERSONALIZATION_ROWS.forEach((row) => {
      const html = renderToStaticMarkup(
        <PersonalizationPicker
          row={row}
          value={row.options[0].value}
          open
          onOpenChange={() => {}}
          onSelect={() => {}}
        />,
      )

      expect(html.match(/role="option"/g)).toHaveLength(row.options.length)
      expect(html.match(/aria-selected="true"/g)).toHaveLength(1)
      expect(html).toContain('✓')
      expect(html).toContain('rounded-btn shadow-card py-1')
      expect(html).toContain(row.menuPlacement === 'up-right' ? 'bottom-full right-0' : 'top-full right-0')
      row.options.forEach((option) => {
        expect(html).toContain(option.label)
        expect(html).toContain(option.description)
      })
    })
  })

  it('gives the picker a row-specific name and connects its save error to the affected control', () => {
    const html = renderToStaticMarkup(
      <PersonalizationPicker
        row={PERSONALIZATION_ROWS[0]}
        value="default"
        open
        onOpenChange={() => {}}
        onSelect={() => {}}
        error="保存失败"
      />,
    )

    expect(html).toContain('aria-label="基础风格和语气，当前默认"')
    expect(html).toContain('aria-controls=')
    expect(html).toContain('aria-activedescendant="style-option-default"')
    expect(html).toContain('role="listbox"')
    expect(html).toContain('tabindex="-1"')
    expect(html).toContain('aria-invalid="true"')
    expect(html).toContain('id="style-option-default"')
    const describedBy = html.match(/aria-describedby="([^"]+)"/)?.[1]
    expect(describedBy).toBeTruthy()
    expect(html).toContain(`id="${describedBy}"`)
  })

  it('maps listbox arrow, Home, End, and Escape keys to accessibility actions', () => {
    expect(pickerKeyAction('ArrowDown', 0, 3)).toEqual({ type: 'move', index: 1 })
    expect(pickerKeyAction('ArrowDown', 2, 3)).toEqual({ type: 'move', index: 0 })
    expect(pickerKeyAction('ArrowUp', 0, 3)).toEqual({ type: 'move', index: 2 })
    expect(pickerKeyAction('Home', 2, 3)).toEqual({ type: 'move', index: 0 })
    expect(pickerKeyAction('End', 0, 3)).toEqual({ type: 'move', index: 2 })
    expect(pickerKeyAction('Escape', 1, 3)).toEqual({ type: 'close' })
  })

  it('can transfer focus into the listbox when the picker opens', () => {
    const focus = vi.fn()
    focusPickerListbox({ focus })
    expect(focus).toHaveBeenCalledOnce()
  })

  it('updates only the chosen reply-style field without mutating the previous settings', () => {
    const previous = {
      style: 'default',
      friendliness: 'default',
      enthusiasm: 'default',
      emoji: 'default',
      visualization: 'default',
      headingsLists: 'default',
    } as const

    const next = updatePersonalizationSettings(previous, 'friendliness', 'enhanced')

    expect(next).toEqual({
      ...previous,
      friendliness: 'enhanced',
    })
    expect(previous.friendliness).toBe('default')
  })

  it('restores the old value and renders the error when a reply-style save fails', async () => {
    const previous = {
      style: 'default',
      friendliness: 'default',
      enthusiasm: 'default',
      emoji: 'default',
      visualization: 'default',
      headingsLists: 'default',
    } as const
    const result = await persistPersonalizationSelection(
      previous,
      PERSONALIZATION_ROWS[0],
      'professional',
      async () => {
        throw new Error('保存失败')
      },
    )

    expect(result.settings).toEqual(previous)
    expect(result.error).toEqual({ key: 'style', message: '保存失败' })

    const html = renderToStaticMarkup(
      <PersonalizationPicker
        row={PERSONALIZATION_ROWS[0]}
        value={result.settings.style}
        open={false}
        onOpenChange={() => {}}
        onSelect={() => {}}
        error={result.error?.message}
      />,
    )
    expect(html).toContain('保存失败')
  })

  it('trims edited content and removes the row when the edit is blank', () => {
    expect(commitPersonalizationEntry(['第一条', '第二条'], 0, '  更新后  ')).toEqual([
      '更新后',
      '第二条',
    ])
    expect(commitPersonalizationEntry(['第一条', '第二条'], 1, '   ')).toEqual([
      '第一条',
    ])
  })

  it('renders workspace content rows with the required edit and delete labels', () => {
    const html = renderToStaticMarkup(
      <PersonalizationContentSection
        workspace="C:\\workspace"
        contents={{ global: [], workspace: ['工作区偏好'] }}
        busy={false}
        error=""
        onEdit={async () => {}}
        onDelete={async () => {}}
      />,
    )

    expect(html).toContain('工作区偏好')
    expect(html).toContain('aria-label="编辑个性化内容：工作区偏好"')
    expect(html).toContain('aria-label="删除个性化内容：工作区偏好"')
    expect(html.match(/title="编辑这条个性化内容"/g)).toHaveLength(1)
    expect(html.match(/title="删除这条个性化内容"/g)).toHaveLength(1)
    expect(html.match(/focus-visible:ring-2 focus-visible:ring-primary\/40/g)).toHaveLength(2)
    expect(html).toContain('这些内容会用于后续对话，也可在此编辑或删除。超过 3 条时在列表内滚动查看。')
  })
})
