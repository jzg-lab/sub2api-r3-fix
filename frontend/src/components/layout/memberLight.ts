import { skies } from '../user/sky/scenes'
import { framePacing, frameProbe } from '../user/sky/framePacing'
import type { SkyQuality } from '@/stores/membership'

type Quality = Exclude<SkyQuality, 'static'>
const { cos, sin } = Math
const density = [.08, .105, .14]
const glow = ['#80edff', '#ffe2b9', '#a4eaff']
const ink = ['#2972b8', '#b07338', '#2967b1']
const budgets = {
  lite:  { pixels: 88000, scale: 1.35, count: 110 },
  high:  { pixels: 245000, scale: 1.65, count: 410 },
  ultra: { pixels: 480000, scale: 2, count: 780 }
}

// Highlights follow the original 960 × 240 and 256 × 720 artwork.
const banner = [[501,143,0,-17], [584,110,80,0], [584,758,642,0]]
// Bright peaks in the two aligned 256 × 720 Milky Way plates.
const rift = [
  [191,399,0.557], [220,239,0.541], [182,447,0.512], [234,294,0.505], [190,431,0.475], [234,232,0.468],
  [217,309,0.459], [197,377,0.431], [187,413,0.43], [199,348,0.413], [224,255,0.397], [174,405,0.395],
  [213,343,0.38], [207,394,0.379], [185,468,0.375], [243,256,0.374], [207,268,0.366], [201,314,0.366],
  [181,362,0.361], [242,279,0.356], [170,379,0.349], [198,448,0.346], [166,450,0.344], [202,253,0.314],
  [228,274,0.307], [186,303,0.29], [222,392,0.282], [187,285,0.278], [213,414,0.278], [193,331,0.276],
  [248,216,0.267], [200,469,0.259], [236,371,0.246], [200,289,0.246], [166,474,0.242], [217,295,0.235],
  [205,363,0.235], [230,315,0.227], [223,329,0.22], [249,230,0.214], [179,342,0.21], [220,223,0.208]
]
const coastalLights = [
  [228,248], [160,293], [160,353], [194,355], [183,373], [201,373],
  [200,401], [223,439], [186,459], [219,476], [151,504]
]
const solarAge = (time: number) => (1.45 + time*.38 + .21*sin(time*.21)) % 5
// Preserve the animation phase across console route changes.
const epoch = performance.now()

function paint(ctx: CanvasRenderingContext2D, scene: number, side: boolean, dark: boolean,
  time: number, energy: number, drift: number, stars: number, extra: number) {
  const w = side ? 256 : 960
  const h = side ? 720 : 240
  const lens = scene === 5
  const tint = scene === 4 ? '#91baff' : lens ? (dark ? '#ffdaa5' : '#a56d35') : (dark ? glow : ink)[scene]
  const light = dark ? '#fff8eb' : scene === 2 ? '#ba7324' : tint
  ctx.setTransform(ctx.canvas.width / w, 0, 0, ctx.canvas.height / h, 0, 0)
  ctx.clearRect(0, 0, w, h)
  ctx.fillStyle = ctx.strokeStyle = tint
  function mote(x: number, y: number, size: number, alpha: number) {
    if (alpha < .035) return
    ctx.globalAlpha = Math.min(1, alpha)
    ctx.fillRect(x - size/2, y - size/2, size, size)
  }
  function halo(x: number, y: number, radius: number, color: string) {
    const gradient = ctx.createRadialGradient(x, y, 0, x, y, radius)
    gradient.addColorStop(0, color)
    gradient.addColorStop(.28, color + '66')
    gradient.addColorStop(1, color + '00')
    return gradient
  }
  function flare(x: number, y: number, radius: number, alpha: number, color = tint) {
    if (alpha < .035) return
    ctx.fillStyle = halo(x, y, radius, color)
    ctx.globalAlpha = Math.min(1, alpha)
    ctx.fillRect(x - radius, y - radius, 2*radius, 2*radius)
    ctx.fillStyle = tint
  }
  if (scene === 4) {
    for (let i = 0; i < rift.length; i++) {
      const [x, y, flux] = rift[i]
      const phase = (x*23 + y*5)*.41
      const wave = .5 + .5*sin(time*(1.1 + i*23%37*.047) + phase + .47*sin(.84*time + phase*3))
      const k = wave**6 * (.67 + .33*sin(.97*time + phase*1.39)**2)
      const power = k*(.63 + flux*.77)*(dark ? 1.12 : .52)
      if (power < .03) continue
      flare(x, y, 5.2+5.5*k, power*.55, i%6 ? tint : '#ffd39b')
      flare(x, y, 1.65+1.25*k, power*1.36, '#f8fbff')
      if (i%4 === 0 && k > .18) {
        ctx.save()
        ctx.translate(x, y)
        ctx.scale(.24, 1)
        flare(0, 0, 4+4*k, power*.69, '#d0e6ff')
        ctx.scale(3.5, .22)
        flare(0, 0, 3+5*k, power*.51, '#d0e6ff')
        ctx.restore()
      }
    }
    return
  }
  if (side && scene === 2) {
    // A moving veil of high cloud softens different city clusters in turn.
    if (dark) {
      for (const [x, y] of coastalLights) {
        const clear = .5 + .31*cos(.93*time + .034*y) + .19*sin(.57*time + .127*x)
        flare(x, y, 14, .26*clear, '#ffbe78')
        flare(x, y, 4, .68*clear**3, light)
      }
    }
    // Only the sunlit segment of each low orbit is visible above the coast.
    const clock = time/3.6
    for (let pass = Math.floor(clock)-1; pass <= clock; pass++) {
      const angle = pass*2.4 + .42
      const dx = cos(angle), dy = sin(angle)
      const cx = 206 + 24*sin(pass*3.87), cy = 357 + 141*sin(pass*1.71)
      for (let i = -2; i <= 2; i++) {
        const d = (clock-pass-1)*113 + i*8
        const x = cx + d*dx, y = cy + d*dy
        const glint = Math.exp(-((d/39)**2)) * (.61+.39*cos(time*2.6+i*1.32))
        mote(x, y, 1.55, glint)
        flare(x, y, 5, glint*.68)
      }
    }
    return
  }
  const [cx, cy, r, tilt] = lens ? [268,398,80,0] : side ? [176,461,0,-71] : banner[scene]
  if (lens) {
    // Rim light stretches along the orbit as each knot passes the critical curve.
    for (let i = 0; i < 6; i++) {
      const angle = time*(.42 - i*.042) + i*2.4
      const radius = r + 1.5 + i*i*1.3
      const x = cx + radius*cos(angle), y = cy + radius*sin(angle)
      const peak = (.5+.5*sin(3*angle+i))**2
      if (x > w + 60) continue
      flare(x, y, 34+21*peak, .12+.32*peak)
      ctx.beginPath()
      ctx.arc(cx, cy, radius, angle-.83, angle+.83)
      ctx.globalAlpha = .7+.3*peak
      ctx.strokeStyle = halo(x, y, 38+22*peak, light)
      ctx.lineWidth = 1.25+.8*peak
      ctx.stroke()
    }
    for (let i = 0; i < 46 + extra; i++) {
      const z = (i*.618034) % 1
      const angle = i*3.81 + time*(.086+.21*z*z)
      const radius = r*(1.012+.91*(1-z)**2)
      const x = cx + radius*cos(angle), y = cy + radius*sin(angle)
      if (x > w) continue
      const pulse = (.5+.5*cos(angle*4+i+time*.63))**4
      mote(x, y, .96+z, .19+.76*pulse)
      if (i%4 === 0) flare(x, y, 4+7*pulse, pulse*.73, light)
    }
    return
  }
  // Different depths respond a few pixels apart. Never translate the controls.
  for (let i = 1; i < stars * density[scene] + extra; i++) {
    const z = (i * .618034) % 1
    const x = (i * 73.71) % (w * .76) + w * .23 + drift*z + 3*sin(time*.28+i)
    const y = (i * 43.23) % h + 3*cos(time*.23 + i)
    if ((x-cx)**2 + (y-cy)**2 < r*r) continue
    const pulse = (.5 + .5*cos(i*i + time*(.7 + z))) ** 5
    mote(x, y, .6+z, .05 + pulse*.72)
    if (i % 11 === 1) flare(x, y, 3+z*4, pulse*.56, light)
  }

  ctx.translate(cx, cy)
  ctx.rotate(tilt * Math.PI / 180)
  if (scene === 0) {
    // The blue ion tail streams straight out, the heavier dust fans away.
    const flow = side ? time*.71+3.3 : time
    const head = side ? (.5+.5*sin(flow*1.27))**4 : energy
    for (let i = 0; i < stars*.6; i++) {
      const ion = i%3 === 0
      const z = (i*.56984) % 1
      const u = (i*117.54 + flow*(33+46*z)*(ion ? 1.7 : 1)) % 420
      const v = u*(ion ? .031*sin(i*98) : .078+.00033*u+.107*sin(i*36))
      mote(u, v+sin(u*.03+i), .62+z, (1-u/420)*(.37+.55*z))
    }
    flare(0, 0, 40, .21+head*.35)
    ctx.scale(1, .055)
    flare(0, 0, 55+25*head, .46+head*.5, light)
  } else if (scene === 1) {
    if (!dark) return
    // One pass along the oblique major orbit and a grazing reflection on the limb.
    const a = time*.24
    const u = r*1.16*cos(a)/.315
    const v = r*1.16*sin(a)
    const x = (u+.04*v)/1.0048
    const y = v-.12*x
    flare(x, y, 11, .49+energy*.46)
    mote(x, y, 2, .86)
    for (let i = 0; i < 2; i++) {
      const t = 2.25+i*Math.PI+time*.39
      flare((r+15)*cos(t), (r+15)*sin(t), 7, .69, light)
    }
    flare(-r*.8, -r*.58, 47, .08+.34*energy)
  } else if (scene === 2) {
    // Low orbit reflections are only visible near the moving specular angle.
    for (let i = 0; i < 66; i++) {
      const a = (i*.019 + time*.041) % 1.254 - .627
      const angle = a+.14-.21*sin(.31*time)
      const glint = Math.exp(-83*angle*angle) * (.5+.5*cos(1.7*time + i*.91))**4
      const x = (r+16)*sin(a), y = -(r+16)*cos(a)
      mote(x, y, 1.45, glint)
      flare(x, y, 4, glint*.51, dark ? light : tint)
    }
  }
}

type Layer = {
  canvas: HTMLCanvasElement
  controller: AbortController
  draw?: (time: number, energy: number, drift: number, dark: boolean) => void
}

// The clock and observers are shared. A panorama replaces its still only after the first frame.
const poses = [
  { focus: .469, height: .578 }, { focus: .604, height: .442 },
  { focus: .625, height: .456 }, { focus: .637, height: .607 }
]
const details = [
  { focus: .573, height: 1.026 }, null,
  null, { focus: .879, height: .473 }
]

export function illuminate(root: HTMLElement, field: HTMLElement | null, rail: HTMLElement | null,
  scene: number, quality: Quality, slow: () => void) {
  const budget = budgets[quality]
  const layers = new Map<Element, Layer>()
  const panorama = scene >= 3
  const { gap, late: lateFrame } = framePacing(quality)
  // The viewer may mount after the rail and owns quality changes on /vip.
  const stage = root.dataset.page === '/vip' ? root.getElementsByClassName('sky-stage') : null
  const probe = frameProbe()
  let frame = 0, previous = 0, elapsed = 0
  let aim = 0, drift = 0, energy = 0, lastEnergy = ''
  let dark = document.documentElement.classList.contains('dark')
  let dayMix = dark ? 0 : 1
  const parallax = quality !== 'lite'
  const pointer = (event: PointerEvent) => {
    if (event.pointerType === 'mouse') aim = 10 * (event.clientX / window.innerWidth - .5)
  }
  const reflections = scene === 2 || scene === 4 ? [] : root.querySelectorAll<HTMLElement>('.sidebar-wallet .wallet-ring, .console-header, .signal-overview-heading, .signal-metric--balance')

  const loadScene = skies[scene]
  let rendererModule: Promise<typeof import('../user/sky/renderer')> | undefined
  let source: ReturnType<typeof loadScene> | undefined
  async function project(layer: Layer, side: boolean, pose: typeof poses[number]) {
    const { signal } = layer.controller
    const [{ createRenderer }, sky] = await Promise.all([
      rendererModule ??= import('../user/sky/renderer'),
      side && scene === 6 ? import('../user/sky/scenes/rim') : (source ??= loadScene())
    ])
    if (signal.aborted) return
    const renderer = createRenderer(layer.canvas, side ? 'rail' : 'banner')
    signal.addEventListener('abort', renderer.dispose, { once: true })
    const draw = await renderer.prepare(scene, signal, sky.default)
    if (!draw || signal.aborted) return
    layer.draw = (time, _, drift, dark) => {
      const local = side ? time*.83 : time
      draw({
        ...pose, time: local + (scene < 5 ? 8 : 4), daylight: !dark, dayMix,
        x: drift * (side ? .025 : .061), y: .055 * sin(local * .27),
        wave: scene === 3 ? solarAge(local + (side ? .73 : 0)) : -1,
        travel: scene === 6 ? 1 : 0
      })
    }
  }

  function drawLayer(el: Element, layer: Layer) {
    if (!layer.draw) return
    layer.draw(elapsed, energy, drift, dark || (el === rail && root.classList.contains('vip-top')))
    if (!layer.canvas.parentElement) el.append(layer.canvas)
  }

  function tick(now: number) {
    if (!layers.size) return
    frame = requestAnimationFrame(tick)
    // A new blend mode needs matching pixels even on a paused or throttled frame.
    const wasDark = dark
    dark = document.documentElement.classList.contains('dark')
    if (stage?.[0]?.hasAttribute('data-sky-paused')) {
      for (const [el, layer] of layers) {
        if (dark !== wasDark || !layer.canvas.parentElement) drawLayer(el, layer)
      }
      previous = now
      return
    }
    if (dark === wasDark && previous && now - previous < gap) return
    const delta = previous ? now - previous : 0
    const action = stage || dark !== wasDark ? 'draw' : probe(delta, lateFrame, 36)
    if (action === 'skip') {
      previous = now
      return
    }
    if (action === 'reduce') {
      cancelAnimationFrame(frame)
      slow()
      return
    }
    elapsed = previous ? elapsed + Math.min(120, delta)/1000 : Math.max(0, now - epoch)/1000
    // Keep the spiral turning during a switch, including a reversal halfway through.
    if (scene === 4) {
      dayMix = previous ? Math.max(0, Math.min(1, dayMix + (dark ? -delta : delta)/640)) : Number(!dark)
    }
    previous = now
    drift += (aim - drift) * -Math.expm1(-delta*.009)
    const phase = scene === 3 ? (solarAge(elapsed)-1.27)*2*Math.PI/5 : elapsed*.71-1.45
    energy = (.5 + .5*cos(phase)) ** 4
    for (const [el, layer] of layers) drawLayer(el, layer)
    if (!reflections.length) return
    // Update just the illuminated edges, never inherited styles on the full application.
    const value = ((panorama ? .39 : .27) + Math.round(energy*10)*.061).toFixed(2)
    if (value !== lastEnergy) {
      reflections.forEach(el => el.style.setProperty('--vip-reflection', value))
      lastEnergy = value
    }
  }
  function remove(target: Element) {
    const layer = layers.get(target)
    layer?.controller.abort()
    layer?.canvas.remove()
    layers.delete(target)
    if (![...layers.values()].some(entry => entry.draw)) {
      cancelAnimationFrame(frame)
      previous = frame = 0
    }
  }
  function run() {
    if (!frame) frame = requestAnimationFrame(tick)
  }
  const observer = new ResizeObserver(entries => {
    for (const { target, contentRect: { width, height } } of entries) {
      if (!width || !height) {
        remove(target)
        continue
      }
      const old = layers.get(target)
      const canvas = old?.canvas ?? document.createElement('canvas')
      const side = target === rail
      const pose = (side ? details : poses)[scene - 3]
      const rotate = side && scene === 3
      const dpr = window.devicePixelRatio || 1
      const scale = panorama && !(side && scene === 4) ? Math.min(budget.scale, Math.max(quality === 'ultra' ? 2 : 1.5, dpr))
        : Math.min(dpr, Math.sqrt(budget.pixels * (side ? .57 : 1) / (width*height)))
      const w = Math.max(1, Math.floor((rotate ? height : width) * scale))
      const h = Math.max(1, Math.floor((rotate ? width : height) * scale))
      if (old && canvas.width === w && canvas.height === h) continue
      canvas.width = w
      canvas.height = h
      // Setting either dimension clears the buffer, even between animation frames.
      if (old) {
        drawLayer(target, old)
        continue
      }
      const controller = new AbortController()
      const layer: Layer = { canvas, controller }
      layers.set(target, layer)
      if (pose) {
        canvas.className = 'member-panorama'
        canvas.addEventListener('webglcontextlost', () => remove(target), { signal: controller.signal })
        project(layer, side, pose).then(() => {
          if (!controller.signal.aborted && layer.draw) run()
        }).catch(() => {
          if (!controller.signal.aborted) remove(target)
        })
      } else {
        const ctx = canvas.getContext('2d')
        if (!ctx) { remove(target); continue }
        canvas.className = 'member-light'
        const extra = Math.min(12, Math.max(0, Number(root.dataset.vip ?? 0) - 5) * 2)
        layer.draw = (time, energy, drift, dark) => paint(ctx, scene, side, dark,
          time, energy, drift, budget.count * (side ? .51 : 1), extra)
        target.append(canvas)
        run()
      }
    }
  })
  if (field) observer.observe(field)
  if (rail && scene !== 1) observer.observe(rail)
  if (parallax) window.addEventListener('pointermove', pointer, { passive: true })
  return () => {
    observer.disconnect()
    for (const target of layers.keys()) remove(target)
    reflections.forEach(el => el.style.removeProperty('--vip-reflection'))
    window.removeEventListener('pointermove', pointer)
  }
}
