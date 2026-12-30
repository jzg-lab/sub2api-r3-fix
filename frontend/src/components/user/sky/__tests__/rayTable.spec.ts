import { describe, expect, it } from 'vitest'
import { rayTable } from '../rayTable'

function inverseRadius(table: ReturnType<typeof rayTable>, x: number, row: number) {
  const offset = 2 * (x + row * table.width)
  return (256 * table.paths[offset] + table.paths[offset + 1]) / 131070
}

describe('singularity camera rays', () => {
  it('starts the panorama at infinity and separates captured and escaping rays', () => {
    const wide = rayTable()
    const inside = Math.floor(.2 * wide.width)
    const outside = Math.floor(.6 * wide.width)
    expect(inverseRadius(wide, inside, 0)).toBe(0)
    expect(inverseRadius(wide, inside, wide.height - 1)).toBe(.5)
    expect(inverseRadius(wide, outside, wide.height - 1)).toBe(0)
    expect(wide.bending[2 * outside]).toBeGreaterThan(0)
  })

  it('starts near the disk and approaches the photon sphere along the critical ray', () => {
    const near = rayTable('near')
    expect(near.bending).toHaveLength(0)
    expect(inverseRadius(near, 0, 0)).toBeCloseTo(1 / 10.5, 5)
    expect(inverseRadius(near, 0, near.height - 1)).toBeCloseTo(1 / 3, 2)
  })

  it('preserves the null orbit first integral at the turning point of each escaping ray', () => {
    const near = rayTable('near')
    for (const fraction of [.15, .32, .5, .84, .99]) {
      const x = Math.floor(fraction * near.width)
      const b = Math.sqrt(27) * (1 + ((x + .5) / near.width) ** 2)
      let peak = 0
      for (let y = 0; y < near.height; y++) peak = Math.max(peak, inverseRadius(near, x, y))
      // At closest approach du/dφ = 0. Allow for sampling between rows.
      expect(peak ** 2 * (1 - 2 * peak)).toBeCloseTo(1 / b ** 2, 4)
      expect(inverseRadius(near, x, near.height - 1)).toBe(0)
    }
  })
})

it('reuses the camera tables when switching back and forth', () => {
  const wide = rayTable()
  const near = rayTable('near')
  expect(rayTable('wide')).toBe(wide)
  expect(rayTable('near')).toBe(near)
})
