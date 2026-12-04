import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { ToolEvent } from '@/core/bridge'
import { ToolDetail } from './tool-detail'

function renderRememberOutput(text: string, stream = 'stdout') {
  const tool: ToolEvent = {
    type: 'completed',
    toolName: 'Remember',
    input: { fact: 'Prefer concise answers', scope: 'project' },
    output: [{ stream, text }],
  }
  return renderToStaticMarkup(<ToolDetail tool={tool} />)
}

describe('Remember tool detail output', () => {
  it('renders successful saves with global and workspace personalization wording', () => {
    const project = renderRememberOutput('Saved to project memory.')
    const global = renderRememberOutput('Saved to user memory.')

    expect(project).toContain('保存到当前工作区个性化。')
    expect(project).not.toContain('Saved to project memory.')
    expect(global).toContain('保存到全局个性化。')
    expect(global).not.toContain('Saved to user memory.')
  })

  it('renders duplicate saves with equivalent personalization wording', () => {
    const html = renderRememberOutput('Already in project memory; not added again.')

    expect(html).toContain('已在当前工作区个性化中；未重复添加。')
    expect(html).not.toContain('Already in project memory')
  })

  it('renders save failures with Chinese personalization wording', () => {
    const unavailable = renderRememberOutput(
      'cannot save to user memory: it is not available in this environment',
      'stderr',
    )
    const failure = renderRememberOutput('failed to save memory: disk full', 'stderr')

    expect(unavailable).toContain('全局个性化在此环境中不可用。')
    expect(unavailable).not.toContain('user memory')
    expect(failure).toContain('保存个性化内容失败：disk full')
    expect(failure).not.toContain('failed to save memory')
  })
})
