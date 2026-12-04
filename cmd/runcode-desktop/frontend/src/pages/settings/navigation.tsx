import { useEffect, useRef } from 'react'
import { Icon } from '@/ui/icons'
import { type SettingsCategory, type SettingsSectionId } from './navigation-model'
import { SettingsSearch } from './settings-search'
import './settings.css'

const SECTION_ICONS: Record<SettingsSectionId, string> = {
  passport: 'bot',
  login: 'logout',
  mail: 'at',
  session: 'chat',
  personalization: 'sparkles',
  'custom-models': 'plug',
  'model-context': 'settings',
  vision: 'eye',
  'image-generation': 'file-image',
  recorder: 'mic',
  proxy: 'globe',
  runtimes: 'terminal',
  'context-audit': 'shield',
  updates: 'refresh',
  workspace: 'folder',
}

export function SettingsNavigation({
  categories,
  activeId,
  onNavigate,
}: {
  categories: readonly SettingsCategory[]
  activeId: SettingsSectionId | null
  onNavigate: (id: SettingsSectionId) => void
}) {
  const navRef = useRef<HTMLElement>(null)
  useEffect(() => {
    const nav = navRef.current
    if (!nav || nav.scrollHeight <= nav.clientHeight) return
    const item = nav.querySelector<HTMLElement>('[aria-current="location"]')
    if (!item) return
    const box = nav.getBoundingClientRect()
    const at = item.getBoundingClientRect()
    if (at.top < box.top) nav.scrollTop -= box.top - at.top
    else if (at.bottom > box.bottom) nav.scrollTop += at.bottom - box.bottom
  }, [activeId])

  return (
    <nav ref={navRef} aria-label="设置目录" className="settings-nav">
      <h2 className="settings-nav-title">设置</h2>
      <SettingsSearch categories={categories} onSelect={onNavigate} />
      <ul className="settings-nav-groups">
        {categories.map((c) => (
          <li key={c.id} className="settings-nav-group">
            <div className="settings-nav-category" aria-hidden="true">{c.title}</div>
            <ul className="settings-nav-subitems">
              {c.sections.map((s) => {
                const active = s.id === activeId
                return (
                  <li key={s.id}>
                    <button
                      type="button"
                      aria-current={active ? 'location' : undefined}
                      className={`settings-nav-item${active ? ' settings-nav-item-active' : ''}`}
                      onClick={() => onNavigate(s.id)}
                    >
                      <Icon name={SECTION_ICONS[s.id]} size={15} className="settings-nav-item-icon" />
                      <span>{s.title}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </li>
        ))}
      </ul>
    </nav>
  )
}
