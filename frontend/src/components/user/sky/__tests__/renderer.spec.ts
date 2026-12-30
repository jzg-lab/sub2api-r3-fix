import { afterEach, expect, it, vi } from 'vitest'
import { createRenderer } from '../renderer'

afterEach(() => { vi.unstubAllGlobals() })

function context() {
  const canvas = document.createElement('canvas')
  const gl = {
    getExtension: () => null, createTexture: vi.fn(() => ({})), deleteTexture: vi.fn(), createProgram: () => ({}),
    createShader: () => ({}), getProgramParameter: () => true, getShaderParameter: () => true,
    getUniformLocation: () => null, drawArrays: vi.fn(), blendColor: vi.fn(),
    activeTexture: vi.fn(), bindTexture: vi.fn(), texImage2D: vi.fn(), texParameteri: vi.fn(),
    generateMipmap: vi.fn(), useProgram: vi.fn(), shaderSource: vi.fn(), compileShader: vi.fn(),
    attachShader: vi.fn(), deleteShader: vi.fn(), linkProgram: vi.fn(), deleteProgram: vi.fn(),
    uniform1i: vi.fn(), uniform1f: vi.fn(), uniform2f: vi.fn(), viewport: vi.fn(),
    disable: vi.fn(), enable: vi.fn(), blendFunc: vi.fn()
  }
  vi.spyOn(canvas, 'getContext').mockReturnValue(gl as unknown as WebGL2RenderingContext)
  vi.stubGlobal('Image', function () {
    return Object.assign(document.createElement('img'), { decode: () => Promise.resolve() })
  })
  return { canvas, gl }
}

it('drops all pending texture requests when leaving a scene before decode finishes', async () => {
  const { canvas, gl } = context()
  vi.stubGlobal('createImageBitmap', undefined)
  const images: HTMLImageElement[] = []
  vi.stubGlobal('Image', function () {
    const image = document.createElement('img')
    image.decode = () => Promise.resolve()
    images.push(image)
    return image
  })

  const controller = new AbortController()
  const pending = createRenderer(canvas).prepare(2, controller.signal, {
    maps: { oceanMap: 'earth.webp', weather: 'clouds.webp' }, shared: '', surface: ''
  })
  expect(images.map(image => image.getAttribute('src'))).toEqual(['earth.webp', 'clouds.webp'])
  controller.abort()
  await pending
  expect(images.every(image => !image.hasAttribute('src'))).toBe(true)
  expect(gl.createTexture).not.toHaveBeenCalled()
  expect(gl.deleteProgram).toHaveBeenCalledOnce()
})

it('shares the dust map across lenses, blends only in transit and releases the departing view', async () => {
  const { canvas, gl } = context()
  const renderer = createRenderer(canvas)
  const lens = (tier: number) => renderer.prepare(tier, new AbortController().signal, {
    maps: { flecks: 'filaments.webp', disk: tier + '.webp' }, shared: '', surface: ''
  })
  const frame = { time: 1, wave: -1, x: 0, y: 0, focus: .54, height: .459, travel: 0 }
  await lens(5)
  const push = await lens(6)
  push!(frame)
  expect(gl.drawArrays).toHaveBeenCalledOnce()
  push!({ ...frame, travel: .72 })
  expect(gl.drawArrays).toHaveBeenCalledTimes(3)
  expect(gl.blendColor.mock.calls[0][3]).toBeCloseTo(.5)
  const pull = await lens(5)
  expect(gl.createTexture).toHaveBeenCalledTimes(3)
  expect(gl.deleteTexture).not.toHaveBeenCalled()
  pull!(frame)
  expect(gl.deleteTexture).toHaveBeenCalledOnce()
  expect(gl.deleteTexture.mock.calls[0][0]).toBe(gl.createTexture.mock.results[2].value)
  renderer.clearScene()
  expect(gl.deleteTexture).toHaveBeenCalledTimes(3)
  expect(new Set(gl.deleteTexture.mock.calls.map(([texture]) => texture)).size).toBe(3)
})

it('reuses the satellite noise map and releases decoded Earth bitmaps after upload', async () => {
  const { canvas, gl } = context()
  const renderer = createRenderer(canvas)
  const moon = { close: vi.fn() }
  const earth = { close: vi.fn() }
  const fetch = vi.fn(async () => new Response('texture'))
  vi.stubGlobal('fetch', fetch)
  vi.stubGlobal('createImageBitmap', vi.fn().mockResolvedValueOnce(moon).mockResolvedValueOnce(earth))
  const signal = new AbortController().signal
  const scene = { shared: '', surface: '', maps: { noiseMap: 'noise.webp', moonMap: 'moon.webp' } }
  await renderer.prepare(1, signal, scene)
  await renderer.prepare(2, signal, { ...scene, maps: { noiseMap: 'noise.webp', oceanMap: 'earth.webp' } })
  expect(fetch).toHaveBeenCalledWith('moon.webp', { signal })
  expect(fetch).toHaveBeenCalledWith('earth.webp', { signal })
  expect(gl.createTexture).toHaveBeenCalledTimes(3)
  expect(gl.deleteTexture).toHaveBeenCalledOnce()
  expect(gl.texImage2D.mock.calls.at(-1)?.at(-1)).toBe(earth)
  expect(moon.close).toHaveBeenCalledOnce()
  expect(earth.close).toHaveBeenCalledOnce()
  renderer.clearScene()
  expect(new Set(gl.deleteTexture.mock.calls.map(([texture]) => texture)).size).toBe(3)
})

it('discards pending shader programs when switching away during parallel compilation', async () => {
  const { canvas, gl } = context()
  const controller = new AbortController()
  Object.assign(gl, {
    getExtension: () => ({ COMPLETION_STATUS_KHR: 42 }),
    getProgramParameter: () => false
  })
  vi.stubGlobal('requestAnimationFrame', (next: FrameRequestCallback) => {
    controller.abort()
    next(0)
  })
  const draw = await createRenderer(canvas).prepare(2, controller.signal, {
    maps: {}, shared: '', surface: '', points: { vertex: '', fragment: '', count: 1 }
  })
  expect(draw).toBeUndefined()
  expect(gl.deleteProgram).toHaveBeenCalledTimes(2)
  expect(gl.drawArrays).not.toHaveBeenCalled()
})

it('uploads only the two galaxy maps and skips unused spiral mipmaps', async () => {
  const { default: galaxy } = await import('../scenes/galaxy')
  const { canvas, gl } = context()
  const renderer = createRenderer(canvas)
  vi.stubGlobal('createImageBitmap', undefined)
  await renderer.prepare(4, new AbortController().signal, galaxy)
  expect(Object.keys(galaxy.maps)).toEqual(['lanes', 'spiral'])
  expect(gl.texImage2D).toHaveBeenCalledTimes(2)
  expect(gl.generateMipmap).toHaveBeenCalledOnce()
  renderer.clearScene()
  expect(gl.deleteTexture).toHaveBeenCalledTimes(2)
})
