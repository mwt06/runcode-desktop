import {
  errText,
  getPersonalizationSettings,
  PersonalizationContentScopes,
  readPersonalizationContents,
  savePersonalizationContents,
  savePersonalizationSettings,
  type MemoryScope,
  type PersonalizationContents,
  type PersonalizationSettings,
} from '@/core/bridge'
import type {
  PersonalizationOptionValue,
  PersonalizationRowKey,
  PersonalizationRowSpec,
} from './personalization-options'

export const DEFAULT_PERSONALIZATION_SETTINGS: PersonalizationSettings = {
  style: 'default',
  friendliness: 'default',
  enthusiasm: 'default',
  emoji: 'default',
  visualization: 'default',
  headingsLists: 'default',
}

export const EMPTY_PERSONALIZATION_CONTENTS: PersonalizationContents = {
  global: [],
  workspace: [],
}

export interface PersonalizationControllerDependencies {
  getSettings: () => Promise<PersonalizationSettings>
  readContents: () => Promise<PersonalizationContents>
  saveSettings: (settings: PersonalizationSettings) => Promise<PersonalizationSettings>
  saveContents: (scope: MemoryScope, entries: string[]) => Promise<PersonalizationContents>
  errorText: (error: unknown) => string
}

export interface PersonalizationControllerState {
  settings: PersonalizationSettings
  settingsReady: boolean
  settingsLoading: boolean
  settingsError: string
  contents: PersonalizationContents
  contentsLoading: boolean
  contentsError: string
  openRow: PersonalizationRowKey | null
  savingRow: PersonalizationRowKey | null
  pickerError: { key: PersonalizationRowKey; message: string } | null
  contentBusy: boolean
}

const DEFAULT_DEPENDENCIES: PersonalizationControllerDependencies = {
  getSettings: getPersonalizationSettings,
  readContents: readPersonalizationContents,
  saveSettings: savePersonalizationSettings,
  saveContents: savePersonalizationContents,
  errorText: errText,
}

export function updatePersonalizationSettings(
  settings: PersonalizationSettings,
  key: PersonalizationRowKey,
  value: PersonalizationOptionValue,
): PersonalizationSettings {
  return { ...settings, [key]: value }
}

export async function persistPersonalizationSelection(
  settings: PersonalizationSettings,
  row: PersonalizationRowSpec,
  value: PersonalizationOptionValue,
  save: (next: PersonalizationSettings) => Promise<PersonalizationSettings> = savePersonalizationSettings,
): Promise<{
  settings: PersonalizationSettings
  error: { key: PersonalizationRowKey; message: string } | null
}> {
  try {
    return {
      settings: await save(updatePersonalizationSettings(settings, row.key, value)),
      error: null,
    }
  } catch (error) {
    return {
      settings,
      error: { key: row.key, message: errText(error) },
    }
  }
}

export function commitPersonalizationEntry(entries: string[], index: number, next: string): string[] {
  const copy = entries.slice()
  const trimmed = next.trim()
  if (!trimmed) copy.splice(index, 1)
  else copy[index] = trimmed
  return copy
}

export function deletePersonalizationEntry(entries: string[], index: number): string[] {
  const copy = entries.slice()
  copy.splice(index, 1)
  return copy
}

export class PersonalizationController {
  private state: PersonalizationControllerState = {
    settings: DEFAULT_PERSONALIZATION_SETTINGS,
    settingsReady: false,
    settingsLoading: true,
    settingsError: '',
    contents: EMPTY_PERSONALIZATION_CONTENTS,
    contentsLoading: true,
    contentsError: '',
    openRow: null,
    savingRow: null,
    pickerError: null,
    contentBusy: false,
  }
  private listeners = new Set<() => void>()
  private workspaceGeneration = 0

  constructor(private dependencies: PersonalizationControllerDependencies = DEFAULT_DEPENDENCIES) {}

  getSnapshot = () => this.state

  subscribe = (listener: () => void) => {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  private patch(patch: Partial<PersonalizationControllerState>) {
    this.state = { ...this.state, ...patch }
    this.listeners.forEach((listener) => listener())
  }

  loadWorkspace(_workspace: string): Promise<void> {
    const generation = ++this.workspaceGeneration
    this.patch({
      settingsLoading: true,
      settingsReady: false,
      settingsError: '',
      contents: EMPTY_PERSONALIZATION_CONTENTS,
      contentsLoading: true,
      contentsError: '',
      openRow: null,
      savingRow: null,
      pickerError: null,
      contentBusy: false,
    })

    const settingsLoad = this.dependencies.getSettings()
      .then((settings) => {
        if (generation !== this.workspaceGeneration) return
        this.patch({
          settings,
          settingsReady: true,
          settingsLoading: false,
        })
      })
      .catch((error) => {
        if (generation !== this.workspaceGeneration) return
        this.patch({
          settingsReady: false,
          settingsLoading: false,
          settingsError: this.dependencies.errorText(error),
        })
      })

    const contentsLoad = this.dependencies.readContents()
      .then((contents) => {
        if (generation !== this.workspaceGeneration) return
        this.patch({
          contents,
          contentsLoading: false,
        })
      })
      .catch((error) => {
        if (generation !== this.workspaceGeneration) return
        this.patch({
          contentsLoading: false,
          contentsError: this.dependencies.errorText(error),
        })
      })

    return Promise.all([settingsLoad, contentsLoad]).then(() => {})
  }

  openPicker(row: PersonalizationRowKey | null) {
    this.patch({ openRow: row })
  }

  async selectSetting(row: PersonalizationRowSpec, value: PersonalizationOptionValue) {
    if (!this.state.settingsReady || this.state.savingRow !== null) return
    const generation = this.workspaceGeneration
    const previous = this.state.settings
    this.patch({
      settings: updatePersonalizationSettings(previous, row.key, value),
      savingRow: row.key,
      pickerError: null,
    })

    const result = await persistPersonalizationSelection(
      previous,
      row,
      value,
      this.dependencies.saveSettings,
    )
    if (generation !== this.workspaceGeneration) return
    this.patch({
      settings: result.settings,
      savingRow: null,
      pickerError: result.error,
    })
  }

  async persistContents(scope: MemoryScope, entries: string[]) {
    if (this.state.contentBusy) return
    const generation = this.workspaceGeneration
    this.patch({ contentBusy: true, contentsError: '' })
    try {
      const contents = await this.dependencies.saveContents(scope, entries)
      if (generation !== this.workspaceGeneration) return
      this.patch({ contents, contentBusy: false })
    } catch (error) {
      if (generation !== this.workspaceGeneration) return
      this.patch({
        contentBusy: false,
        contentsError: this.dependencies.errorText(error),
      })
    }
  }

  editContent(scope: MemoryScope, index: number, next: string) {
    const entries = scope === PersonalizationContentScopes.Global
      ? this.state.contents.global
      : this.state.contents.workspace
    return this.persistContents(scope, commitPersonalizationEntry(entries, index, next))
  }

  deleteContent(scope: MemoryScope, index: number) {
    const entries = scope === PersonalizationContentScopes.Global
      ? this.state.contents.global
      : this.state.contents.workspace
    return this.persistContents(scope, deletePersonalizationEntry(entries, index))
  }
}
