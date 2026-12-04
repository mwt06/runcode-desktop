// 设置页：左侧目录 + 右侧单卡。可保存卡自带底部「保存 / 取消」。
// image-generation 仅保留 section id，本分支不挂正文。
import { useEffect, useMemo, useState } from 'react'
import { toModelOptions, type ModelOption } from '@/ui/model-picker'
import {
  contextAuditStatus, errText, listCustomModels, saveSettings,
  type CustomModel, type PassportModel, type SessionInfo, type SettingsView,
} from '@/core/bridge'
import { Toggle } from '@/ui/toggle'
import { BRAND } from '@/core/brand'
import { Section } from './section'
import { AccountSection } from './account'
import { SessionSection } from './session'
import { CustomModelsSection } from './custom-models'
import { VisionSection } from './vision'
import { ProxySection } from './proxy'
import { RecorderSection } from './recorder'
import { ContextSection } from './context'
import { ContextAuditSection } from './context-audit'
import { RuntimesSection } from './runtimes'
import { AboutSection } from './about'
import { MailSection } from './mail'
import { InlineError } from '@/ui/feedback'
import { type UpdateController } from '@/session/use-update'
import { useRuntimes } from '@/session/use-runtimes'
import {
  buildSettingsNavigation,
  resolveVisibleSection,
  visibleSectionIds,
  type SettingsSectionId,
} from './navigation-model'
import { SettingsNavigation } from './navigation'
import { SettingsFormActions } from './form-actions'
import './settings.css'

export function SettingsPage({ initial, info, busy, update, onSaved, onSwitchModel, initialSection, sectionToken = 0 }: {
  initial: Partial<SettingsView>
  info: SessionInfo | null
  busy: boolean
  update: UpdateController
  onSaved: (info: SessionInfo) => void
  onSwitchModel: (choice: ModelOption) => void
  initialSection?: SettingsSectionId
  // sectionToken 只在调用方主动打开某一节时递增。可见列表变化不会把它带回来。
  sectionToken?: number
}) {
  const [harmJudgeModel, setHarmJudgeModel] = useState(initial.harmJudgeModel ?? '')
  const [harmJudgeVotes, setHarmJudgeVotes] = useState(initial.harmJudgeVotes ?? 1)
  const [permissionMode, setPermissionMode] = useState(info?.permissionMode || initial.permissionMode || 'interactive')
  const [skipLogin, setSkipLogin] = useState(initial.skipLogin ?? false)
  const [sessionBaseline, setSessionBaseline] = useState(() => ({
    harmJudgeModel: initial.harmJudgeModel ?? '',
    harmJudgeVotes: initial.harmJudgeVotes ?? 1,
    permissionMode: info?.permissionMode || initial.permissionMode || 'interactive',
  }))
  const [loginBaseline, setLoginBaseline] = useState(initial.skipLogin ?? false)
  const [sessionSaving, setSessionSaving] = useState(false)
  const [loginSaving, setLoginSaving] = useState(false)
  const [accountBusy, setAccountBusy] = useState(false)
  const [error, setError] = useState('')
  const [status, setStatus] = useState('')
  const [platformModels, setPlatformModels] = useState<PassportModel[]>([])
  const [activeTenantId, setActiveTenantId] = useState(initial.tenantId ?? '')
  const [customModels, setCustomModels] = useState<CustomModel[]>([])
  const [auditSupported, setAuditSupported] = useState(false)
  const [activeId, setActiveId] = useState<SettingsSectionId>(initialSection ?? 'passport')
  const runtimes = useRuntimes()

  useEffect(() => {
    if (sectionToken === 0) return
    setActiveId(initialSection ?? 'passport')
  }, [sectionToken, initialSection])

  useEffect(() => {
    listCustomModels().then((l) => setCustomModels(l ?? [])).catch(() => {})
    contextAuditStatus().then((s) => setAuditSupported(!!s?.supported)).catch(() => setAuditSupported(false))
  }, [])

  useEffect(() => {
    if (!info?.permissionMode) return
    setPermissionMode(info.permissionMode)
    setSessionBaseline((b) => ({ ...b, permissionMode: info.permissionMode }))
  }, [info?.permissionMode])

  const caps = useMemo(() => ({
    recorderEnabled: !!BRAND.features.recorder,
    auditSupported,
    mailEnabled: true,
  }), [auditSupported])
  const categories = useMemo(() => buildSettingsNavigation(caps), [caps])
  const visible = useMemo(() => visibleSectionIds(categories), [categories])
  useEffect(() => {
    const next = resolveVisibleSection(activeId, visible)
    if (next && next !== activeId) setActiveId(next)
  }, [activeId, visible])

  function navigateTo(id: SettingsSectionId) {
    setError('')
    setStatus('')
    setActiveId(id)
  }

  const switchOpts = toModelOptions(platformModels, customModels)
  const modelOpts = toModelOptions(platformModels, [])

  const sessionDirty =
    permissionMode !== sessionBaseline.permissionMode
    || harmJudgeModel !== sessionBaseline.harmJudgeModel
    || harmJudgeVotes !== sessionBaseline.harmJudgeVotes
  const loginDirty = skipLogin !== loginBaseline

  // 手动保存显式带上当前会话，避免落盘后套到别的焦点会话。
  const sessionSaveId = info?.sessionId ? { sessionId: info.sessionId } : {}

  async function saveSession() {
    setSessionSaving(true)
    setError('')
    setStatus('')
    try {
      const i = await saveSettings({
        ...sessionSaveId,
        permissionMode,
        harmJudgeModel,
        harmJudgeVotes,
        skipLogin: loginBaseline,
      })
      if (i && i.model) onSaved(i)
      setSessionBaseline({ permissionMode, harmJudgeModel, harmJudgeVotes })
      setStatus('会话设置已保存')
    } catch (e) {
      setError(errText(e))
    } finally {
      setSessionSaving(false)
    }
  }

  async function saveLogin() {
    setLoginSaving(true)
    setError('')
    setStatus('')
    try {
      const i = await saveSettings({
        ...sessionSaveId,
        permissionMode: sessionBaseline.permissionMode,
        harmJudgeModel: sessionBaseline.harmJudgeModel,
        harmJudgeVotes: sessionBaseline.harmJudgeVotes,
        skipLogin,
      })
      if (i && i.model) onSaved(i)
      setLoginBaseline(skipLogin)
      setStatus('登录设置已保存')
    } catch (e) {
      setError(errText(e))
    } finally {
      setLoginSaving(false)
    }
  }

  function renderActive() {
    switch (activeId) {
      case 'passport':
        return (
          <AccountSection
            onAccount={(tenantId, models, _ready) => {
              setActiveTenantId(tenantId)
              setPlatformModels(models)
            }}
            onBusy={setAccountBusy}
          />
        )
      case 'login':
        return (
          <Section
            title="登录"
            hint="保存后于下次启动/登出时生效"
            footer={(
              <SettingsFormActions
                dirty={loginDirty}
                saving={loginSaving}
                disabled={accountBusy}
                onCancel={() => setSkipLogin(loginBaseline)}
                onSave={() => void saveLogin()}
              />
            )}
          >
            <label className="flex items-center justify-between gap-3 cursor-pointer">
              <span className="min-w-0">
                <span className="text-[13px]">免登录</span>
                <span className="block text-[12px] text-muted mt-0.5">关闭（默认）时启动强制登录通行证；开启后未登录也可直接进入并使用本地自定义模型。</span>
              </span>
              <Toggle on={skipLogin} onChange={setSkipLogin} />
            </label>
          </Section>
        )
      case 'session':
        return (
          <SessionSection
            currentModel={info?.model ?? ''}
            switchOpts={switchOpts}
            onSwitchModel={onSwitchModel}
            busy={busy}
            permissionMode={permissionMode}
            onPermissionMode={setPermissionMode}
            harmJudgeModel={harmJudgeModel}
            onHarmJudgeModel={setHarmJudgeModel}
            harmJudgeVotes={harmJudgeVotes}
            onHarmJudgeVotes={setHarmJudgeVotes}
            modelOpts={modelOpts}
            footer={(
              <SettingsFormActions
                dirty={sessionDirty}
                saving={sessionSaving}
                disabled={accountBusy}
                onCancel={() => {
                  setPermissionMode(sessionBaseline.permissionMode)
                  setHarmJudgeModel(sessionBaseline.harmJudgeModel)
                  setHarmJudgeVotes(sessionBaseline.harmJudgeVotes)
                }}
                onSave={() => void saveSession()}
              />
            )}
          />
        )
      case 'custom-models':
        return <CustomModelsSection models={customModels} onChanged={setCustomModels} />
      case 'model-context':
        return <ContextSection tenantId={activeTenantId} platform={platformModels} custom={customModels} disabled={accountBusy} />
      case 'vision':
        return <VisionSection tenantId={activeTenantId} platform={platformModels} custom={customModels} onPlatformChanged={setPlatformModels} />
      case 'recorder':
        return BRAND.features.recorder ? <RecorderSection /> : null
      case 'proxy':
        return <ProxySection />
      case 'runtimes':
        return <RuntimesSection runtimes={runtimes} />
      case 'context-audit':
        return <ContextAuditSection />
      case 'updates':
        return <AboutSection update={update} />
      case 'workspace':
        return (
          <Section title="工作区">
            <div className="font-mono text-[13px] text-muted break-all">{info?.cwd || '—'}</div>
          </Section>
        )
      case 'mail':
        return <MailSection />
      case 'image-generation':
        return null
      default:
        return null
    }
  }

  return (
    <div className="settings-layout">
      <div className="settings-nav-column">
        <SettingsNavigation categories={categories} activeId={activeId} onNavigate={navigateTo} />
      </div>
      <div className="settings-content-scroll">
        <div className="settings-content">
          {error && <InlineError variant="text">{error}</InlineError>}
          {status && <p role="status" className="text-[12px] text-muted m-0">{status}</p>}
          {renderActive()}
        </div>
      </div>
    </div>
  )
}
