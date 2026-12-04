// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { classifyCodeBlock } from './static-detect'
import { sanitizeSvg } from './static-svg'

describe('classifyCodeBlock', () => {
  it('previews a closed mermaid fence', () => {
    expect(classifyCodeBlock({ lang: 'mermaid', meta: '', value: 'graph TD; A-->B', closed: true }).kind).toBe('mermaid')
  })

  it('keeps an unclosed html fence as source', () => {
    // Closed fences are the only preview candidates. An unfinished fence has no preview kind.
    expect(classifyCodeBlock({ lang: 'html', meta: '', value: '<script>alert(1)</script>', closed: false }).kind).toBeNull()
  })
})

describe('sanitizeSvg', () => {
  it('does not keep onload handlers', () => {
    const result = sanitizeSvg('<svg onload="alert(1)"><rect width="10" height="10"/></svg>')
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.svg).not.toContain('onload')
  })
})
