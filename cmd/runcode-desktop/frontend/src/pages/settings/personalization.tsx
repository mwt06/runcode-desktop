import { useEffect, useState, useSyncExternalStore } from 'react'
import { InlineError } from '@/ui/feedback'
import { Section } from './section'
import {
  PERSONALIZATION_ROWS,
} from './personalization-options'
import { PersonalizationPicker } from './personalization-picker'
import { PersonalizationContentSection } from './personalization-content-section'
import { PersonalizationController } from './personalization-controller'

export function PersonalizationSection({ workspace }: { workspace: string }) {
  const [controller] = useState(() => new PersonalizationController())
  const state = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
    controller.getSnapshot,
  )

  useEffect(() => {
    void controller.loadWorkspace(workspace)
  }, [controller, workspace])

  return (
    <Section title="个性化" hint="用于新对话">
      <div className="flex flex-col gap-4">
        <div className="text-[13px] font-semibold text-ink">回复风格</div>
        {state.settingsError && <InlineError variant="text">{state.settingsError}</InlineError>}
        <div className="divide-y divide-line2">
          {PERSONALIZATION_ROWS.map((row) => (
            <div key={row.key} className="flex items-start justify-between gap-4 py-3 first:pt-0 last:pb-0">
              <div className="min-w-0">
                <div className="text-[13px] text-ink">{row.label}</div>
                <div className="text-[12px] text-muted mt-0.5">{row.description}</div>
              </div>
              <PersonalizationPicker
                row={row}
                value={state.settings[row.key]}
                open={state.openRow === row.key}
                onOpenChange={(open) => controller.openPicker(open ? row.key : null)}
                onSelect={(value) => void controller.selectSetting(row, value)}
                disabled={!state.settingsReady || state.savingRow !== null}
                error={state.pickerError?.key === row.key ? state.pickerError.message : ''}
              />
            </div>
          ))}
        </div>
        <div className="text-[12px] text-faint">
          <span className="font-medium text-muted">新对话生效</span>
          {' '}回复风格更改会在新建对话时生效；当前对话不会被强制重建。
        </div>
        <div className="border-t border-line2 pt-4">
          <PersonalizationContentSection
            workspace={workspace}
            contents={state.contents}
            busy={state.contentsLoading || state.contentBusy}
            error={state.contentsError}
            onEdit={(scope, index, next) => controller.editContent(scope, index, next)}
            onDelete={(scope, index) => controller.deleteContent(scope, index)}
          />
        </div>
      </div>
    </Section>
  )
}
