import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { monitorBucketStarts } from '../monitorTimeline'
import { monitorCardMetrics } from '../monitorFormat'
import ChannelStatusCard from '@/components/user/monitor/ChannelStatusCard.vue'
import type { MonitorCoverage, MonitorHealth, MonitorMetric } from '@/api/channelMonitorV2'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ locale: { value: 'en' }, t: (key: string, params?: Record<string, unknown>) =>
    key === 'channelMonitorV2.cards.multiplier' ? `Rate ${params?.value}x` : key }),
}))

const coverage: MonitorCoverage = {
  requested_start: '2026-10-08T00:00:00Z', requested_end: '2026-10-08T00:03:00Z',
  coverage_start: '2026-10-08T00:01:00Z', data_through: '2026-10-08T00:02:00Z',
  computed_at: '2026-10-08T00:03:00Z', aggregation_lag_seconds: 60,
  coverage_complete: false, bucket_seconds: 60,
}
const health: MonitorHealth = { overall: 'healthy', error_rate: 'healthy', ttft: 'healthy', cache: 'healthy', score: 100, minimum_sample: 20 }
const metrics: MonitorMetric = {
  request_count: 0, success_requests: 0, error_requests: 0, token_count: 0, rpm: 0, tpm: 0,
  error_rate: 0.02, cache_rate: 0.5, cache_rate_numerator: 0, cache_rate_denominator: 0,
  ttft: { sample_count: 0, p50_ms: 500, p95_ms: 900, avg_ms: 650 },
  duration: { sample_count: 0, p50_ms: 500, p95_ms: 900, avg_ms: 650 },
}

describe('channel cards with public, redacted metrics', () => {
  it('keeps valid rates and latency when absolute counts are redacted', () => {
    expect(monitorCardMetrics(metrics, health)).toEqual({ availability: '98.0%', cache: '50.0%', ttft: '500ms' })
    expect(monitorCardMetrics({ ...metrics, cache_rate: 0 }, health).cache).toBe('0.00%')
  })

  it('does not turn missing evidence into 100% availability or a zero cache rate', () => {
    expect(monitorCardMetrics({ ...metrics, error_rate: 0, ttft: { ...metrics.ttft, p50_ms: null } }, {
      ...health, overall: 'unknown', error_rate: 'unknown', cache: 'unknown', score: null,
    })).toEqual({ availability: '—', cache: '—', ttft: '—' })
  })

  it('distinguishes an empty window from redacted traffic below the score threshold', () => {
    const unscored: MonitorHealth = { ...health, error_rate: 'unknown', overall: 'unknown' }
    const empty = { ...metrics, success_rate: 0, error_rate: 0 }
    expect(monitorCardMetrics(empty, unscored).availability).toBe('—')
    expect(monitorCardMetrics({ ...empty, success_rate: 1 }, unscored).availability).toBe('100.0%')
    expect(monitorCardMetrics({ ...empty, error_rate: 1 }, unscored).availability).toBe('0.00%')
  })

  it('aligns sparse history to the selected range, including interior and trailing gaps', async () => {
    const starts = monitorBucketStarts(coverage)
    const warningHealth: MonitorHealth = { ...health, overall: 'healthy', error_rate: 'warning', score: 95 }
    expect(starts).toHaveLength(3)
    const wrapper = mount(ChannelStatusCard, {
      props: {
        row: { platform: 'openai', group_id: 7, group_name: 'Example', health: warningHealth, metrics,
          buckets: [{ bucket_start: starts[1], health: warningHealth, metrics }] },
        starts, multiplier: 0, countdown: 60,
      },

    })
    const bars = wrapper.findAll('.status-slot')
    expect(bars).toHaveLength(3)
    expect(bars[0].find('span').classes()).toContain('health-unknown')
    expect(bars[0].find('span').attributes('data-state')).toBe('unknown')
    expect(bars[1].find('span').attributes('data-state')).toBe('warning')
    expect(bars[1].find('span').classes()).toContain('health-warning')
    expect(bars[1].find('span').attributes('style')).toContain('height: 70.25%')
    expect(wrapper.text()).toContain('channelMonitorV2.cards.availabilityColorLegend')
    expect(wrapper.text()).toContain('channelMonitorV2.cards.performanceHeightLegend')
    expect(bars[2].find('span').classes()).toContain('health-unknown')
    expect(wrapper.text()).toContain('Rate 0x')
    expect(wrapper.text()).not.toContain('channelMonitorV2.cards.insufficient')
    await bars[1].trigger('focus')
    expect(wrapper.get('[role="tooltip"]').text()).toContain('98.0%')
    await bars[1].trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('[role="tooltip"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps availability color when requests exist but performance metrics are missing', () => {
    const starts = monitorBucketStarts(coverage)
    const wrapper = mount(ChannelStatusCard, {
      props: {
        row: {
          platform: 'openai', group_id: 7, group_name: 'Example',
          health: { ...health, error_rate: 'healthy', ttft: 'unknown', cache: 'unknown', ttft_score: null },
          metrics: {
            ...metrics, request_count: 0, cache_rate_denominator: 0,
            ttft: { ...metrics.ttft, sample_count: 0, p50_ms: null, p95_ms: null },
          },
          buckets: [{
            bucket_start: starts[0],
            health: { ...health, error_rate: 'healthy', ttft: 'unknown', cache: 'unknown', ttft_score: null },
            metrics: {
              ...metrics, request_count: 0, cache_rate_denominator: 0,
              ttft: { ...metrics.ttft, sample_count: 0, p50_ms: null, p95_ms: null },
            },
          }],
        },
        starts: [starts[0]], countdown: 60,
      },
    })

    const bar = wrapper.get('.status-slot span')
    expect(bar.classes()).toContain('health-healthy')
    expect(bar.attributes('data-performance')).toBe('unknown')
    expect(bar.attributes('style')).toContain('height: 50%')
    wrapper.unmount()
  })

  it('supports older coverage and rejects invalid dates', () => {
    expect(monitorBucketStarts({ ...coverage, requested_end: undefined })).toHaveLength(2)
    expect(monitorBucketStarts({ ...coverage, requested_start: 'invalid' })).toEqual([])
  })
})

it('shows a fresh model check even with an empty history and expires it without a reload', async () => {
  const starts = monitorBucketStarts(coverage)
  const checked = coverage.computed_at
  const expires = Date.parse(checked) + 20 * 60_000
  const wrapper = mount(ChannelStatusCard, { props: {
    row: { platform: 'openai', group_id: 7, metrics, health, buckets: [],
      live: { state: 'normal', source: 'probe', model: 'test-model', checked_at: checked, expires_at: new Date(expires).toISOString() } },
    starts, countdown: 60, now: Date.parse(checked),
  } })
  expect(wrapper.get('summary').text()).toContain('channelMonitorV2.cards.compactLive.normal')
  expect(wrapper.get('details').text()).toContain('test-model')
  expect(wrapper.findAll('.status-slot span').every(el => el.attributes('data-state') === 'unknown')).toBe(true)
  await wrapper.setProps({ now: expires })
  expect(wrapper.find('details').exists()).toBe(false)
  expect(wrapper.text()).toContain('channelMonitorV2.cards.compactLive.pending')
  wrapper.unmount()
})
