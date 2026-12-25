import { expect, it, vi } from 'vitest'
import { cameraMotion, drift, flybyAngle, recoil } from '../camera'

it('accelerates the spiral during the flyby and coasts to a new angle', () => {
  expect(flybyAngle(-1)).toBe(0)
  const turns = Array.from({ length: 33 }, (_, i) => flybyAngle(i / 10))
  const speeds = turns.slice(1).map((angle, i) => angle - turns[i])
  expect(Math.min(...speeds)).toBeGreaterThan(0)
  expect(speeds[15]).toBeGreaterThan(5 * Math.max(speeds[0], speeds[31]))
  expect(flybyAngle(3.65)).toBe(flybyAngle(5))
})

it('loops gently, has a stronger first shock and settles inside the fixed crop', () => {
  drift(18).forEach((v, i) => expect(v).toBeCloseTo(drift(0)[i], 9))
  expect(recoil(0)).toEqual([0, 0, 0])
  const shake = Array.from({ length: 151 }, (_, i) => Math.hypot(...recoil(i/60)))
  const idle = Array.from({ length: 361 }, (_, i) => Math.hypot(...drift(i/20)))
  expect(Math.max(...idle)).toBeGreaterThan(.1)
  expect(Math.max(...shake)).toBeGreaterThan(3 * Math.max(...idle))
  expect(Math.max(...shake) + Math.max(...idle)).toBeLessThan(2)
  expect(Math.max(...shake.slice(72))).toBeLessThan(.2)
  expect(shake[150]).toBeLessThan(.002)
  expect(recoil(.20)).toEqual([0, 0, 0])
  expect(Math.hypot(...recoil(.28))).toBeGreaterThan(.75)
})

it('adds a fast vertical tremor near the disk without exposing corners during a pulse', () => {
  const near = Array.from({ length: 541 }, (_, i) => drift(i/30, true))
  near[540].forEach((v, i) => expect(v).toBeCloseTo(near[0][i], 9))
  const travel = (close: boolean) => near.slice(1).reduce((sum, _, i) =>
    sum + Math.abs(drift((i+1)/30, close)[1] - drift(i/30, close)[1]), 0)
  expect(travel(true)).toBeGreaterThan(4 * travel(false))
  const pulse = Array.from({ length: 151 }, (_, i) => recoil(i/60, true))
  // Vertical reach of a rotated corner up to 4:1, in percent of canvas height.
  const extent = (frames: number[][]) => Math.max(...frames.map(([, y, angle]) =>
    Math.abs(y) + 200 * Math.abs(angle) * Math.PI / 180))
  expect(extent(near) + extent(pulse)).toBeLessThan(100 * 2.5 / 105)
  expect(recoil(.20, true)).toEqual([0, 0, 0])
  expect(Math.abs(recoil(.28, true)[1])).toBeGreaterThan(1)
})

it('shakes without zooming, pauses both motions and releases them on scene change', () => {
  const animate = vi.fn((_frames: Keyframe[]) => ({
    currentTime: 575, playState: 'running', pause: vi.fn(), play: vi.fn(), cancel: vi.fn()
  }))
  const camera = cameraMotion(Object.assign(document.createElement('canvas'), { animate }))
  camera.pulse()
  expect(animate).toHaveBeenCalledTimes(2)
  expect(JSON.stringify(animate.mock.calls)).not.toMatch(/scale|perspective|translateZ/i)
  expect(camera.pulseTime()).toBe(.575)
  camera.running(false)
  camera.running(true)
  camera.dispose()
  for (const animation of animate.mock.results) {
    expect(animation.value.pause).toHaveBeenCalledOnce()
    expect(animation.value.play).toHaveBeenCalledOnce()
    expect(animation.value.cancel).toHaveBeenCalledOnce()
  }
})
