import { beforeEach, describe, expect, it, vi } from 'vitest'
import { clearDraftSeen, isDraftSeen, markDraftSeen } from './draft-seen'

const mem = new Map<string, string>()

describe('draft seen', () => {
  beforeEach(() => {
    mem.clear()
    vi.stubGlobal('localStorage', {
      getItem: (key: string) => mem.get(key) ?? null,
      setItem: (key: string, value: string) => { mem.set(key, value) },
      removeItem: (key: string) => { mem.delete(key) },
      clear: () => mem.clear(),
    })
  })

  it('未点开的草稿不算已读，点开后记住，清除后恢复', () => {
    expect(isDraftSeen('d1')).toBe(false)
    markDraftSeen('d1')
    expect(isDraftSeen('d1')).toBe(true)
    expect(isDraftSeen('d2')).toBe(false)
    clearDraftSeen('d1')
    expect(isDraftSeen('d1')).toBe(false)
  })

  it('空 id 视为已读，避免无目标时亮点', () => {
    expect(isDraftSeen('')).toBe(true)
  })
})
