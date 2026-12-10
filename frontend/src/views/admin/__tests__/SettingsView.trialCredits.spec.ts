import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const settingsViewPath = resolve(dirname(fileURLToPath(import.meta.url)), '../SettingsView.vue')
const settingsViewSource = readFileSync(settingsViewPath, 'utf8')

describe('Admin SettingsView — Trial Credits & Japan Tokushoho settings', () => {
  it('wires all trial_credit_* fields and Google/GitHub provider checkboxes', () => {
    expect(settingsViewSource).toContain('data-testid="trial-credits-settings-card"')
    expect(settingsViewSource).toContain('v-model="form.trial_credit_enabled"')
    expect(settingsViewSource).toContain('v-model.number="form.trial_credit_signup_amount"')
    expect(settingsViewSource).toContain('v-model="form.trial_credit_require_email_verified"')
    expect(settingsViewSource).toContain('v-model.number="form.trial_credit_oauth_bind_amount"')
    expect(settingsViewSource).toContain('v-model.number="form.trial_credit_max_per_user"')
    expect(settingsViewSource).toContain('v-model="trialCreditGoogleEnabled"')
    expect(settingsViewSource).toContain('v-model="trialCreditGithubEnabled"')
    expect(settingsViewSource).toContain('trial_credit_oauth_providers:')
    expect(settingsViewSource).toContain('data-testid="trial-credit-allowed-groups"')
    expect(settingsViewSource).toContain('trial_credit_allowed_group_ids:')
  })

  it('wires Japan Commercial Disclosure (jp_tokushoho_content_md) inside Receipt & Brand Support card', () => {
    expect(settingsViewSource).toContain('data-testid="jp-tokushoho-textarea"')
    expect(settingsViewSource).toContain('v-model="form.jp_tokushoho_content_md"')
    expect(settingsViewSource).toContain('jp_tokushoho_content_md:')
  })
})
