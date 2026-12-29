import { describe, expect, it } from 'vitest'
import status from '@/views/user/ChannelStatusV2View.vue?raw'
import admin from '@/views/admin/ChannelMonitorView.vue?raw'
import matrix from '../RelayPulseMatrix.vue?raw'
import settings from '../MonitorSettingsPanel.vue?raw'

describe('channel monitor layout', () => {
  it('keeps the summary before the trend and avoids a desktop minimum page width', () => {
    expect(status).toMatch(/summaryAria[\s\S]*<MonitorTrendChart\b/)
    expect(status).not.toMatch(/min-width:\s*980px|min-w-\[980px\]/)
  })

  it.each([status, matrix, settings])('bounds scrolling inside dense panels (%#)', (source) => {
    expect(source).toMatch(/max-h-\[/)
    expect(source).toMatch(/overflow-(?:y-)?auto/)
  })

  it('keeps monitor settings in the admin tabs', () => {
    expect(admin).toContain('tab-active')
    expect(admin).toContain('<MonitorSettingsPanel')
  })
})
