// 更多菜单。本分支只有邮箱入口；自动化任务等其它项不在这里。
import { useState } from 'react'
import { Icon } from '@/ui/icons'
import { Popover } from '@/ui/popover'

export function MoreMenu({
  collapsed,
  active,
  onOpenMail,
}: {
  collapsed: boolean
  active: boolean
  onOpenMail: () => void
}) {
  const [open, setOpen] = useState(false)
  return (
    <div className="relative">
      <div
        onClick={() => setOpen((v) => !v)}
        title={collapsed ? '更多' : undefined}
        className={`flex items-center py-[9px] rounded-field text-sm cursor-pointer select-none ${
          collapsed ? 'justify-center' : 'gap-[11px] px-[11px]'
        } ${active || open ? 'bg-primarysoft text-primaryink font-semibold' : 'text-muted hover:bg-surface2 hover:text-ink'}`}
      >
        <Icon name="more" size={18} />
        {!collapsed && '更多'}
      </div>
      <Popover open={open} onClose={() => setOpen(false)} placement="down-left" className="min-w-[180px]">
        <button
          type="button"
          className="w-full text-left px-3 py-2 text-[13px] text-ink hover:bg-surface2 flex items-center gap-2 bg-transparent border-0 cursor-pointer"
          onClick={() => {
            setOpen(false)
            onOpenMail()
          }}
        >
          <Icon name="at" size={16} />
          邮箱与通信录
        </button>
      </Popover>
    </div>
  )
}
