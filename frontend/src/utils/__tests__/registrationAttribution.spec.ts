import { beforeEach, describe, expect, it } from 'vitest'
import {
  buildRegistrationAttribution,
  captureInitialLandingAttribution,
  captureRegistrationCampaign,
  clearRegistrationCampaign,
} from '../registrationAttribution'

describe('registrationAttribution', () => {
  beforeEach(() => {
    clearRegistrationCampaign()
    window.history.replaceState(null, '', '/')
  })

  it('captures external referrer, sanitized url, landing path, and click id on initial boot', () => {
    captureInitialLandingAttribution('?gclid=abc123', {
      pathname: '/blog/deepseek-api-pricing/',
      referrer: 'https://www.google.de/search?q=cheap+deepseek+api#top',
      currentHost: 'openmo.dev',
    })

    expect(buildRegistrationAttribution()).toEqual({
      click_id_type: 'gclid',
      referrer_host: 'google.de',
      referrer_url: 'https://www.google.de/search',
      landing_path: '/blog/deepseek-api-pricing',
    })
  })

  it('ignores self-domain referrers and preserves first-touch across tabs via localStorage', () => {
    captureInitialLandingAttribution('', {
      pathname: '/compare/openrouter',
      referrer: 'https://chatgpt.com/c/12345?secret=1',
      currentHost: 'openmo.dev',
    })

    // Simulate opening a new tab (empty sessionStorage) navigating internally
    sessionStorage.clear()
    captureInitialLandingAttribution('', {
      pathname: '/pricing/deepseek',
      referrer: 'https://openmo.dev/compare/openrouter',
      currentHost: 'openmo.dev',
    })

    expect(buildRegistrationAttribution()).toEqual({
      referrer_host: 'chatgpt.com',
      referrer_url: 'https://chatgpt.com/c/12345',
      landing_path: '/compare/openrouter',
    })
  })

  it('upgrades a direct first touch when user later arrives with an external UTM or referrer', () => {
    captureInitialLandingAttribution('', {
      pathname: '/',
      referrer: '',
      currentHost: 'openmo.dev',
    })
    expect(buildRegistrationAttribution()).toEqual({
      landing_path: '/',
    })

    captureInitialLandingAttribution('?utm_source=perplexity&utm_campaign=launch', {
      pathname: '/model-plaza',
      referrer: 'https://www.perplexity.ai/search/openmo',
      currentHost: 'openmo.dev',
    })

    expect(buildRegistrationAttribution()).toEqual({
      utm_source: 'perplexity',
      utm_campaign: 'launch',
      referrer_host: 'perplexity.ai',
      referrer_url: 'https://www.perplexity.ai/search/openmo',
      landing_path: '/model-plaza',
    })
  })

  it('captures ?ref= parameter as fallback utm_source when utm_source is absent', () => {
    captureRegistrationCampaign('?ref=producthunt', {
      pathname: '/register',
      referrer: '',
      currentHost: 'openmo.dev',
    })
    expect(buildRegistrationAttribution()).toEqual({
      utm_source: 'producthunt',
      click_id_type: 'ref',
    })
  })
})
