import type { SkyQuality } from '@/stores/membership'

// Align to whole refreshes. On 60/120/144 Hz panels this yields 60/60/72
// frames per second without alternating short and long presentation times.
const standard = { gap: 12, late: 40 }
const lite = { gap: 26, late: 64 }
export const framePacing = (quality: SkyQuality) => quality === 'lite' ? lite : standard

// A focused tab can be rate-limited even with no drawing. Let queued frames
// drain, then lower quality only if the browser recovers without that work.
export function frameProbe() {
  let misses = 0
  let probing = 0
  let throttled = false
  return (delta: number, late: number, limit: number) => {
    if (!delta || delta >= 1000 || !document.hasFocus()) {
      misses = probing = 0
      throttled = false
    } else if (probing) {
      if (--probing) return 'skip'
      throttled = delta >= late
      if (!throttled) return 'reduce'
    } else if (delta <= late) {
      throttled = false
      misses = Math.max(0, misses - 1)
    } else if (!throttled && ++misses > limit) {
      misses = 0
      probing = 2
      return 'skip'
    }
    return 'draw'
  }
}
