import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { illuminate } from '../memberLight'

let resize: (entries: { target: Element; contentRect: { width: number; height: number } }[]) => void
let tick: FrameRequestCallback
const raf = vi.fn((fn: FrameRequestCallback) => { tick = fn; return 12 })
const cancel = vi.fn()
const disconnect = vi.fn()
const observe = vi.fn()
const draw = vi.fn()
const arc = vi.fn()
const fill = vi.fn()
const project = vi.fn()
const dispose = vi.fn()
const prepare = vi.fn(async () => project)
const createRenderer = vi.fn(() => ({ prepare, dispose }))
const load = vi.hoisted(() => vi.fn(async () => ({ default: {} })))
vi.mock('../../user/sky/renderer', () => ({ createRenderer }))
vi.mock('../../user/sky/scenes', () => ({ skies: Array(7).fill(load) }))
const slow = vi.fn()
const size = (target: Element, width = 0, height = 0) => ({ target, contentRect: { width, height } })
const root = document.createElement('main')
const field = document.createElement('div')
const rail = document.createElement('div')
const header = document.createElement('header')
header.className = 'console-header'
root.append(header, field, rail)

beforeEach(() => {
  vi.clearAllMocks()
  document.documentElement.classList.remove('dark')
  vi.stubGlobal('requestAnimationFrame', raf)
  vi.stubGlobal('cancelAnimationFrame', cancel)
  vi.stubGlobal('devicePixelRatio', 3)
  vi.stubGlobal('ResizeObserver', class {
    constructor(fn: typeof resize) { resize = fn }
    observe = observe
    disconnect = disconnect
  })
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function(this: HTMLCanvasElement, type) {
    expect(type).toBe('2d')
    const noop = () => {}
    return {
      canvas: this, clearRect: draw, setTransform: noop, fillRect: fill, beginPath: noop,
      lineTo: noop, arc, stroke: noop, save: noop, restore: noop,
      translate: noop, scale: noop, rotate: noop, createRadialGradient: () => ({ addColorStop: noop })
    } as unknown as CanvasRenderingContext2D
  })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

it.each([0,2])('draws view %i on one clock and releases hidden surfaces', scene => {
  const stop = illuminate(root, field, rail, scene, 'lite', slow)
  try {
    resize([size(field, 685, 171), size(rail)])
    expect(raf).toHaveBeenCalledOnce()
    const mobile = field.querySelector('canvas')!
    expect(mobile.width * mobile.height).toBeLessThanOrEqual(88000)
    expect(rail.children).toHaveLength(0)
    resize([size(rail, 256, 720)])
    const panel = rail.querySelector('canvas')!
    expect(panel.width * panel.height).toBeLessThanOrEqual(50160)
    expect(raf).toHaveBeenCalledOnce()
    tick(100)
    tick(122)
    expect(draw).toHaveBeenCalledTimes(2)
    tick(163)
    expect(draw).toHaveBeenCalledTimes(4)
    expect(!!header.style.getPropertyValue('--vip-reflection')).toBe(scene !== 2)
    resize([size(field)])
    tick(230)
    expect(draw).toHaveBeenCalledTimes(5)
    resize([size(rail)])
    expect(cancel).toHaveBeenCalledWith(12)
    expect(root.querySelector('canvas')).toBeNull()
    resize([size(field, 960, 240)])
    tick(300)
    expect(draw).toHaveBeenCalledTimes(6)
  } finally {
    stop()
  }
  expect(disconnect).toHaveBeenCalledOnce()
  expect(root.querySelector('canvas')).toBeNull()
  expect(header.style.getPropertyValue('--vip-reflection')).toBe('')
})

it('shows sparse glints on different passes above the coastal lights without drawing orbit lines', () => {
  const stop = illuminate(root, null, rail, 2, 'high', slow)
  try {
    resize([size(rail, 256, 720)])
    const heading = () => {
      const points = fill.mock.calls.filter(([, , width]) => width < 2)
      expect(points.length).toBeGreaterThan(1)
      expect(points.length).toBeLessThanOrEqual(5)
      const [[x, y], [u, v]] = points
      return Math.atan2(v-y, u-x)
    }
    tick(1)
    const first = heading()
    for (let i = 1; i <= 30; i++) {
      fill.mockClear()
      tick(1+i*120)
    }
    expect(Math.abs(Math.sin(heading()-first))).toBeGreaterThan(.5)
    expect(arc).not.toHaveBeenCalled()
  } finally { stop() }
})

it('keeps the classic lunar orbit independent of the banner canvas', () => {
  const stop = illuminate(root, field, rail, 1, 'high', slow)
  try {
    expect(observe).toHaveBeenCalledExactlyOnceWith(field)
    resize([size(field, 980, 245)])
    tick(1)
    expect(draw).toHaveBeenCalledOnce()
    expect(rail.children).toHaveLength(0)
  } finally { stop() }
})

it.each([3,4,5,6])('projects scene %i into its own cameras and stops only the hidden one', async scene => {
  const cameras = scene === 4 || scene === 5 ? 1 : 2
  const stop = illuminate(root, field, rail, scene, 'high', slow)
  try {
    resize([size(field, 960, 240), size(rail, 256, 720)])
    expect(field.querySelector('canvas')).toBeNull()
    await vi.dynamicImportSettled()
    expect(raf).toHaveBeenCalledOnce()
    expect(load).toHaveBeenCalledOnce()
    expect(createRenderer).toHaveBeenCalledTimes(cameras)
    expect(createRenderer).toHaveBeenCalledWith(expect.any(HTMLCanvasElement), 'banner')
    expect(prepare).toHaveBeenCalledWith(scene, expect.any(AbortSignal), {})
    tick(50)
    expect(project).toHaveBeenCalledTimes(cameras)
    expect(project).toHaveBeenCalledWith(expect.objectContaining({
      travel: scene === 6 ? 1 : 0, daylight: true, wave: scene === 3 ? 1.45 : -1
    }))
    expect(field.querySelector('.member-panorama')).not.toBeNull()
    const detail = rail.querySelector('canvas')!
    expect(detail.className).toBe(cameras === 1 ? 'member-light' : 'member-panorama')
    if (scene === 6) {
      expect(detail.height / detail.width).toBeCloseTo(720 / 256, 2)
      const { focus, height } = project.mock.calls[1][0]
      expect(focus).toBeGreaterThan(.8)
      expect(focus).toBeLessThan(1)
      expect(Math.abs(height - .5)).toBeLessThan(.08)
    }
    document.documentElement.classList.add('dark')
    tick(100)
    expect(project).toHaveBeenLastCalledWith(expect.objectContaining({ daylight: false }))
    if (scene === 5) {
      const first = arc.mock.calls[0]
      expect(first.slice(0, 2)).toEqual([268, 398])
      expect(arc.mock.calls.some(a => a[2] === first[2] && a[3] > first[3])).toBe(true)
    }
    resize([size(field)])
    expect(dispose).toHaveBeenCalledOnce()
    expect(field.children).toHaveLength(0)
    tick(150)
    expect(project).toHaveBeenCalledTimes(3*cameras-1)
    expect(rail.children).toHaveLength(1)
  } finally {
    stop()
    document.documentElement.classList.remove('dark')
  }
  expect(dispose).toHaveBeenCalledTimes(cameras)
  expect(root.querySelector('canvas')).toBeNull()
})

it('reverses the galaxy exposure in place and resumes a hidden field in the current theme', async () => {
  const stop = illuminate(root, field, null, 4, 'high', slow)
  try {
    resize([size(field, 960, 240)])
    await vi.dynamicImportSettled()
    tick(100)
    document.documentElement.classList.add('dark')
    tick(180)
    tick(260)
    document.documentElement.classList.remove('dark')
    tick(340)
    tick(420)
    document.documentElement.classList.add('dark')
    for (let i = 1; i <= 9; i++) tick(420 + i * 80)
    const frames = project.mock.calls.map(([frame]) => frame)
    expect(frames.slice(0, 5).map(frame => frame.dayMix)).toEqual([1, .875, .75, .875, 1])
    expect(frames.at(-1).dayMix).toBe(0)
    for (const [i, frame] of frames.entries()) {
      expect(frame.time).toBeCloseTo(frames[0].time + i * .08)
      expect([frame.focus, frame.height]).toEqual([frames[0].focus, frames[0].height])
    }
    expect(createRenderer).toHaveBeenCalledOnce()
    resize([size(field)])
    document.documentElement.classList.remove('dark')
    resize([size(field, 960, 240)])
    await vi.dynamicImportSettled()
    tick(1500)
    expect(project).toHaveBeenLastCalledWith(expect.objectContaining({ dayMix: 1 }))
  } finally {
    stop()
    document.documentElement.classList.remove('dark')
  }
})

it('redraws resized galaxies at the same instant without flashing the whole dashboard', async () => {
  const stop = illuminate(root, field, rail, 4, 'high', slow)
  try {
    resize([size(field, 960, 240), size(rail, 256, 720)])
    await vi.dynamicImportSettled()
    tick(100)
    expect(header.style.getPropertyValue('--vip-reflection')).toBe('')
    const canvas = field.querySelector('canvas')!
    const width = vi.spyOn(canvas, 'width', 'set')
    resize([size(field, 960, 240)])
    expect(width).not.toHaveBeenCalled()
    expect(project).toHaveBeenCalledOnce()
    resize([size(field, 800, 200)])
    expect(width).toHaveBeenCalledOnce()
    expect(project).toHaveBeenCalledTimes(2)
    expect(project.mock.calls[1]).toEqual(project.mock.calls[0])
  } finally { stop() }
})

it('never mounts a late panorama or starts a clock after leaving a page', async () => {
  const stop = illuminate(root, field, null, 4, 'high', slow)
  resize([size(field, 960, 240)])
  stop()
  await vi.dynamicImportSettled()
  expect(createRenderer).not.toHaveBeenCalled()
  expect(raf).not.toHaveBeenCalled()
  expect(field.children).toHaveLength(0)
})

it('falls back to the poster if a shader fails or the context is lost', async () => {
  prepare.mockRejectedValueOnce(new Error('unsupported shader'))
  const stop = illuminate(root, field, null, 5, 'high', slow)
  try {
    resize([size(field, 960, 240)])
    await vi.dynamicImportSettled()
    expect(dispose).toHaveBeenCalledOnce()
    expect(field.children).toHaveLength(0)
    resize([size(field, 800, 200)])
    await vi.dynamicImportSettled()
    tick(1)
    field.querySelector('canvas')!.dispatchEvent(new Event('webglcontextlost'))
    expect(dispose).toHaveBeenCalledTimes(2)
    expect(field.children).toHaveLength(0)
    expect(cancel).toHaveBeenCalledWith(12)
  } finally { stop() }
})

it('keeps a live panorama through browser throttling but yields if drawing is slow', async () => {
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  const stop = illuminate(root, field, null, 4, 'high', slow)
  try {
    resize([size(field, 960, 240)])
    await vi.dynamicImportSettled()
    for (let i = 1; i <= 40; i++) tick(i*97)
    expect(slow).not.toHaveBeenCalled()
    expect(field.querySelector('canvas')).not.toBeNull()
    tick(40*97+17)
    for (let i = 41; i <= 77; i++) tick(i*97)
    tick(77*97+17)
    tick(77*97+34)
    expect(slow).toHaveBeenCalledOnce()
  } finally { stop() }
})

it('keeps moving during input, only reducing quality after persistent missed frames', () => {
  const stop = illuminate(root, field, null, 2, 'high', slow)
  try {
    resize([size(field, 1024, 256)])
    tick(100)
    window.dispatchEvent(new Event('scroll'))
    tick(117)
    window.dispatchEvent(new Event('keydown'))
    tick(133)
    tick(150)
    expect(draw).toHaveBeenCalledTimes(4)
    expect(slow).not.toHaveBeenCalled()
    const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    for (let i = 1; i <= 40; i++) tick(393+i*92)
    expect(slow).not.toHaveBeenCalled()
    focus.mockReturnValue(true)
    for (let i = 41; i <= 77; i++) tick(393+i*92)
    expect(slow).not.toHaveBeenCalled()
    tick(393+77*92+17)
    tick(393+77*92+34)
    expect(slow).toHaveBeenCalledOnce()
  } finally {
    stop()
  }
})

it('recolors paused starlight without moving it or waiting for the next frame interval', async () => {
  root.dataset.page = '/vip'
  field.className = 'sky-stage'
  const stop = illuminate(root, null, rail, 4, 'lite', slow)
  try {
    resize([size(rail, 256, 720)])
    await vi.dynamicImportSettled()
    tick(100)
    expect(load).not.toHaveBeenCalled()
    expect(fill).toHaveBeenCalled()
    const centers = () => fill.mock.calls.map(([x,y,w]) => [Math.round(x+w/2), Math.round(y+w/2)])
    const first = centers()
    fill.mockClear()
    field.dataset.skyPaused = 'true'
    document.documentElement.classList.add('dark')
    tick(104)
    expect(draw).toHaveBeenCalledTimes(2)
    expect(centers()).toEqual(expect.arrayContaining(first))
    tick(300)
    expect(draw).toHaveBeenCalledTimes(2)
  } finally {
    delete field.dataset.skyPaused
    field.className = ''
    delete root.dataset.page
    document.documentElement.classList.remove('dark')
    stop()
  }
})

it('uses the dedicated accretion disk view on the membership rail and honors pause', async () => {
  root.dataset.page = '/vip'
  field.className = 'sky-stage'
  const stop = illuminate(root, null, rail, 6, 'high', slow)
  try {
    resize([size(rail, 256, 720)])
    await vi.dynamicImportSettled()
    expect(load).not.toHaveBeenCalled()
    expect(prepare).toHaveBeenCalledWith(6, expect.any(AbortSignal), expect.objectContaining({
      maps: { flecks: expect.stringContaining('filaments.webp') }
    }))
    tick(100)
    field.dataset.skyPaused = 'true'
    tick(500)
    expect(project).toHaveBeenCalledOnce()
    delete field.dataset.skyPaused
    tick(517)
    expect(project).toHaveBeenCalledTimes(2)
  } finally {
    delete field.dataset.skyPaused
    field.className = ''
    delete root.dataset.page
    stop()
  }
})

it.each([
  [60, 60, 30], [90, 45, 30], [120, 60, 30], [144, 72, 36]
])('paces motion evenly at %i Hz', (hz, standard, lite) => {
  for (const quality of ['high', 'lite'] as const) {
    draw.mockClear()
    const stop = illuminate(root, field, null, 2, quality, slow)
    try {
      resize([size(field, 960, 240)])
      for (let i = 1; i <= hz; i++) tick(i * 1000/hz)
      expect(draw).toHaveBeenCalledTimes(quality === 'high' ? standard : lite)
    } finally { stop() }
  }
})
