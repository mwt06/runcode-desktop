import type { VaultEntryView } from '@/core/bridge'

/** 按 URL / 用户名 / 备注本地过滤（大小写不敏感）。 */
export function filterVaultEntries(entries: VaultEntryView[], query: string): VaultEntryView[] {
  const q = query.trim().toLowerCase()
  if (!q) return entries
  return entries.filter((e) => {
    const url = (e.url || e.name || '').toLowerCase()
    const user = (e.username ?? '').toLowerCase()
    const notes = (e.notes ?? '').toLowerCase()
    const name = (e.name ?? '').toLowerCase()
    return url.includes(q) || user.includes(q) || notes.includes(q) || name.includes(q)
  })
}

/** 列表主文案：有 URL 用 URL，否则用 name。 */
export function vaultDisplayURL(e: VaultEntryView): string {
  const u = (e.url ?? '').trim()
  return u || e.name
}
