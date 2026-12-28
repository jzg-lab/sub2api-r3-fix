import { cameraMotion, flybyAngle } from './camera'
import type { rayTable } from './rayTable'

interface SkyScene {
  maps: Record<string, string>
  shared: string
  surface: string
  points?: { vertex: string; fragment: string; count: number }
  rays?: () => ReturnType<typeof rayTable>
}

const triangle = `#version 300 es
void main() {
  gl_Position = vec4(gl_VertexID == 1 ? 3. : -1., gl_VertexID == 2 ? 3. : -1., 0., 1.);
}`

export interface Frame {
  time: number
  wave: number
  x: number
  y: number
  focus: number
  height: number
  travel: number
  daylight?: boolean
  dayMix?: number
}

function link(gl: WebGL2RenderingContext, vertex: string, fragment: string) {
  const program = gl.createProgram()
  if (!program) throw new Error('WebGL program unavailable')
  try {
    for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]] as const) {
      const shader = gl.createShader(type)
      if (!shader) throw new Error('WebGL shader unavailable')
      gl.shaderSource(shader, source)
      gl.compileShader(shader)
      gl.attachShader(program, shader)
      gl.deleteShader(shader)
      if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(shader) || 'Shader error')
    }
    gl.linkProgram(program)
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(program) || 'Link error')
    return program
  } catch (error) {
    gl.deleteProgram(program)
    throw error
  }
}

// Only the two angles of the singularity can overlap, on the same context.
export function createRenderer(canvas: HTMLCanvasElement, panel?: 'banner' | 'rail') {
  const context = canvas.getContext('webgl2', {
    alpha: false, antialias: false, depth: false, stencil: false, powerPreference: 'low-power'
  })
  if (!context) throw new Error('WebGL 2 unavailable')
  const gl = context
  const views = new Map<number, {
    draw: (frame: Frame) => void
    firstMap: string
    textures: WebGLTexture[]
    programs: WebGLProgram[]
  }>()
  // Keep one camera pose for every pass, including the dust sprites.
  // The far pivot is inertial. Foreground parallax settles back to it.
  let previousTime = -1, pivotX = 0, pivotY = 0
  function steer(frame: Frame) {
    const delta = frame.time - previousTime
    const settle = previousTime < 0 || delta < 0 ? 1 : -Math.expm1(-delta * 8.2)
    previousTime = frame.time
    pivotX += (frame.x - pivotX) * settle
    pivotY += (frame.y - pivotY) * settle
  }
  function clearScene(keep?: number) {
    gl.useProgram(null)
    for (const [tier, view] of views) {
      if (tier === keep) continue
      views.delete(tier)
      const shared = (views.get(5) ?? views.get(6))?.textures[0]
      for (const texture of view.textures) {
        if (texture !== shared) gl.deleteTexture(texture)
      }
      for (const program of view.programs) gl.deleteProgram(program)
    }
  }

  function build(tier: number, scene: SkyScene, images: (HTMLImageElement | WebGLTexture)[]) {
    // Wide uses four samplers. Give the incoming close view its own units.
    const unit = tier === 6 ? 4 : 0
    const names = Object.keys(scene.maps)
    const textures: WebGLTexture[] = []
    const programs: WebGLProgram[] = []
    views.set(tier, { draw, textures, programs, firstMap: scene.maps[names[0]] })
    function bind(texture = gl.createTexture()) {
      if (!texture) throw new Error('Texture unavailable')
      gl.activeTexture(gl.TEXTURE0 + unit + textures.length)
      gl.bindTexture(gl.TEXTURE_2D, texture)
      textures.push(texture)
    }

    function program(vertex: string, fragment: string, names: string[], inner: boolean) {
      const pg = link(gl, vertex, fragment)
      programs.push(pg)
      gl.useProgram(pg)
      const uniform = (name: string) => gl.getUniformLocation(pg, name)
      if (panel) gl.uniform1i(uniform('panel'), panel === 'banner' ? 1 : 2)
      names.forEach((name, slot) => gl.uniform1i(uniform(name), unit + slot))
      const size = uniform(inner ? 'res' : 'size')
      const time = uniform(inner ? 't' : 'time')
      const gaze = uniform(inner ? 'orbit' : 'gaze')
      const focus = uniform('focus')
      const viewY = uniform('viewY')
      const wave = uniform('wave')
      const pivot = uniform('pivot')
      const sweep = uniform('sweep')
      const travel = uniform('travel')
      const daylight = panel && uniform('daylight')
      const dayMix = panel && tier === 4 && uniform('dayMix')
      return (frame: Frame, angle: number) => {
        gl.useProgram(pg)
        gl.uniform2f(size, canvas.width, canvas.height)
        gl.uniform1f(time, frame.time)
        gl.uniform2f(gaze, frame.x, frame.y)
        gl.uniform1f(focus, frame.focus)
        gl.uniform1f(viewY, frame.height)
        gl.uniform1f(wave, frame.wave)
        if (daylight) gl.uniform1i(daylight, frame.daylight ? 1 : 0)
        if (dayMix) gl.uniform1f(dayMix, frame.dayMix ?? 0)
        if (travel) gl.uniform1f(travel, frame.travel)
        if (sweep) gl.uniform1f(sweep, angle)
        if (pivot) gl.uniform2f(pivot, pivotX, pivotY)
      }
    }
    const target = gl.TEXTURE_2D
    for (const [slot, image] of images.entries()) {
      if (!(image instanceof HTMLImageElement)) {
        bind(image)
        continue
      }
      bind()
      const mono = names[slot] === 'weather' || names[slot] === 'cities' || (tier === 1 && names[slot] === 'moonMap')
      if (mono) gl.texImage2D(target, 0, gl.R8, gl.RED, gl.UNSIGNED_BYTE, image)
      else gl.texImage2D(target, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, image)
      if (tier === 2 && slot !== 0) gl.texParameteri(target, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
      gl.texParameteri(target, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR)
      gl.generateMipmap(target)
    }
    if (scene.rays) {
      const table = scene.rays()
      for (const key of ['paths', 'bending'] as const) {
        if (!table[key].length) continue
        names.push(key)
        bind()
        gl.texParameteri(target, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
        gl.texParameteri(target, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
        gl.texParameteri(target, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
        gl.texImage2D(target, 0, gl.RG8, table.width, key === 'paths' ? table.height : 1, 0, gl.RG, gl.UNSIGNED_BYTE, table[key])
      }
    }

    const inner = tier < 3
    const shared = scene.shared.replace(/uniform int (scene|tier);/, 'const int $1 = ' + tier + ';')
    const sky = program(triangle, shared + scene.surface, names, inner)
    const points = scene.points
    const light = points && program(shared + points.vertex, points.fragment, names, inner)
    let swept = 0, lastWave = -1
    function draw(frame: Frame) {
      let angle = 0
      if (tier === 4) {
        // Carry the completed turn across both automatic and manual pulse resets.
        if (frame.wave < lastWave) swept += flybyAngle(lastWave)
        lastWave = frame.wave
        angle = swept + flybyAngle(frame.wave)
      }
      sky(frame, angle)
      gl.drawArrays(gl.TRIANGLES, 0, 3)
      if (!light || !points || (tier === 3 && !panel && (frame.wave < 0 || frame.wave >= 4.96))) return
      gl.enable(gl.BLEND)
      gl.blendFunc(gl.ONE, tier === 3 ? gl.ONE_MINUS_SRC_ALPHA : gl.ONE)
      light(frame, angle)
      gl.drawArrays(gl.POINTS, 0, points.count)
    }
  }

  async function prepare(tier: number, signal: AbortSignal, scene: SkyScene) {
    if (signal.aborted) return
    if (tier < 5 || (!views.has(5) && !views.has(6))) {
      clearScene()
      previousTime = -1
    }
    if (!views.has(tier)) {
      // Both cameras start with filaments.webp. Keep it resident across the handoff.
      const current = views.get(5) ?? views.get(6)
      const images = await Promise.all(Object.values(scene.maps).map(async (url, slot) => {
        if (slot === 0 && current?.firstMap === url) return current.textures[0]
        const image = new Image()
        const cancel = () => image.removeAttribute('src')
        signal.addEventListener('abort', cancel)
        try {
          image.src = url
          await image.decode()
          return image
        } finally {
          signal.removeEventListener('abort', cancel)
        }
      }))
      if (signal.aborted) return
      build(tier, scene, images)
    }
    const view = views.get(tier)!
    return (frame: Frame) => {
      gl.viewport(0, 0, canvas.width, canvas.height)
      gl.disable(gl.BLEND)
      if (tier >= 5) steer(frame)
      if (views.size === 1) return view.draw(frame)
      if (frame.travel === (tier === 6 ? 1 : 0)) {
        clearScene(tier)
        return view.draw(frame)
      }
      // Fade only after the wide camera has reached the bright inner rim.
      const u = Math.min(1, Math.max(0, (frame.travel - .52) / .4))
      if (u > 0) views.get(6)!.draw(frame)
      if (u === 1) return
      if (u > 0) {
        gl.enable(gl.BLEND)
        gl.blendColor(0, 0, 0, 1 - u*u*(3 - 2*u))
        gl.blendFunc(gl.CONSTANT_ALPHA, gl.ONE_MINUS_CONSTANT_ALPHA)
      }
      views.get(5)!.draw(frame)
    }
  }
  function dispose() {
    clearScene()
    if (!gl.isContextLost()) gl.getExtension('WEBGL_lose_context')?.loseContext()
  }
  return { prepare, clearScene, dispose, cameraMotion }
}
