// 密码保险箱详情：已存密码不支持预览；编辑时留空表示保留原值。
import { BTN, BTN_DANGER, BTN_PRIMARY } from '@/ui/tokens'
import { type VaultEntryView } from '@/core/bridge'
import { VaultCredentialFields, type VaultFormValues } from './vault-fields'

export type VaultEntryDraft = {
  id: string
  url: string
  username: string
  notes: string
  envKey: string
  value: string
}

export function emptyVaultDraft(): VaultEntryDraft {
  return { id: '', url: '', username: '', notes: '', envKey: '', value: '' }
}

export function draftFromEntry(e: VaultEntryView): VaultEntryDraft {
  return {
    id: e.id,
    url: (e.url || e.name || '').trim(),
    username: e.username ?? '',
    notes: e.notes ?? '',
    envKey: e.envKey ?? '',
    value: '',
  }
}

function toForm(d: VaultEntryDraft): VaultFormValues {
  return {
    url: d.url,
    username: d.username,
    password: d.value,
    notes: d.notes,
    envKey: d.envKey,
  }
}

export function VaultEntryModal({
  draft,
  editing,
  busy,
  onChange,
  onBeginEdit,
  onSave,
  onDelete,
  onClose,
}: {
  draft: VaultEntryDraft
  editing: boolean
  busy: boolean
  onChange: (d: VaultEntryDraft) => void
  onBeginEdit: () => void
  onSave: () => void | Promise<void>
  onDelete?: () => void | Promise<void>
  onClose: () => void
}) {
  const isNew = !draft.id
  const writable = editing || isNew
  const canSave =
    draft.url.trim().length > 0 &&
    (isNew ? draft.value.length > 0 : true) &&
    !busy

  const passwordMode = writable ? 'editable' : draft.id ? 'view-mask' : 'disabled'

  return (
    <div
      className="fixed inset-0 bg-[rgba(30,33,50,0.32)] backdrop-blur-[2px] flex items-center justify-center z-30 anim-rise"
      onClick={onClose}
    >
      <div
        className="w-[400px] max-w-[92vw] bg-surface rounded-xl p-3.5 shadow-modal flex flex-col gap-2"
        onClick={(e) => e.stopPropagation()}
      >
        <VaultCredentialFields
          values={toForm(draft)}
          onChange={(next) =>
            onChange({
              ...draft,
              url: next.url,
              username: next.username,
              value: next.password,
              notes: next.notes,
              envKey: next.envKey ?? '',
            })
          }
          passwordMode={passwordMode}
          showEnvKey
          urlReadOnly={!writable}
          disabled={!writable}
          passwordPlaceholder={isNew ? '必填' : editing ? '留空则保留原密码' : ''}
        />

        <div className="flex items-center justify-between gap-2 pt-0.5">
          <div className="flex items-center gap-1.5">
            {!isNew && !editing && (
              <button type="button" className={`${BTN} px-3 py-1.5 text-[12px]`} disabled={busy} onClick={onBeginEdit}>
                修改
              </button>
            )}
            {!isNew && onDelete && (
              <button type="button" className={`${BTN} ${BTN_DANGER} px-3 py-1.5 text-[12px]`} disabled={busy} onClick={() => void onDelete()}>
                删除
              </button>
            )}
          </div>
          <div className="flex items-center gap-1.5">
            {writable && (
              <button
                type="button"
                className={`${BTN} ${BTN_PRIMARY} px-4 py-1.5 text-[12px]`}
                disabled={!canSave}
                onClick={() => void onSave()}
              >
                {busy ? '保存中…' : '保存'}
              </button>
            )}
            <button
              type="button"
              className={`${BTN} ${!writable ? BTN_PRIMARY : ''} px-4 py-1.5 text-[12px]`}
              disabled={busy}
              onClick={onClose}
            >
              完成
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
