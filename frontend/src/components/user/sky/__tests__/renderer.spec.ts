import { afterEach, expect, it, vi } from 'vitest'
import { createRenderer } from '../renderer'

afterEach(() => { vi.unstubAllGlobals() })

it('drops all pending texture requests when leaving a scene before decode finishes', async () => {
  const canvas = document.createElement('canvas')
  const gl = { useProgram: vi.fn(), createTexture: vi.fn() }
  vi.spyOn(canvas, 'getContext').mockReturnValue(gl as unknown as WebGL2RenderingContext)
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
})

it('shares the dust map across lenses, blends only in transit and releases the departing view', async () => {
  const canvas = document.createElement('canvas')
  const gl = {
    createTexture: vi.fn(() => ({})), deleteTexture: vi.fn(), createProgram: () => ({}),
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
