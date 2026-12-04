// 模型 offer_vault_save 确认窗：对话已有密时密码仅掩码；缺密时由用户输入。
// 保存成功后宿主会尝试注入本会话 Bash 环境。
import { useEffect, useState } from 'react'
import { BTN, BTN_PRIMARY } from '@/ui/tokens'
import type { VaultOfferRequest } from '@/core/bridge'
import { VaultCredentialFields, type VaultFormValues } from './vault-fields'

export type VaultOfferAcceptFields = {
  url: string
  username: string
  notes: string
  password?: string
}

export function VaultToolOfferModal({
  req,
  remaining = 0,
  onAccept,
  onReject,
}: {
  req: VaultOfferRequest
  remaining?: number
  onAccept: (fields: VaultOfferAcceptFields) => void
  onReject: () => void
}) {
  const [values, setValues] = useState<VaultFormValues>({
    url: req.url || '',
    username: req.username || '',
    password: '',
    notes: '',
  })
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    setValues({
      url: req.url || '',
      username: req.username || '',
      password: '',
      notes: '',
    })
    setBusy(false)
  }, [req.id, req.url, req.username, req.needsPassword])

  const canSave =
    values.url.trim().length > 0 &&
    !busy &&
    (!req.needsPassword || values.password.length > 0)

  const save = () => {
    if (!canSave) return
    setBusy(true)
    onAccept({
      url: values.url.trim(),
      username: values.username.trim(),
      notes: values.notes.trim(),
      password: req.needsPassword ? values.password : undefined,
    })
  }

  return (
    <div className="fixed inset-0 bg-[rgba(30,33,50,0.32)] backdrop-blur-[2px] flex items-center justify-center z-30 anim-rise">
      <div className="w-[400px] max-w-[92vw] bg-surface rounded-xl p-3.5 shadow-modal flex flex-col gap-2">
        <h3 className="m-0 text-[15px] font-bold flex items-center gap-2">
          <span className="w-[8px] h-[8px] rounded-[3px] bg-amber" />存入本机保险箱？
        </h3>
        <p className="m-0 text-[12px] text-muted leading-snug">
          确认后写入本机保险箱，并尽量注入本会话 Bash 环境；关闭会话后清除。后续发送会尽量用标记替换同一明文。
        </p>
        {remaining > 0 && (
          <p className="m-0 text-[12px] text-muted">还有 {remaining} 个待确认</p>
        )}

        <VaultCredentialFields
          values={values}
          onChange={setValues}
          passwordMode={req.needsPassword ? 'editable' : 'mask-readonly'}
          autoFocusPassword={req.needsPassword}
          passwordPlaceholder={req.needsPassword ? '在此输入密码' : undefined}
          onPasswordEnter={save}
          onEscape={onReject}
        />

        <div className="flex items-center justify-end gap-1.5 pt-0.5">
          <button type="button" className={`${BTN} px-4 py-1.5 text-[12px]`} disabled={busy} onClick={onReject}>
            拒绝
          </button>
          <button
            type="button"
            className={`${BTN} ${BTN_PRIMARY} px-4 py-1.5 text-[12px]`}
            disabled={!canSave}
            onClick={save}
          >
            {busy ? '保存中…' : '存入保险箱'}
          </button>
        </div>
      </div>
    </div>
  )
}
