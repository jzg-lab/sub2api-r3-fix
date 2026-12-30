import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import MemberSky from '../MemberSky.vue'

const gpu = vi.hoisted(() => ({
  create: vi.fn(), prepare: vi.fn(), clearScene: vi.fn(), paint: vi.fn(), dispose: vi.fn()
}))
vi.mock('../renderer', () => ({ createRenderer: gpu.create }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const levels = ['base', 'bronze', 'silver', 'gold', 'platinum', 'diamond'].map((id, i) => ({
  id, name: id, threshold: i * 100, rate: 0, reward: 0, color: '#304465', icon: 'star', note: ''
}))
function render(animated = true) {
  return mount(MemberSky, { props: { levels, index: 5, level: levels[5], animated, closeUp: false } })
}

let intersect: (visible: boolean) => void
const disconnect = vi.fn()
let tick: FrameRequestCallback
const raf = vi.fn((callback: FrameRequestCallback) => {
  tick = callback
  return 42
})
const cancel = vi.fn()
const motion = { matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() }

beforeEach(() => {
  vi.clearAllMocks()
  gpu.create.mockReturnValue({ prepare: gpu.prepare, clearScene: gpu.clearScene, dispose: gpu.dispose })
  gpu.prepare.mockResolvedValue(gpu.paint)
  motion.matches = false
  vi.stubGlobal('matchMedia', () => motion)
  vi.stubGlobal('WebGL2RenderingContext', class {})
  vi.stubGlobal('requestAnimationFrame', raf)
  vi.stubGlobal('cancelAnimationFrame', cancel)
  vi.stubGlobal('IntersectionObserver', class {
    constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
      intersect = visible => callback([{ isIntersecting: visible }])
    }
    observe() {}
    disconnect = disconnect
  })
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientWidth', 'get').mockReturnValue(1600)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientHeight', 'get').mockReturnValue(780)
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

async function enter() {
  await nextTick()
  intersect(true)
  await nextTick()
  await vi.dynamicImportSettled()
  await flushPromises()
}

it('keeps the correct poster without creating a canvas in static and reduced-motion modes', async () => {
  const view = render(false)
  const poster = view.get('img').attributes('src')
  expect(poster).toBeTruthy()
  expect(view.find('canvas').exists()).toBe(false)
  expect(view.get('.sky-stage').attributes('data-view')).toBe('wide')
  const tall = view.get('source').attributes('srcset')
  expect(tall).toBeTruthy()
  await view.get('.camera button:last-child').trigger('click')
  expect(view.emitted('camera')).toEqual([[true]])
  await view.setProps({ closeUp: true })
  expect(view.get('.sky-stage').attributes('data-view')).toBe('near')
  expect(view.get('.sky-stage').attributes('data-sky')).toBe('singularity')
  expect(view.get('source').attributes('srcset')).not.toBe(tall)
  expect(view.get('img').attributes('src')).not.toBe(poster)
  view.unmount()
  motion.matches = true
  const reduced = render()
  expect(reduced.find('canvas').exists()).toBe(false)
  expect(gpu.create).not.toHaveBeenCalled()
  reduced.unmount()
})

it('only animates in view and reuses one context across tiers, pausing and releasing it on exit', async () => {
  const view = render()
  expect(gpu.create).not.toHaveBeenCalled()
  await enter()
  expect(gpu.prepare).toHaveBeenCalledWith(5, expect.any(AbortSignal), expect.objectContaining({ maps: expect.any(Object) }))
  expect(gpu.paint).toHaveBeenCalled()
  const canvas = view.get('canvas').element
  expect(canvas.width * canvas.height).toBeGreaterThanOrEqual(1600 * 780)
  expect(raf).toHaveBeenCalled()
  intersect(false)
  await nextTick()
  expect(cancel).toHaveBeenCalledWith(42)
  raf.mockClear()
  await view.setProps({ level: levels[3], index: 3 })
  expect(gpu.prepare).toHaveBeenCalledTimes(1)
  expect(gpu.clearScene).toHaveBeenCalledOnce()
  expect(raf).not.toHaveBeenCalled()
  await enter()
  expect(gpu.prepare).toHaveBeenLastCalledWith(3, expect.any(AbortSignal), expect.objectContaining({ maps: expect.any(Object) }))
  expect(gpu.create).toHaveBeenCalledOnce()
  await view.get('[aria-label="membership.pauseSky"]').trigger('click')
  expect(cancel).toHaveBeenLastCalledWith(42)
  await view.get('.sky-pulse').trigger('click')
  expect(view.find('[aria-label="membership.pauseSky"]').exists()).toBe(true)
  expect(gpu.paint).toHaveBeenLastCalledWith(expect.objectContaining({ wave: 0 }))
  view.unmount()
  expect(disconnect).toHaveBeenCalledOnce()
  expect(gpu.dispose).toHaveBeenCalledOnce()
  expect(motion.removeEventListener).toHaveBeenCalledWith('change', expect.any(Function))
})

it.each([2, 4])('renders view %i without layering an unrelated poster and raises detail in full screen', async index => {
  vi.stubGlobal('devicePixelRatio', 2)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientWidth', 'get').mockReturnValue(1920)
  vi.spyOn(HTMLCanvasElement.prototype, 'clientHeight', 'get').mockReturnValue(1080)
  const view = render()
  try {
    view.get('dialog').element.showModal = vi.fn()
    await view.setProps({ level: levels[index], index })
    expect(view.find('picture').exists()).toBe(false)
    await enter()
    const canvas = view.get('canvas').element
    expect([canvas.width, canvas.height]).toEqual([2560, 1440])
    await view.get('.sky-open').trigger('click')
    expect([canvas.width, canvas.height]).toEqual([3200, 1800])
    expect(gpu.prepare).toHaveBeenCalledOnce()
  } finally { view.unmount() }
})

it('selects only the applicable earth maps and keeps launch time across quality changes', async () => {
  const view = render()
  try {
    await view.setProps({ index: 2, level: levels[2], quality: 'lite' })
    await enter()
    const maps = () => gpu.prepare.mock.calls.at(-1)?.[2].maps
    const low = maps()
    tick(100)
    tick(180)
    const time = gpu.paint.mock.calls.at(-1)?.[0].time
    await view.setProps({ quality: 'high' })
    await vi.dynamicImportSettled()
    expect(gpu.prepare).toHaveBeenCalledTimes(2)
    for (const key of ['oceanMap', 'weather', 'cities']) {
      expect(maps()[key]).not.toEqual(low[key])
    }
    expect(maps().noiseMap).toEqual(low.noiseMap)
    expect(gpu.paint).toHaveBeenLastCalledWith(expect.objectContaining({ time }))
    await view.setProps({ quality: 'ultra' })
    expect(gpu.prepare).toHaveBeenCalledTimes(2)
    await view.setProps({ quality: 'lite' })
    await vi.dynamicImportSettled()
    expect(maps()).toEqual(low)
    expect(gpu.create).toHaveBeenCalledOnce()
  } finally { view.unmount() }
})

it('changes the singularity camera on a single paused canvas and hides the switch for other tiers', async () => {
  const view = render()
  await enter()
  const canvas = view.get('canvas').element
  await view.get('[aria-label="membership.pauseSky"]').trigger('click')
  raf.mockClear()
  await view.setProps({ closeUp: true })
  await vi.dynamicImportSettled()
  await flushPromises()
  expect(gpu.prepare).toHaveBeenLastCalledWith(6, expect.any(AbortSignal), expect.objectContaining({ maps: expect.any(Object) }))
  expect(view.get('.camera button:last-child').attributes('aria-pressed')).toBe('true')
  expect(view.get('canvas').element).toBe(canvas)
  expect(gpu.paint).toHaveBeenLastCalledWith(expect.objectContaining({ travel: 1 }))
  expect(view.find('[aria-label="membership.playSky"]').exists()).toBe(true)
  expect(raf).not.toHaveBeenCalled()
  await view.setProps({ index: 4, level: levels[4] })
  await vi.dynamicImportSettled()
  await flushPromises()
  expect(gpu.prepare).toHaveBeenLastCalledWith(4, expect.any(AbortSignal), expect.objectContaining({ maps: expect.any(Object) }))
  expect(view.find('.camera').exists()).toBe(false)
  expect(view.get('.sky-stage').attributes('data-view')).toBeUndefined()
  expect(gpu.create).toHaveBeenCalledOnce()
  view.unmount()
})

it('keeps the live disk moving during load and reverses from the current position without a cut', async () => {
  const view = render()
  await enter()
  const frame = () => ({ ...gpu.paint.mock.calls.at(-1)?.[0] })
  const select = async (closeUp: boolean) => {
    await view.setProps({ closeUp })
    await vi.dynamicImportSettled()
    await flushPromises()
  }
  let finish!: () => void
  gpu.prepare.mockImplementationOnce(() => new Promise(resolve => {
    finish = () => resolve(gpu.paint)
  }))
  await select(true)
  const start = frame()
  tick(100)
  tick(200)
  expect(frame().time).toBeGreaterThan(start.time)
  expect(frame().travel).toBe(0)
  expect(view.find('img').exists()).toBe(false)
  await select(false)
  expect(gpu.prepare.mock.calls.at(-1)?.[1].aborted).toBe(true)
  finish()
  await flushPromises()
  tick(300)
  expect(frame().travel).toBe(0)
  await select(true)
  for (let t = 400; t <= 1400; t += 50) tick(t)
  const mid = frame()
  expect(mid.travel).toBeGreaterThan(.5)
  expect(mid.travel).toBeLessThan(.6)
  await select(false)
  expect(frame()).toEqual(mid)
  tick(1450)
  tick(1500)
  expect(frame().travel).toBeLessThan(mid.travel)
  expect(frame().travel).toBeGreaterThan(0)
  for (let t = 1550; t <= 2550; t += 50) tick(t)
  expect(frame().travel).toBe(0)
  await select(true)
  for (let t = 2600; t <= 4600; t += 50) tick(t)
  expect(frame().travel).toBe(1)
  expect(frame().time).toBeGreaterThan(mid.time)
  expect(gpu.create).toHaveBeenCalledOnce()
  view.unmount()
})

it('keeps near-disk motion at real time at 10 Hz and caps a long frame after a stall', async () => {
  const view = render()
  try {
    await view.setProps({ closeUp: true })
    await enter()
    const clock = () => gpu.paint.mock.calls.at(-1)?.[0].time
    tick(100)
    const start = clock()
    for (let t = 200; t <= 1100; t += 100) tick(t)
    expect(clock() - start).toBeCloseTo(1)
    tick(4100)
    expect(clock() - start).toBeCloseTo(1.12)
  } finally {
    view.unmount()
  }
})

it('stays still after context loss and allows a deliberate restart', async () => {
  const view = render()
  await enter()
  await view.get('canvas').trigger('webglcontextlost')
  expect(view.find('canvas').exists()).toBe(false)
  expect(view.get('img').attributes('src')).toBeTruthy()
  expect(gpu.dispose).toHaveBeenCalledOnce()
  await view.setProps({ animated: false })
  await view.setProps({ animated: true })
  await enter()
  expect(gpu.create).toHaveBeenCalledTimes(2)
  view.unmount()
})

it('cancels a pending texture load so stale results cannot restart a detached card', async () => {
  let complete!: () => void
  gpu.prepare.mockImplementationOnce(() => new Promise(resolve => {
    complete = () => resolve(gpu.paint)
  }))
  const view = render()
  await enter()
  const signal = gpu.prepare.mock.calls[0][1] as AbortSignal
  view.unmount()
  expect(signal.aborted).toBe(true)
  complete()
  await flushPromises()
  expect(gpu.paint).not.toHaveBeenCalled()
  expect(raf).not.toHaveBeenCalled()
})

it('limits the mobile scene, adapts in place and releases the renderer in static mode', async () => {
  const view = render()
  await view.setProps({ quality: 'lite' })
  await enter()
  const canvas = view.get('canvas').element
  expect(canvas.width * canvas.height).toBeLessThan(612000)
  gpu.paint.mockClear()
  tick(100)
  tick(121)
  tick(142)
  expect(gpu.paint).toHaveBeenCalledTimes(2)
  await view.setProps({ quality: 'high' })
  expect(canvas.width * canvas.height).toBeGreaterThan(1000000)
  expect(gpu.create).toHaveBeenCalledOnce()
  const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(false)
  for (let i = 1; i < 110; i++) tick(i * 80 + 200)
  expect(view.emitted('slow')).toBeUndefined()
  expect(canvas.width * canvas.height).toBeGreaterThan(1000000)
  focus.mockReturnValue(true)
  const full = canvas.width
  let time = 109 * 80 + 200
  for (let i = 0; i < 135; i++) tick(time += 97)
  expect(canvas.width).toBe(full)
  expect(view.emitted('slow')).toBeUndefined()
  tick(time += 17)
  // The browser recovers on idle frames only when rendering is the bottleneck.
  for (const count of [19, 19, 19, 43]) {
    for (let i = 0; i < count; i++) tick(time += 80)
    tick(time += 17)
    tick(time += 17)
  }
  expect(canvas.width).toBeLessThan(full)
  expect(view.emitted('slow')).toHaveLength(1)
  await view.setProps({ animated: false, quality: 'static' })
  expect(view.find('canvas').exists()).toBe(false)
  expect(gpu.dispose).toHaveBeenCalledOnce()
  await view.setProps({ animated: true, quality: 'lite', level: levels[4], index: 4 })
  await enter()
  const galaxy = view.get('canvas').element
  expect(galaxy.width * galaxy.height).toBeLessThan(862000)
  expect(gpu.create).toHaveBeenCalledTimes(2)
  view.unmount()
})

it('stops a stalled planet load and allows the next sky to animate again', async () => {
  const view = render()
  try {
    await view.setProps({ index: 1, level: levels[1] })
    await enter()
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    gpu.prepare.mockImplementationOnce(() => new Promise(() => {}))
    await view.setProps({ index: 2, level: levels[2] })
    await vi.dynamicImportSettled()
    const signal = gpu.prepare.mock.calls.at(-1)?.[1] as AbortSignal
    expect(view.find('.sky-loading').exists()).toBe(true)
    await vi.advanceTimersByTimeAsync(15000)
    expect(signal.aborted).toBe(true)
    expect(view.get('img').attributes('src')).toContain('planet.webp')
    vi.useRealTimers()
    await view.setProps({ index: 1, level: levels[1] })
    await enter()
    expect(view.get('.sky-stage').attributes('data-live')).toBe('true')
    expect(view.find('.sky-loading').exists()).toBe(false)
  } finally {
    vi.useRealTimers()
    view.unmount()
  }
})
