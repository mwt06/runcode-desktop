// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { codePreviewTarget } from './code-preview'

describe('codePreviewTarget', () => {
  it('keeps HTML fences on the sanitized inline-static path', () => {
    const target = codePreviewTarget({
      kind: 'html',
      source: '<!doctype html><body>hi</body>',
      title: 'HTML 预览',
      sessionId: 's1',
      messageId: 'm1',
      previewId: '0:10',
      relatedPaths: ['demo.html'],
    })
    expect(target.kind).toBe('inline-static')
    if (target.kind !== 'inline-static') return
    expect(target.sourceKind).toBe('html')
  })

  it('may open a single SVG path as a workspace file', () => {
    const target = codePreviewTarget({
      kind: 'svg',
      source: '<svg></svg>',
      title: 'SVG 预览',
      sessionId: 's1',
      messageId: 'm1',
      relatedPaths: ['icon.svg'],
    })
    expect(target).toEqual({
      kind: 'file',
      relPath: 'icon.svg',
      ownerKey: 'file:s1:icon.svg',
    })
  })
})
