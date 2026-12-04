// 保险箱表单共用：设置详情与 offer 确认窗共用同一套字段排版。
import { type ReactNode } from 'react'
import { FIELD_CLS } from '@/ui/fields'
import { isComposingKey } from '@/ui/keys'

export const VAULT_FIELD = `${FIELD_CLS} w-full box-border`
/** 最长标签「网站或服务器」定宽，保证右侧输入框左缘齐平。 */
const LABEL_W = 'w-[84px] flex-none text-[12px] text-muted leading-none pt-2.5'

export function VaultFieldRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-start gap-2 min-w-0">
      <div className={LABEL_W}>{label}</div>
      <div className="flex-1 min-w-0">{children}</div>
    </div>
  )
}

export type VaultFormValues = {
  url: string
  username: string
  password: string
  notes: string
  envKey?: string
}

export type VaultPasswordMode =
  | 'editable' // 可输入明文（password type）
  | 'mask-readonly' // 固定掩码，不可改（对话已捕获）
  | 'view-mask' // 查看态掩码
  | 'disabled' // 禁用输入

export function VaultCredentialFields({
  values,
  onChange,
  passwordMode,
  showEnvKey = false,
  urlReadOnly = false,
  disabled = false,
  passwordPlaceholder,
  autoFocusPassword = false,
  onPasswordEnter,
  onEscape,
}: {
  values: VaultFormValues
  onChange: (next: VaultFormValues) => void
  passwordMode: VaultPasswordMode
  showEnvKey?: boolean
  urlReadOnly?: boolean
  disabled?: boolean
  passwordPlaceholder?: string
  autoFocusPassword?: boolean
  onPasswordEnter?: () => void
  onEscape?: () => void
}) {
  const passwordValue =
    passwordMode === 'mask-readonly' || passwordMode === 'view-mask' ? '••••••••' : values.password
  const passwordEditable = passwordMode === 'editable' && !disabled

  return (
    <>
      <VaultFieldRow label="网站或服务器">
        {urlReadOnly ? (
          <div className={`${VAULT_FIELD} break-all leading-snug`}>{values.url || '—'}</div>
        ) : (
          <input
            className={VAULT_FIELD}
            value={values.url}
            disabled={disabled}
            onChange={(e) => onChange({ ...values, url: e.target.value })}
            placeholder="https://example.com 或 host:port"
            autoFocus={!autoFocusPassword}
            onKeyDown={(e) => {
              if (isComposingKey(e)) return
              if (e.key === 'Escape') {
                e.preventDefault()
                onEscape?.()
              }
            }}
          />
        )}
      </VaultFieldRow>

      <VaultFieldRow label="用户名">
        <input
          className={VAULT_FIELD}
          value={values.username}
          disabled={disabled}
          onChange={(e) => onChange({ ...values, username: e.target.value })}
          placeholder="可选"
        />
      </VaultFieldRow>

      <VaultFieldRow label="密码">
        <input
          className={`${VAULT_FIELD} font-mono`}
          type="password"
          autoComplete="new-password"
          value={passwordValue}
          disabled={!passwordEditable}
          readOnly={!passwordEditable}
          tabIndex={passwordEditable ? undefined : -1}
          placeholder={passwordPlaceholder}
          autoFocus={autoFocusPassword}
          title={passwordMode === 'mask-readonly' ? '已从对话捕获，不会回显明文' : undefined}
          onChange={(e) => {
            if (!passwordEditable) return
            onChange({ ...values, password: e.target.value })
          }}
          onKeyDown={(e) => {
            if (!passwordEditable) return
            if (isComposingKey(e)) return
            if (e.key === 'Enter') {
              e.preventDefault()
              onPasswordEnter?.()
            }
            if (e.key === 'Escape') {
              e.preventDefault()
              onEscape?.()
            }
          }}
        />
      </VaultFieldRow>

      {showEnvKey && (
        <VaultFieldRow label="环境变量">
          <input
            className={`${VAULT_FIELD} font-mono`}
            value={values.envKey ?? ''}
            disabled={disabled}
            onChange={(e) => onChange({ ...values, envKey: e.target.value })}
            placeholder="可选，默认 VAULT_<名称>"
          />
        </VaultFieldRow>
      )}

      <VaultFieldRow label="备注">
        <textarea
          className={`${VAULT_FIELD} min-h-[52px] max-h-[120px] resize-y py-2`}
          value={values.notes}
          disabled={disabled}
          onChange={(e) => onChange({ ...values, notes: e.target.value })}
          placeholder="未添加任何备注"
          rows={2}
        />
      </VaultFieldRow>
    </>
  )
}
