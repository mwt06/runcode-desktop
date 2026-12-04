import { describe, expect, it } from 'vitest'
import { formatMailUserError } from '@/core/mail-user-error'
import { canAdvanceFromStep1, initialWizardStep, mailHostForVersion, mailTestStillValid } from '@/core/mail-settings'
import { MailVersions } from '@/core/bridge'

describe('mail settings helpers', () => {
  it('版本决定 SMTP 主机，未知版本回到标准版', () => {
    expect(mailHostForVersion(MailVersions.Standard)).toBe('smtp.qiye.aliyun.com')
    expect(mailHostForVersion(MailVersions.XC)).toBe('smtp.xc.aliyun.com')
    expect(mailHostForVersion(MailVersions.HK)).toBe('smtphk.qiye.aliyun.com')
    expect(mailHostForVersion('other')).toBe('smtp.qiye.aliyun.com')
  })

  it('地址或密码一变，旧连接测试就失效', () => {
    const draft = { address: 'a@example.com', version: MailVersions.Standard, password: 'secret' }
    expect(canAdvanceFromStep1('a@example.com')).toBe(true)
    expect(canAdvanceFromStep1('not-an-email')).toBe(false)
    expect(mailTestStillValid(null, draft)).toBe(false)
    const fp = `${draft.address}\n${draft.version}\n${draft.password}`
    expect(mailTestStillValid(fp, draft)).toBe(true)
    expect(mailTestStillValid(fp, { ...draft, password: 'changed' })).toBe(false)
  })

  it('已保存账号从确认收信步开始，未接入从第一步开始', () => {
    expect(initialWizardStep(false, 'saved')).toBe(1)
    expect(initialWizardStep(true, 'saved')).toBe(5)
    expect(initialWizardStep(true, 'receipt_confirmed')).toBe(5)
    expect(initialWizardStep(true, 'guiding')).toBe(1)
  })

  it('校验错误翻成中文，未知英文去掉 mail 前缀', () => {
    expect(formatMailUserError('mail: invalid input: empty subject')).toBe('请填写主题')
    expect(formatMailUserError('mail: 请先接入邮箱')).toBe('请先接入邮箱')
    expect(formatMailUserError('')).toBe('操作失败')
  })
})
