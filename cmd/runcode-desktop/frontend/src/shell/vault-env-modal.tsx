// 确认把保险箱凭据注入本会话 Bash 环境变量（无明文）。
import { BTN, BTN_PRIMARY } from '@/ui/tokens'
import type { VaultEnvRequest } from '@/core/bridge'

export function VaultEnvModal({
  req,
  remaining = 0,
  onAccept,
  onReject,
}: {
  req: VaultEnvRequest
  remaining?: number
  onAccept: () => void
  onReject: () => void
}) {
  return (
    <div className="fixed inset-0 bg-[rgba(30,33,50,0.32)] backdrop-blur-[2px] flex items-center justify-center z-30 anim-rise">
      <div className="w-[400px] max-w-[92vw] bg-surface rounded-xl p-3.5 shadow-modal flex flex-col gap-2">
        <h3 className="m-0 text-[15px] font-bold flex items-center gap-2">
          <span className="w-[8px] h-[8px] rounded-[3px] bg-amber" />注入本会话环境变量？
        </h3>
        <p className="m-0 text-[12px] text-muted leading-snug">
          确认后，本会话的 Bash 可读取 <code className="text-ink">${req.envKey}</code>。
          明文不会发给模型；关闭会话后需重新确认。
        </p>
        {remaining > 0 && (
          <p className="m-0 text-[12px] text-muted">还有 {remaining} 个待确认</p>
        )}
        <div className="text-[12px] leading-relaxed text-ink space-y-1 border border-line rounded-lg px-3 py-2 bg-canvas">
          <div>凭据：{req.name}</div>
          {req.url ? <div>地址：{req.url}</div> : null}
          {req.username ? <div>用户名：{req.username}</div> : null}
          <div>变量：{req.envKey}</div>
        </div>
        <div className="flex items-center justify-end gap-1.5 pt-0.5">
          <button type="button" className={`${BTN} px-4 py-1.5 text-[12px]`} onClick={onReject}>
            拒绝
          </button>
          <button type="button" className={`${BTN} ${BTN_PRIMARY} px-4 py-1.5 text-[12px]`} onClick={onAccept}>
            注入本会话
          </button>
        </div>
      </div>
    </div>
  )
}
