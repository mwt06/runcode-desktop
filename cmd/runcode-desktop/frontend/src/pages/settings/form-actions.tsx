// 设置卡底部「取消 / 保存」：有改动时保存才亮紫。
import { BTN, BTN_PRIMARY } from '@/ui/tokens'

export function SettingsFormActions({
  dirty, saving, disabled, onSave, onCancel, saveLabel = '保存', cancelLabel = '取消',
}: {
  dirty: boolean
  saving?: boolean
  disabled?: boolean
  onSave: () => void
  onCancel: () => void
  saveLabel?: string
  cancelLabel?: string
}) {
  const canSave = dirty && !saving && !disabled
  return (
    <div className="flex items-center gap-2 pt-1">
      <button
        type="button"
        className={`${BTN} ${BTN_PRIMARY} px-5 py-2 text-[13px]${!canSave ? ' opacity-45' : ''}`}
        disabled={!canSave}
        onClick={onSave}
      >
        {saving ? '保存中…' : saveLabel}
      </button>
      <button
        type="button"
        className={`${BTN} px-5 py-2 text-[13px] bg-surface`}
        disabled={saving || disabled || !dirty}
        onClick={onCancel}
      >
        {cancelLabel}
      </button>
    </div>
  )
}
