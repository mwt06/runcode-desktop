// MemoryPage: workspace project instructions (AGENT.md / RUNCODE.md / CLAUDE.md).
// Long-term personalization content lives under Settings → 个性化, not here.
import { useEffect, useState } from 'react'
import { BTN, BTN_PRIMARY } from '@/ui/tokens'
import { errText, readProjectContext, saveProjectContext, type ProjectContextInfo } from '@/core/bridge'
import { InlineError } from '@/ui/feedback'
import { PageShell, Placeholder } from '@/ui/layout'

export function MemoryPage() {
  const [ctx, setCtx] = useState<ProjectContextInfo | null>(null)
  const [content, setContent] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void (async () => {
      try {
        const c = await readProjectContext()
        setCtx(c)
        setContent(c?.content ?? '')
      } catch (e) {
        setError(errText(e))
      } finally {
        setLoading(false)
      }
    })()
  }, [])

  async function save() {
    setSaving(true)
    setError('')
    try {
      await saveProjectContext(content)
      setCtx((c) => (c ? { ...c, content, exists: true } : c))
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch (e) {
      setError(errText(e))
    } finally {
      setSaving(false)
    }
  }

  const hasWorkspace = !!ctx && ctx.path !== ''
  const dirty = !!ctx && content !== ctx.content

  return (
    <PageShell title="项目指令" hint="项目指令随每次对话注入给模型。">
      {error && <InlineError>{error}</InlineError>}

      {loading ? (
        <Placeholder>加载中…</Placeholder>
      ) : (
        <section className="bg-surface border border-line2 rounded-card p-5 flex flex-col gap-3 shadow-xs">
          <div className="flex items-center gap-2">
            <span className="text-[14px] font-semibold text-ink">项目指令</span>
            {ctx && (
              <span className="font-mono text-[12px] text-faint bg-surface2 border border-line2 rounded px-1.5 py-0.5">
                {ctx.name}{!ctx.exists ? ' · 新建' : ''}
              </span>
            )}
            <div className="ml-auto flex items-center gap-2">
              {saved && <span className="text-[12px] text-green">已保存</span>}
              <button
                className={`${BTN} ${BTN_PRIMARY} px-3 py-1.5 text-[13px]`}
                disabled={!hasWorkspace || !dirty || saving}
                onClick={save}
              >
                {saving ? '保存中…' : '保存'}
              </button>
            </div>
          </div>
          {hasWorkspace ? (
            <textarea
              className="font-mono text-[13px] leading-relaxed bg-surface2 text-ink border border-line2 rounded-field px-3 py-2.5 outline-none focus:border-primary focus:shadow-focus min-h-[240px] resize-y"
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="# 项目说明&#10;&#10;写下让 AI 遵守的项目约定、技术栈、协作原则……每次对话都会带上这些。"
              spellCheck={false}
            />
          ) : (
            <div className="text-faint text-[13px] py-4 text-center">启动一个会话后可编辑项目指令。</div>
          )}
        </section>
      )}
    </PageShell>
  )
}
