// Popover is the shared click-away dropdown: a full-screen transparent overlay
// (click closes it, and the event is stopped so dismissing never also triggers
// whatever sits underneath) plus a panel. Existing callers keep the compact
// absolute panel anchored to their nearest `relative` ancestor. Viewport-aware
// callers are portaled to document.body with fixed coordinates so scrollable
// containers cannot clip them; those panels flip vertically and clamp to the
// viewport. `menu` is the compact item-list look; `panel` is the search-picker
// look (column flex, deeper shadow, taller radius). className adds per-site
// sizing (width/max-height).
import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
  type RefObject,
} from 'react'
import { createPortal } from 'react-dom'

export type PopoverPlacement = 'up-left' | 'up-right' | 'up-full' | 'down-left' | 'down-right' | 'down-full'

const POPOVER_POS: Record<PopoverPlacement, string> = {
  'up-left': 'bottom-full left-0 mb-1.5',
  'up-right': 'bottom-full right-0 mb-1.5',
  'up-full': 'bottom-full left-0 right-0 mb-1.5',
  'down-left': 'top-full left-0 mt-1.5',
  'down-right': 'top-full right-0 mt-1.5',
  'down-full': 'top-full left-0 right-0 mt-1.5',
}

const VIEWPORT_PADDING = 8
const VIEWPORT_GAP = 6

type ViewportPosition = {
  top: number
  left: number
  width: number
  maxHeight?: number
}

function clamp(value: number, min: number, max: number) {
  return Math.min(Math.max(value, min), Math.max(min, max))
}

function resolveViewportPosition(
  anchor: DOMRect,
  panel: Pick<DOMRect, 'width' | 'height'>,
  placement: PopoverPlacement,
  viewportWidth: number,
  viewportHeight: number,
): ViewportPosition {
  const belowSpace = Math.max(0, viewportHeight - anchor.bottom - VIEWPORT_GAP - VIEWPORT_PADDING)
  const aboveSpace = Math.max(0, anchor.top - VIEWPORT_GAP - VIEWPORT_PADDING)
  const prefersAbove = placement.startsWith('up')
  const fitsAbove = aboveSpace >= panel.height
  const fitsBelow = belowSpace >= panel.height
  const openAbove = prefersAbove
    ? fitsAbove || aboveSpace >= belowSpace
    : !fitsBelow && aboveSpace > belowSpace
  const availableHeight = openAbove ? aboveSpace : belowSpace
  const renderedHeight = panel.height > 0 ? Math.min(panel.height, availableHeight) : 0
  const top = openAbove
    ? Math.max(VIEWPORT_PADDING, anchor.top - VIEWPORT_GAP - renderedHeight)
    : Math.min(viewportHeight - VIEWPORT_PADDING - renderedHeight, anchor.bottom + VIEWPORT_GAP)
  const availableWidth = Math.max(0, viewportWidth - VIEWPORT_PADDING * 2)
  const width = Math.min(panel.width, availableWidth)
  const preferredLeft = placement.endsWith('left') ? anchor.left : anchor.right - width
  const left = clamp(
    preferredLeft,
    VIEWPORT_PADDING,
    viewportWidth - VIEWPORT_PADDING - width,
  )
  return {
    top,
    left,
    width,
    maxHeight: panel.height > 0 ? Math.max(1, renderedHeight) : undefined,
  }
}

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect

export function Popover({
  open,
  onClose,
  placement,
  variant = 'menu',
  className,
  viewportAware = false,
  anchorRef,
  children,
}: {
  open: boolean
  onClose: () => void
  placement: PopoverPlacement
  variant?: 'menu' | 'panel'
  className?: string
  viewportAware?: boolean
  anchorRef?: RefObject<HTMLElement | null>
  children: ReactNode
}) {
  const panelRef = useRef<HTMLDivElement>(null)
  const [viewportPosition, setViewportPosition] = useState<ViewportPosition | null>(null)
  const portaled = viewportAware && typeof document !== 'undefined'

  useIsomorphicLayoutEffect(() => {
    if (!open || !portaled) {
      setViewportPosition(null)
      return
    }
    const update = () => {
      const anchor = anchorRef?.current
      const panel = panelRef.current
      if (!anchor || !panel) return
      const anchorRect = anchor.getBoundingClientRect()
      const panelRect = panel.getBoundingClientRect()
      const measured = {
        width: panelRect.width || panel.offsetWidth || 220,
        height: panelRect.height || panel.offsetHeight || panel.scrollHeight || 0,
      }
      setViewportPosition(resolveViewportPosition(
        anchorRect,
        measured,
        placement,
        window.innerWidth,
        window.innerHeight,
      ))
    }
    update()
    window.addEventListener('resize', update)
    document.addEventListener('scroll', update, true)
    window.visualViewport?.addEventListener('resize', update)
    return () => {
      window.removeEventListener('resize', update)
      document.removeEventListener('scroll', update, true)
      window.visualViewport?.removeEventListener('resize', update)
    }
  }, [anchorRef, open, placement, portaled])

  if (!open) return null
  const look =
    variant === 'panel'
      ? 'rounded-[13px] shadow-[0_18px_50px_rgba(30,35,60,0.22)] flex flex-col'
      : 'rounded-btn shadow-card py-1'
  const panel = (
    <div
      ref={panelRef}
      data-viewport-popover={portaled ? 'true' : undefined}
      className={`${portaled ? 'fixed overflow-x-hidden overflow-y-auto' : `absolute ${POPOVER_POS[placement]} overflow-hidden`} z-20 bg-surface border border-line2 ${look} ${className ?? ''}`}
      style={portaled ? {
        top: viewportPosition?.top ?? 0,
        left: viewportPosition?.left ?? 0,
        width: viewportPosition?.width,
        minWidth: 0,
        maxHeight: viewportPosition?.maxHeight,
        visibility: viewportPosition ? 'visible' : 'hidden',
      } : undefined}
      onClick={(e) => e.stopPropagation()}
    >
      {children}
    </div>
  )
  const content = (
    <>
      <div className="fixed inset-0 z-10" onClick={(e) => { e.stopPropagation(); onClose() }} />
      {panel}
    </>
  )
  return portaled ? createPortal(content, document.body) : content
}
