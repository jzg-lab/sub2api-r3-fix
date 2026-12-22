import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AccountRecentStatsCell from '../AccountRecentStatsCell.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const stats = {
  successes: 9, failures: 1, attempts: 10, success_rate: 0.9,
  cache_hit_rate: 0.8, ttft_avg_ms: 1250, latency_samples: 9,
  last_observed_at: 1, consecutive_failures: 0
}

describe('AccountRecentStatsCell', () => {
  it('shows success samples, cache rate and first token latency', () => {
    const wrapper = mount(AccountRecentStatsCell, { props: { stats } })
    expect(wrapper.text()).toContain('90.00%')
    expect(wrapper.text()).toContain('recentStats.succeeded 9')
    expect(wrapper.text()).toContain('recentStats.failed 1')
    expect(wrapper.text()).toContain('80.00%')
    expect(wrapper.text()).toContain('1.25 s')
    expect(wrapper.text()).not.toContain('fewSamples')
  })

  it('omits missing first-token timing without dropping successful attempts or cache hits', () => {
    const wrapper = mount(AccountRecentStatsCell, { props: { stats: {
      ...stats, successes: 33, attempts: 33, failures: 0, success_rate: 1,
      cache_hit_rate: 0.8246, ttft_avg_ms: null, latency_samples: 0
    } } })
    expect(wrapper.text()).toContain('100.00%')
    expect(wrapper.text()).toContain('82.46%')
    expect(wrapper.text()).not.toContain('recentStats.ttft')
    expect(wrapper.text()).not.toContain('—')
  })

  it('distinguishes unknown data from a measured zero', () => {
    expect(mount(AccountRecentStatsCell).text()).toContain('noData')
    const wrapper = mount(AccountRecentStatsCell, { props: { stats: { ...stats, successes: 0, failures: 10, success_rate: 0, cache_hit_rate: null, ttft_avg_ms: null } } })
    expect(wrapper.text()).toContain('0.00%')
    expect(wrapper.text()).toContain('recentStats.failed 10')
    expect(wrapper.text()).toContain('—')
  })

  it('only shows 100% when no failures occurred', () => {
    const full = mount(AccountRecentStatsCell, { props: { stats: {
      ...stats, successes: 10, failures: 0, success_rate: 1
    } } })
    expect(full.text()).toContain('100.00%')
    expect(full.text()).toContain('recentStats.failed 0')
    const rounded = mount(AccountRecentStatsCell, { props: { stats: {
      ...stats, successes: 29999, failures: 1, attempts: 30000, success_rate: 29999 / 30000
    } } })
    expect(rounded.text()).toContain('>99.99%')
    expect(rounded.text()).not.toContain('100.00%')
    expect(rounded.text()).toContain('recentStats.failed 1')
  })

  it('marks sparse samples and does not show stale statistics after a fetch error', () => {
    expect(mount(AccountRecentStatsCell, { props: { stats: { ...stats, attempts: 1, successes: 1, failures: 0, success_rate: 1 } } }).text()).toContain('fewSamples')
    const wrapper = mount(AccountRecentStatsCell, { props: { stats, unavailable: true } })
    expect(wrapper.text()).toContain('unavailable')
    expect(wrapper.text()).not.toContain('90.00%')
  })
})
