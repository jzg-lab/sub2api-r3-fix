import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { illuminate } from '../memberLight'

let resize: (entries: { target: Element; contentRect: { width: number; height: number } }[]) => void
let tick: FrameRequestCallback
const raf = vi.fn((fn: FrameRequestCallback) => { tick = fn; return 12 })
const cancel = vi.fn()
const disconnect = vi.fn()
const draw = vi.fn()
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
  vi.stubGlobal('requestAnimationFrame', raf)
  vi.stubGlobal('cancelAnimationFrame', cancel)
  vi.stubGlobal('devicePixelRatio', 3)
  vi.stubGlobal('ResizeObserver', class {
    constructor(fn: typeof resize) { resize = fn }
    observe() {}
    disconnect = disconnect
  })
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function(this: HTMLCanvasElement, type) {
    expect(type).toBe('2d')
    const noop = () => {}
    return {
      canvas: this, clearRect: draw, setTransform: noop, fillRect: noop, beginPath: noop,
      lineTo: noop, arc: noop, stroke: noop, save: noop, restore: noop,
      translate: noop, scale: noop, rotate: noop, createRadialGradient: () => ({ addColorStop: noop })
    } as unknown as CanvasRenderingContext2D
  })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

it.each([0,1,2,3,4,5,6])('draws view %i on one clock and releases hidden surfaces', scene => {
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
    expect(header.style.getPropertyValue('--vip-reflection')).not.toBe('')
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

it('yields during input, only reducing quality after persistent missed frames', () => {
  vi.spyOn(performance, 'now').mockReturnValue(110)
  const stop = illuminate(root, field, null, 2, 'high', slow)
  try {
    resize([size(field, 1024, 256)])
    tick(100)
    window.dispatchEvent(new Event('scroll'))
    tick(142)
    tick(196)
    tick(230)
    expect(draw).toHaveBeenCalledTimes(2)
    tick(267)
    tick(393)
    expect(slow).not.toHaveBeenCalled()
    const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    for (let i = 1; i <= 40; i++) tick(393+i*92)
    expect(slow).not.toHaveBeenCalled()
    focus.mockReturnValue(true)
    for (let i = 41; i <= 77; i++) tick(393+i*92)
    expect(slow).toHaveBeenCalledOnce()
  } finally {
    stop()
  }
})
