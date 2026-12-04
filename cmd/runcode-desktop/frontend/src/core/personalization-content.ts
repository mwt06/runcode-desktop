import { readMemory, saveMemory } from './protocol/commands'
import type { MemoryInfo, MemoryScope } from './protocol/types'

export type PersonalizationContents = {
  global: string[]
  workspace: string[]
}

export const PersonalizationContentScopes = {
  Global: 'user',
  Workspace: 'project',
} as const

export const PERSONALIZATION_PERMISSION_ROW = {
  op: '待办 / 个性化',
  q: 'TodoWrite · Remember',
  cells: ['allow', 'allow', 'allow', 'allow'],
}

function fromMemoryInfo(info: MemoryInfo | null): PersonalizationContents {
  return {
    global: info?.user ?? [],
    workspace: info?.project ?? [],
  }
}

export async function readPersonalizationContents(): Promise<PersonalizationContents> {
  return fromMemoryInfo(await readMemory())
}

export async function savePersonalizationContents(
  scope: MemoryScope,
  entries: string[],
): Promise<PersonalizationContents> {
  return fromMemoryInfo(await saveMemory({ scope, entries }))
}
