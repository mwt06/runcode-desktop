import { useEffect, useRef, useState } from 'react'
import {
  PersonalizationContentScopes,
  type MemoryScope,
  type PersonalizationContents,
} from '@/core/bridge'
import { InlineError } from '@/ui/feedback'
import { Icon } from '@/ui/icons'
import { isComposingKey } from '@/ui/keys'

const CONTENT_LIST_MAX_H = 'max-h-[92px]'

export function PersonalizationContentSection({
  workspace,
  contents,
  busy,
  error,
  onEdit,
  onDelete,
}: {
  workspace: string
  contents: PersonalizationContents
  busy: boolean
  error: string
  onEdit: (scope: MemoryScope, index: number, next: string) => void | Promise<void>
  onDelete: (scope: MemoryScope, index: number) => void | Promise<void>
}) {
  const hasWorkspace = workspace.trim() !== ''

  return (
    <div className="flex flex-col gap-4">
      <div className="text-[13px] font-semibold text-ink">个性化内容</div>
      <ContentGroup
        title="全局个性化"
        note="所有工作区"
        scope={PersonalizationContentScopes.Global}
        entries={contents.global}
        busy={busy}
        onEdit={onEdit}
        onDelete={onDelete}
      />
      <ContentGroup
        title="当前工作区个性化"
        note="仅本工作区"
        scope={PersonalizationContentScopes.Workspace}
        entries={contents.workspace}
        busy={busy || !hasWorkspace}
        emptyHint={hasWorkspace ? undefined : '启动一个会话后可编辑当前工作区个性化内容。'}
        onEdit={onEdit}
        onDelete={onDelete}
      />
      <div className="text-[12px] text-faint">
        这些内容会用于后续对话，也可在此编辑或删除。超过 3 条时在列表内滚动查看。
      </div>
      {error && <InlineError variant="text">{error}</InlineError>}
    </div>
  )
}

function ContentGroup({
  title,
  note,
  scope,
  entries,
  busy,
  emptyHint,
  onEdit,
  onDelete,
}: {
  title: string
  note: string
  scope: MemoryScope
  entries: string[]
  busy: boolean
  emptyHint?: string
  onEdit: (scope: MemoryScope, index: number, next: string) => void | Promise<void>
  onDelete: (scope: MemoryScope, index: number) => void | Promise<void>
}) {
  return (
    <div>
      <div className="flex items-baseline gap-2 mb-1.5">
        <span className="text-[13px] font-semibold text-ink">{title}</span>
        <span className="text-[12px] text-faint">{entries.length}</span>
        <span className="text-[12px] text-faint ml-auto">{note}</span>
      </div>
      {emptyHint ? (
        <div className="text-faint text-[13px] py-2">{emptyHint}</div>
      ) : entries.length === 0 ? (
        <div className="text-faint text-[13px] py-2">暂无个性化内容</div>
      ) : (
        <ul
          className={`flex flex-col gap-1 m-0 p-0 list-none overflow-y-auto overscroll-y-contain outline-none focus:outline-none ${CONTENT_LIST_MAX_H}`}
          tabIndex={-1}
        >
          {entries.map((text, index) => (
            <ContentRow
              key={`${scope}-${index}-${text.slice(0, 24)}`}
              text={text}
              disabled={busy}
              onCommit={(next) => {
                void onEdit(scope, index, next)
              }}
              onDelete={() => {
                void onDelete(scope, index)
              }}
            />
          ))}
        </ul>
      )}
    </div>
  )
}

function ContentRow({
  text,
  disabled,
  onCommit,
  onDelete,
}: {
  text: string
  disabled: boolean
  onCommit: (next: string) => void
  onDelete: () => void
}) {
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(text)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (!editing) setDraft(text)
  }, [text, editing])

  useEffect(() => {
    if (editing) inputRef.current?.focus()
  }, [editing])

  function finishEdit(save: boolean) {
    if (!editing) return
    setEditing(false)
    if (!save) {
      setDraft(text)
      return
    }
    if (draft.trim() !== text.trim()) onCommit(draft)
    else setDraft(text)
  }

  return (
    <li className="flex items-center gap-0.5 text-[13px] text-ink bg-surface2 border border-line2 rounded-md pl-2.5 pr-0.5 py-0.5 leading-snug min-h-[28px]">
      {editing ? (
        <input
          ref={inputRef}
          className="flex-1 min-w-0 bg-transparent border-0 outline-none shadow-none ring-0 focus:outline-none focus:ring-0 text-[13px] text-ink leading-snug py-0.5"
          value={draft}
          disabled={disabled}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={() => finishEdit(true)}
          onKeyDown={(e) => {
            if (isComposingKey(e)) return
            if (e.key === 'Enter') {
              e.preventDefault()
              finishEdit(true)
            } else if (e.key === 'Escape') {
              e.preventDefault()
              finishEdit(false)
            }
          }}
        />
      ) : (
        <div className="flex-1 min-w-0 truncate py-0.5" title={text}>{text}</div>
      )}
      <button
        type="button"
        className="flex-none text-faint hover:text-ink p-1 rounded-md disabled:opacity-40 outline-none focus:outline-none focus-visible:ring-2 focus-visible:ring-primary/40"
        aria-label={`编辑个性化内容：${text}`}
        title={editing ? '完成编辑' : '编辑这条个性化内容'}
        disabled={disabled}
        onMouseDown={(e) => {
          if (editing) e.preventDefault()
        }}
        onClick={() => {
          if (editing) finishEdit(true)
          else setEditing(true)
        }}
      >
        <Icon name="pencil" size={13} />
        <span className="sr-only">编辑</span>
      </button>
      <button
        type="button"
        className="flex-none text-faint hover:text-red p-1 rounded-md disabled:opacity-40 outline-none focus:outline-none focus-visible:ring-2 focus-visible:ring-primary/40"
        aria-label={`删除个性化内容：${text}`}
        title="删除这条个性化内容"
        disabled={disabled}
        onClick={onDelete}
      >
        <Icon name="trash" size={13} />
        <span className="sr-only">删除</span>
      </button>
    </li>
  )
}
