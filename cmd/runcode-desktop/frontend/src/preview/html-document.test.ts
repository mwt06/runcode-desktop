// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { escapeScriptEndsForSrcdoc, prepareHtmlPreview } from './html-document'

describe('prepareHtmlPreview scripted path', () => {
  it('strips event-handler attributes before allowing scripts', () => {
    const result = prepareHtmlPreview('<!doctype html><body onload="window.pwned=1"><img onerror="window.pwned=1" src="x"><script>document.body.dataset.ok="1"</script></body>')
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.mode).toBe('scripted')
    expect(result.srcdoc).not.toMatch(/\son\w+=/i)
    expect(result.srcdoc).toContain('<script>')
  })

  it('keeps CSP ahead of generated scripts', () => {
    const result = prepareHtmlPreview('<!doctype html><body><script>document.body.dataset.ok="1"</script></body>')
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.mode).toBe('scripted')
    const cspAt = result.srcdoc.indexOf('Content-Security-Policy')
    const userAt = result.srcdoc.indexOf('dataset.ok')
    expect(cspAt).toBeGreaterThanOrEqual(0)
    expect(userAt).toBeGreaterThan(cspAt)
  })
})

describe('escapeScriptEndsForSrcdoc', () => {
  it('escapes literal script closers before outerHTML serialization', () => {
    const doc = new DOMParser().parseFromString('<!doctype html><body></body>', 'text/html')
    const script = doc.createElement('script')
    script.textContent = 'const s = "</script><script>window.pwned=1</script>"'
    doc.body.appendChild(script)
    escapeScriptEndsForSrcdoc(doc)
    const html = doc.documentElement.outerHTML
    expect(html).toContain('<\\/script>')
    expect(html).not.toMatch(/<\/script><script>window\.pwned/i)
  })
})
