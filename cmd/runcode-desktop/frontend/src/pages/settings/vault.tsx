// 密码保险箱：本机加密凭据，服务 Bash 访问服务器。
// 收密：offer_vault_save（保存后尽量自动注入本会话）；用密：use_vault_env。
import { useCallback, useEffect, useMemo, useState } from 'react'
import { BTN, BTN_DANGER, BTN_PRIMARY } from '@/ui/tokens'
import { FIELD_CLS } from '@/ui/fields'
import { Toggle } from '@/ui/toggle'
import { Banner, InlineError } from '@/ui/feedback'
import {
  deleteAllVaultEntries,
  deleteVaultEntry,
  errText,
  getVaultSettings,
  listVaultEntries,
  saveVaultEntry,
  saveVaultSettings,
  type VaultEntryView,
  type VaultSettingsView,
} from '@/core/bridge'
import { Section } from './section'
import { filterVaultEntries, vaultDisplayURL } from './vault-filter'
import {
  VaultEntryModal,
  draftFromEntry,
  emptyVaultDraft,
  type VaultEntryDraft,
} from '@/shell/vault-entry-modal'

type Tab = 'passwords' | 'settings'

export function VaultSection() {
  const [tab, setTab] = useState<Tab>('passwords')
  const [entries, setEntries] = useState<VaultEntryView[]>([])
  const [settings, setSettings] = useState<VaultSettingsView | null>(null)
  const [query, setQuery] = useState('')
  const [draft, setDraft] = useState<VaultEntryDraft | null>(null)
  const [editing, setEditing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [error, setError] = useState('')

  const refresh = useCallback(async () => {
    const [list, s] = await Promise.all([listVaultEntries(), getVaultSettings()])
    setEntries(list?.entries ?? [])
    setSettings(s)
  }, [])

  useEffect(() => {
    refresh().catch((e) => setError(errText(e)))
  }, [refresh])

  const visible = useMemo(() => filterVaultEntries(entries, query), [entries, query])

  const closeModal = () => {
    setDraft(null)
    setEditing(false)
    setError('')
  }

  const openEntry = (e: VaultEntryView) => {
    setDraft(draftFromEntry(e))
    setEditing(false)
    setError('')
    setMsg('')
  }

  const beginAdd = () => {
    setDraft(emptyVaultDraft())
    setEditing(true)
    setError('')
    setMsg('')
  }

  const save = async () => {
    if (!draft) return
    setBusy(true)
    setError('')
    setMsg('')
    try {
      const list = await saveVaultEntry({
        id: draft.id || undefined,
        url: draft.url.trim(),
        username: draft.username,
        notes: draft.notes,
        envKey: draft.envKey.trim() || undefined,
        value: draft.value || undefined,
      })
      setEntries(list?.entries ?? [])
      closeModal()
      setMsg(draft.id ? '已更新' : '已添加')
      setTimeout(() => setMsg(''), 2000)
    } catch (e) {
      setError(errText(e))
    } finally {
      setBusy(false)
    }
  }

  const removeOne = async () => {
    if (!draft?.id) return
    if (!window.confirm(`确定删除「${draft.url || draft.id}」？此操作不可恢复。`)) return
    setBusy(true)
    setError('')
    try {
      const list = await deleteVaultEntry({ id: draft.id })
      setEntries(list?.entries ?? [])
      closeModal()
    } catch (err) {
      setError(errText(err))
    } finally {
      setBusy(false)
    }
  }

  const removeAll = async () => {
    if (!window.confirm('确定删除保险箱中的全部密码？此操作不可恢复。')) return
    setBusy(true)
    setError('')
    try {
      const list = await deleteAllVaultEntries()
      setEntries(list?.entries ?? [])
      closeModal()
      setMsg('已清空')
      setTimeout(() => setMsg(''), 2000)
    } catch (err) {
      setError(errText(err))
    } finally {
      setBusy(false)
    }
  }

  const toggleOffer = async (next: boolean) => {
    setBusy(true)
    setError('')
    try {
      setSettings(await saveVaultSettings({ offerSave: next }))
    } catch (e) {
      setError(errText(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Section title="密码保险箱">
      <p className="text-[12px] text-muted -mt-1.5">
        凭据仅加密保存在本机。模型确认保存后会尽量注入本会话 Bash 环境变量；也可随时用
        <code className="font-mono text-[11px]"> use_vault_env </code>
        再次注入。模型看不到明文。
      </p>

      <div className="flex gap-2">
        <button
          type="button"
          className={`${BTN} px-4 py-1.5 text-[13px] ${tab === 'passwords' ? BTN_PRIMARY : ''}`}
          onClick={() => setTab('passwords')}
        >
          密码
        </button>
        <button
          type="button"
          className={`${BTN} px-4 py-1.5 text-[13px] ${tab === 'settings' ? BTN_PRIMARY : ''}`}
          onClick={() => setTab('settings')}
        >
          设置
        </button>
      </div>

      {tab === 'passwords' && (
        <>
          <input
            className={FIELD_CLS}
            placeholder="搜索 URL、用户名或备注"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />

          {visible.length > 0 ? (
            <div className="rounded-field border border-line2 overflow-hidden divide-y divide-line2">
              {visible.map((e) => (
                <button
                  key={e.id}
                  type="button"
                  className="w-full flex items-center justify-between gap-2 px-3 py-2.5 text-left text-[13px] bg-surface2 hover:bg-surface transition-colors"
                  disabled={busy}
                  onClick={() => openEntry(e)}
                >
                  <span className="min-w-0 truncate text-ink">{vaultDisplayURL(e)}</span>
                  <span className="flex-none text-muted text-[14px] leading-none" aria-hidden>
                    ›
                  </span>
                </button>
              ))}
            </div>
          ) : (
            <p className="text-[12px] text-muted">
              {entries.length === 0
                ? '尚无保存的密码。可点下方添加，或由模型提议存入保险箱。'
                : '没有匹配的条目。'}
            </p>
          )}

          <button type="button" className={`${BTN} px-5`} onClick={beginAdd} disabled={busy}>
            添加密码
          </button>
        </>
      )}

      {tab === 'settings' && (
        <>
          {settings && !settings.secretStorage.ok && (
            <Banner tone="warning" title="本机无法安全保存凭据">
              {settings.secretStorage.reason}
              {settings.secretStorage.fix && (
                <span className="block mt-1.5">
                  解决办法：<code className="font-mono text-[12px] break-all">{settings.secretStorage.fix}</code>
                </span>
              )}
            </Banner>
          )}
          <label className="flex items-center justify-between gap-3 cursor-pointer">
            <span className="min-w-0">
              <span className="text-[13px]">提示保存密码和密钥</span>
              <span className="block text-[12px] text-muted mt-0.5">
                开启后，模型可提议将对话中的凭据存入保险箱。关闭不影响本页手动添加。
              </span>
            </span>
            <Toggle
              on={settings?.offerSave ?? true}
              onChange={(v) => void toggleOffer(v)}
              disabled={busy || !settings}
            />
          </label>
          <div className="flex items-center justify-between gap-3">
            <span className="min-w-0">
              <span className="text-[13px]">删除全部密码</span>
              <span className="block text-[12px] text-muted mt-0.5">清空保险箱中的全部条目，不可恢复。</span>
            </span>
            <button type="button" className={`${BTN} ${BTN_DANGER} px-4 flex-none`} disabled={busy || entries.length === 0} onClick={() => void removeAll()}>
              删除全部
            </button>
          </div>
        </>
      )}

      {error && <InlineError variant="text">{error}</InlineError>}
      {msg && <div className="text-[12px] text-muted -mt-1">{msg}</div>}

      {draft && (
        <VaultEntryModal
          draft={draft}
          editing={editing || !draft.id}
          busy={busy}
          onChange={setDraft}
          onBeginEdit={() => setEditing(true)}
          onSave={save}
          onDelete={draft.id ? removeOne : undefined}
          onClose={closeModal}
        />
      )}
    </Section>
  )
}
