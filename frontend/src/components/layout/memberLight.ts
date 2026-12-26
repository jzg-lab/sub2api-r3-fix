// The stills carry the fine surface detail. Only moving light and dust are
// rasterized here, in the same 960×240 and 256×720 coordinates as the artwork.
import type { SkyQuality } from '@/stores/membership'

type Quality = Exclude<SkyQuality, 'static'>
const tau = 2 * Math.PI
const { cos, sin } = Math
const density = [.08, .105, .14, .17, .3, .32, .32]
const prominences = [[.108, .073, 49], [-.199, .046, 32], [.268, .022, 16]]
const glow = ['#80edff', '#ffe2b9', '#a4eaff', '#ffbc52', '#b2cbff', '#ffda94', '#ffda94']
const ink = ['#2972b8', '#b07338', '#2967b1', '#f47c16', '#4769bc', '#bc7f32', '#bc7f32']
const budgets = {
  lite:  { fps: 16, pixels: 88000, count: 110 },
  high:  { fps: 24, pixels: 245000, count: 410 },
  ultra: { fps: 30, pixels: 480000, count: 780 }
}

// Center, shadow radius and tilt in the same projection as the stills.
// Scene 6 is the second camera for the singularity.
const banner = [
  [501,143,0,-17], [584,110,80,0], [584,758,642,0], [574,780,658,0],
  [595,115,0,-16], [592,118,60,-9], [606,219,167,-8]
]
const sidebar = [
  [176,461,0,-71], [238,345,71,0], [584,366,394,-90], [566,357,358,-90],
  [296,367,0,-65], [312,365,137,-62], [391,356,196,-37]
]

function paint(ctx: CanvasRenderingContext2D, scene: number, side: boolean, dark: boolean,
  time: number, energy: number, drift: number, stars: number, extra: number) {
  const w = side ? 256 : 960
  const h = side ? 720 : 240
  const [cx, cy, r, tilt] = (side ? sidebar : banner)[scene]
  const tint = (dark ? glow : ink)[scene]
  const light = dark ? '#fff8eb' : tint
  ctx.setTransform(ctx.canvas.width / w, 0, 0, ctx.canvas.height / h, 0, 0)
  ctx.clearRect(0, 0, w, h)
  ctx.fillStyle = ctx.strokeStyle = tint
  function mote(x: number, y: number, size: number, alpha: number) {
    if (alpha < .035) return
    ctx.globalAlpha = Math.min(1, alpha)
    ctx.fillRect(x - size/2, y - size/2, size, size)
  }
  function flare(x: number, y: number, radius: number, alpha: number, color = tint) {
    if (alpha < .035) return
    const gradient = ctx.createRadialGradient(x, y, 0, x, y, radius)
    gradient.addColorStop(0, color)
    gradient.addColorStop(.28, color + '66')
    gradient.addColorStop(1, color + '00')
    ctx.fillStyle = gradient
    ctx.globalAlpha = Math.min(1, alpha)
    ctx.fillRect(x - radius, y - radius, 2*radius, 2*radius)
    ctx.fillStyle = tint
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
    for (let i = 0; i < stars*.6; i++) {
      const ion = i%3 === 0
      const z = (i*.56984) % 1
      const u = (i*117.54 + time*(33+46*z)*(ion ? 1.7 : 1)) % 420
      const v = u*(ion ? .031*sin(i*98) : .078+.00033*u+.107*sin(i*36))
      mote(u, v+sin(u*.03+i), .62+z, (1-u/420)*(.37+.55*z))
    }
    flare(0, 0, 40, .21+energy*.35)
    ctx.scale(1, .055)
    flare(0, 0, 55+25*energy, .46+energy*.5, light)
  } else if (scene === 1) {
    // One pass along the oblique major orbit and a grazing reflection on the limb.
    const a = time*.24 + (side ? Math.PI : 0)
    const u = r*1.16*cos(a)/(side ? .9 : .315)
    const v = r*1.16*sin(a)/(side ? .353 : 1)
    const x = side ? u-.23*v : (u+.04*v)/1.0048
    const y = side ? v : v-.12*x
    flare(x, y, 11, .49+energy*.46)
    mote(x, y, 2, .86)
    for (let i = 0; i < 2; i++) {
      const t = 2.25+i*Math.PI+time*.39
      flare((r+15)*cos(t), (r+15)*sin(t), 7, .69, light)
    }
    flare(-r*.8, -r*.58, 47, .08+.34*energy)
  } else if (scene === 2) {
    // Low orbit reflections are only visible near the moving specular angle.
    const sun = -.135+.041*sin(time*.66)
    flare(r*sin(sun), -r*cos(sun), 46, .27+.42*energy, light)
    for (let i = 0; i < 66; i++) {
      const a = (i*.019 + time*.041) % 1.254 - .627
      const glint = (.5+.5*cos(a*15 - time*.89))**12 * (.53+.47*sin(i*11 + time*3))
      const x = (r+16)*sin(a), y = -(r+16)*cos(a)
      mote(x, y, 1.8, glint)
      flare(x, y, 5, glint*.63, light)
    }
  } else if (scene === 3) {
    // Plasma follows loops rooted in two points on the photosphere.
    for (let i = 0; i < prominences.length; i++) {
      const [a, span, heightScale] = prominences[i]
      const power = (.5+.5*cos(time*.71-1.45+i*2.1))**9
      const width = r*span
      const height = heightScale*(.62+.38*power)
      ctx.save()
      ctx.rotate(a)
      ctx.translate(0, -r)
      flare(0, 0, width*1.72, .14+power*.48)
      if (power > .014) {
        // Shared motion along the arch, finer eddies across each strand.
        const detail = stars < 120 ? 18 : 31
        for (let j = 0; j < 12; j++) {
          const span = .68+.18*sin(j*31)
          const rise = height*(1.24+.29*sin(j*6.77)+.11*cos(time+j))
          ctx.beginPath()
          for (let step = 0; step <= detail; step++) {
            const t = step*Math.PI/detail
            const lift = sin(t)
            const curl = 2.4*sin(5*t-time*1.5+j*.31) + 1.6*cos(15*t+time+j*3.7)
            const x = width*(.37*lift-span*cos(t)) + lift*curl
            const y = 2-lift*(rise + 1.8*sin(9*t+time+j)+curl)
            ctx.lineTo(x, y)
          }
          ctx.lineWidth = j%3 === 0 ? 3.2 : .74
          ctx.globalAlpha = power*(.12+.077*sin(j*31-time*2))*(j%3 === 0 ? .47 : 1)
          ctx.stroke()
        }
        flare(width*.32, -height*1.08, width, power*.19)
      }
      ctx.restore()
    }
    for (let i = 0; i < stars*.46; i++) {
      const a = (i*.736) % .97 - .485
      const age = (time*.29+i*.491) % 1
      const radius = r+age*(13+16*sin(i*31))
      mote(radius*sin(a), -radius*cos(a), 1.22, (1-age)*.77)
    }
  } else if (scene === 4) {
    // Rotate in the disc's plane before foreshortening. The height of the
    // stellar halo is independent of the inclination of the spiral arms.
    for (let i = 0; i < stars; i++) {
      const z = (i*.754878) % 1
      const radius = (side ? 385 : 370)*z
      const a = 2.69*Math.log1p(7.7*z) + i%2*Math.PI + sin(i*97)*.58 - time*(.08-.039*z)
      const x = radius*cos(a) + drift*z
      const y = radius*sin(a)*(side ? .42 : .33) + sin(i*31)*(7+14*z)
      const blink = (.5+.5*sin(time*(.9+z)+i*13))**6
      mote(x, y, .7+z, (.13+.83*blink)*(1-z**6))
      if (i%5 === 0) flare(x, y, 3+z*5, blink*.59, light)
    }
    flare(0, 0, 56, .19+energy*.31, light)
  } else {
    const near = scene === 6
    for (let i = 0; i < stars; i++) {
      const z = (i*.754878) % 1
      const a = (.19 + z*.42)*time + i*2.4 % tau
      const intensity = (.5+.5*sin(a*4+i))**3
      if (i%3 === 0 || (side && !near)) {
        if (side && cos(a+tilt*Math.PI/180) > -.12) continue
        ctx.globalAlpha = (.07 + intensity*.47)*(1-z*.79)
        ctx.lineWidth = .47+z*.48
        ctx.beginPath()
        ctx.arc(0, 0, r*(1.01+.56*z*z), a, a+.021+z*.082)
        ctx.stroke()
      } else {
        const u = ((z*6 + time*(.25+.125*sin(i*37))) % 6)-3
        const y = r*((near ? -.27 : .026) + .04*sin(1.8*u) + (.035+.065*Math.abs(u))*sin(i*177.1))
        ctx.globalAlpha = (.08 + intensity*.59)*(1-u*u/9)
        ctx.fillRect(u*r + drift, y, 1.16+6*z*z, .44+.45*z)
      }
    }
    if (side && !near) return
    // Stretched knots cross the line of sight at different speeds. Position
    // follows the projected dust lane, keeping the center of the shadow still.
    ctx.scale(1, .125)
    for (let i = 1; i <= (near ? 31 : 18); i++) {
      const u = (i*3.483 + time*(.21+.093*sin(i*31))) % 6 - 3
      const y = r*((near ? -.27 : .026) + .04*sin(1.8*u) + .065*sin(i*77))
      const alpha = (.095+.082*cos(i+time*.7))*(1-u*u/9)
      flare(u*r, y*8, r*(.35+.22*sin(i*61)), alpha, i%3 === 0 ? light : tint)
    }
    ctx.scale(1, 8)
    const x = -r*(.98 + .035*sin(.8*time))
    const y = near ? -r*.27 : 0
    flare(x, y, 48, .13+energy*.48)
    flare(x, y, 10, .39+energy*.58, light)
    ctx.scale(1, .032)
    flare(x, y/.032, 97, .26+energy*.67, light)
  }
}

export function illuminate(root: HTMLElement, field: HTMLElement | null, rail: HTMLElement | null,
  scene: number, quality: Quality, slow: () => void) {
  const budget = budgets[quality]
  const layers = new Map<Element, CanvasRenderingContext2D>()
  let frame = 0, previous = 0, due = 0, busyUntil = 0, elapsed = 0, misses = 0
  let aim = 0, drift = 0, lastEnergy = ''
  const parallax = quality !== 'lite'
  const pointer = (event: PointerEvent) => {
    if (event.pointerType === 'mouse') aim = 10 * (event.clientX / window.innerWidth - .5)
  }
  const busy = () => { busyUntil = performance.now() + 250 }
  const reflections = root.querySelectorAll<HTMLElement>('.sidebar-wallet .wallet-ring, .console-header, .signal-overview-heading, .signal-metric--balance')
  function tick(now: number) {
    if (!layers.size) return
    frame = requestAnimationFrame(tick)
    if (now < due-1) return
    const interacting = now < busyUntil
    const interval = 1000 / (interacting ? 8 : budget.fps)
    const delta = previous ? now - previous : 0
    // Background windows can be throttled to 5–10 Hz even when still visible.
    if (previous >= busyUntil && delta > interval*1.8 && delta < 1000 && document.hasFocus()) misses++
    else misses = Math.max(0, misses-1)
    if (misses > 36) {
      cancelAnimationFrame(frame)
      slow()
      return
    }
    if (!previous) due = now
    previous = now
    due = Math.max(due + interval, now + interval*.5)
    elapsed += Math.min(120, delta)/1000
    drift += (aim - drift)*.14
    const energy = (.5 + .5*cos(elapsed*.71 - 1.45)) ** (scene === 3 ? 9 : 4)
    const dark = document.documentElement.classList.contains('dark')
    const extra = Math.min(12, Math.max(0, Number(root.dataset.vip ?? 0) - 5) * 2)
    for (const [el, ctx] of layers) {
      const side = el === rail
      paint(ctx, scene, side, dark || (side && root.classList.contains('vip-top')),
        elapsed, energy, drift, budget.count * (side ? .51 : 1), extra)
    }
    // Update just the illuminated edges, never inherited styles on the full application.
    const value = (.27 + Math.round(energy*10)*.061).toFixed(2)
    if (value !== lastEnergy) {
      reflections.forEach(el => el.style.setProperty('--vip-reflection', value))
      lastEnergy = value
    }
  }
  const observer = new ResizeObserver(entries => {
    for (const { target, contentRect: { width, height } } of entries) {
      const old = layers.get(target)
      if (!width || !height) {
        old?.canvas.remove()
        layers.delete(target)
        continue
      }
      const canvas = old?.canvas ?? document.createElement('canvas')
      const ctx = old ?? canvas.getContext('2d')
      if (!ctx) continue
      const scale = Math.min(window.devicePixelRatio || 1, Math.sqrt(budget.pixels * (target === rail ? .57 : 1) / (width*height)))
      canvas.width = Math.max(1, Math.floor(width * scale))
      canvas.height = Math.max(1, Math.floor(height * scale))
      if (!old) {
        canvas.className = 'member-light'
        target.append(canvas)
        layers.set(target, ctx)
      }
    }
    if (!layers.size) {
      cancelAnimationFrame(frame)
      previous = due = frame = 0
    } else if (!frame) frame = requestAnimationFrame(tick)
  })
  if (field) observer.observe(field)
  if (rail) observer.observe(rail)
  if (parallax) window.addEventListener('pointermove', pointer, { passive: true })
  window.addEventListener('scroll', busy, { passive: true, capture: true })
  window.addEventListener('keydown', busy)
  return () => {
    cancelAnimationFrame(frame)
    observer.disconnect()
    layers.forEach(ctx => ctx.canvas.remove())
    layers.clear()
    reflections.forEach(el => el.style.removeProperty('--vip-reflection'))
    window.removeEventListener('pointermove', pointer)
    window.removeEventListener('scroll', busy, true)
    window.removeEventListener('keydown', busy)
  }
}
