import { useEffect, useRef, useState } from 'react'
import { Icon } from '@/ui/icons'
import { InlineError } from '@/ui/feedback'
import { Popover } from '@/ui/popover'
import type {
  PersonalizationOption,
  PersonalizationOptionValue,
  PersonalizationRowSpec,
} from './personalization-options'

export type PickerKeyAction =
  | { type: 'move'; index: number }
  | { type: 'close' }
  | { type: 'select' }
  | null

export function pickerKeyAction(key: string, current: number, count: number): PickerKeyAction {
  if (count === 0) return null
  if (key === 'ArrowDown') return { type: 'move', index: (current + 1) % count }
  if (key === 'ArrowUp') return { type: 'move', index: (current - 1 + count) % count }
  if (key === 'Home') return { type: 'move', index: 0 }
  if (key === 'End') return { type: 'move', index: count - 1 }
  if (key === 'Escape') return { type: 'close' }
  if (key === 'Enter' || key === ' ') return { type: 'select' }
  return null
}

export function focusPickerListbox(element: Pick<HTMLElement, 'focus'> | null) {
  element?.focus()
}

function optionId(row: PersonalizationRowSpec, option: PersonalizationOption) {
  return `${row.key}-option-${option.value}`
}

export function PersonalizationPicker({
  row,
  value,
  open,
  onOpenChange,
  onSelect,
  disabled = false,
  error = '',
}: {
  row: PersonalizationRowSpec
  value: PersonalizationOptionValue
  open: boolean
  onOpenChange: (open: boolean) => void
  onSelect: (value: PersonalizationOptionValue) => void
  disabled?: boolean
  error?: string
}) {
  const current = row.options.find((option) => option.value === value) ?? row.options[0]
  const selectedIndex = Math.max(0, row.options.findIndex((option) => option.value === value))
  const [activeIndex, setActiveIndex] = useState(selectedIndex)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const listboxRef = useRef<HTMLDivElement>(null)
  const listboxId = `personalization-${row.key}-options`
  const errorId = `personalization-${row.key}-error`
  const activeOption = row.options[activeIndex] ?? row.options[0]

  useEffect(() => {
    if (!open) return
    setActiveIndex(selectedIndex)
    focusPickerListbox(listboxRef.current)
  }, [open, selectedIndex])

  function choose(option: PersonalizationOption) {
    onSelect(option.value)
    onOpenChange(false)
    triggerRef.current?.focus()
  }

  function handleListboxKeyDown(event: React.KeyboardEvent<HTMLDivElement>) {
    const action = pickerKeyAction(event.key, activeIndex, row.options.length)
    if (!action) return
    event.preventDefault()
    if (action.type === 'move') {
      setActiveIndex(action.index)
    } else if (action.type === 'close') {
      onOpenChange(false)
      triggerRef.current?.focus()
    } else {
      choose(activeOption)
    }
  }

  return (
    <div className="relative flex-none min-w-[152px]">
      <button
        ref={triggerRef}
        type="button"
        className="w-full inline-flex items-center justify-between gap-2 border border-line2 bg-surface2 text-ink rounded-field px-3 py-2 text-[13px] outline-none hover:border-primary focus:border-primary focus:shadow-focus disabled:opacity-60 disabled:cursor-default"
        aria-label={`${row.label}，当前${current.label}`}
        aria-controls={listboxId}
        aria-describedby={error ? errorId : undefined}
        aria-invalid={error ? true : undefined}
        aria-haspopup="listbox"
        aria-expanded={open}
        disabled={disabled}
        onClick={() => onOpenChange(!open)}
      >
        <span className="truncate">{current.label}</span>
        <Icon name="chevron-down" size={14} className="flex-none text-faint" />
      </button>
      <Popover
        open={open}
        onClose={() => onOpenChange(false)}
        placement={row.menuPlacement}
        viewportAware
        anchorRef={triggerRef}
        variant="menu"
        className="min-w-[220px] text-[13px] text-ink"
      >
        <div
          ref={listboxRef}
          id={listboxId}
          role="listbox"
          aria-label={`${row.label}选项`}
          aria-activedescendant={activeOption ? optionId(row, activeOption) : undefined}
          aria-describedby={error ? errorId : undefined}
          tabIndex={-1}
          onKeyDown={handleListboxKeyDown}
          className="outline-none rounded-btn focus:ring-2 focus:ring-primary/40 focus:ring-inset"
        >
          {row.options.map((option, index) => {
            const selected = option.value === value
            const active = index === activeIndex
            return (
              <button
                key={option.value}
                id={optionId(row, option)}
                type="button"
                role="option"
                aria-selected={selected}
                tabIndex={-1}
                className={`w-full text-left px-3.5 py-2 ${
                  active
                    ? 'bg-primary/10 ring-1 ring-inset ring-primary/40'
                    : 'hover:bg-surface2'
                }`}
                onClick={() => choose(option)}
              >
                <span className="flex items-center justify-between gap-3">
                  <span className={selected ? 'font-medium text-ink' : 'text-ink'}>{option.label}</span>
                  {selected && <span className="text-primaryink" aria-hidden>✓</span>}
                </span>
                <span className="block text-[12px] text-faint mt-0.5">{option.description}</span>
              </button>
            )
          })}
        </div>
      </Popover>
      {error && (
        <div id={errorId}>
          <InlineError variant="text" className="mt-1.5">{error}</InlineError>
        </div>
      )}
    </div>
  )
}
