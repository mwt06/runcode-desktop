import { type ReactNode } from 'react'

// 设置页统一的小节卡片外壳：标题(可带右侧灰色提示)+ 内容 + 可选底部操作区。
export function Section({ title, hint, footer, children }: {
  title: string
  hint?: string
  footer?: ReactNode
  children: ReactNode
}) {
  return (
    <section className="bg-surface border border-line2 rounded-card p-5 flex flex-col gap-[13px] shadow-xs">
      {hint ? (
        <div className="flex items-center justify-between">
          <div className="text-[13px] font-semibold text-ink">{title}</div>
          <span className="text-[12px] text-faint">{hint}</span>
        </div>
      ) : (
        <div className="text-[13px] font-semibold text-ink">{title}</div>
      )}
      {children}
      {footer}
    </section>
  )
}
