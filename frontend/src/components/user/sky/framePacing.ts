import type { SkyQuality } from '@/stores/membership'

// Align to whole refreshes. On 60/120/144 Hz panels this yields 60/60/72
// frames per second without alternating short and long presentation times.
const standard = { gap: 12, late: 40 }
const lite = { gap: 26, late: 64 }
export const framePacing = (quality: SkyQuality) => quality === 'lite' ? lite : standard
