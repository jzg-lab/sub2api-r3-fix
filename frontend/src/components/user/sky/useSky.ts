import { onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'
import { skies } from './scenes'
import { framePacing, frameProbe } from './framePacing'
import type { SkyQuality } from '@/stores/membership'
import type { cameraMotion } from './camera'
import { useSkyVisibility } from '@/composables/useSkyVisibility'
import type { createRenderer, Frame } from './renderer'

type Renderer = ReturnType<typeof createRenderer>
type Draw = (frame: Frame) => void
const clamp = (v: number) => Math.min(1, Math.max(-1, v))

// The interactive camera and its transitions belong to /vip.
export function useSky(canvas: Ref<HTMLCanvasElement | null>, scene: Ref<number>, expanded: Ref<boolean>, quality: Ref<SkyQuality>, slow: () => void) {
  const ready = ref(false)
  const failed = ref(false)
  const paused = ref(false)
  const reduced = ref(false)
  const visible = useSkyVisibility(canvas)
  const motion = window.matchMedia?.('(prefers-reduced-motion: reduce)')
  const onMotion = () => { reduced.value = !!motion?.matches }
  onMotion()
  onMounted(() => {
    motion?.addEventListener?.('change', onMotion)
  })
  onBeforeUnmount(() => {
    motion?.removeEventListener?.('change', onMotion)
  })

  let camera: ReturnType<typeof cameraMotion> | undefined
  let renderer: Renderer | undefined
  let draw: Draw | undefined
  let active = -1
  let position = 0
  let frameId = 0
  let previous = 0
  let targetX = 0
  let targetY = 0
  const probe = frameProbe()
  let resolution = 1
  let drag: { id: number; x: number; y: number; fromX: number; fromY: number } | null = null
  let dragged = false
  let width = 0
  let height = 0
  const frame: Frame = { time: 0, wave: -1, x: 0, y: 0, focus: .5, height: .45, travel: 0 }

  function stop() {
    cancelAnimationFrame(frameId)
    frameId = previous = 0
  }
  function resize() {
    const el = canvas.value
    if (!el || !width || !height) return
    const lite = quality.value === 'lite'
    const limit = lite ? (scene.value === 4 ? 860000 : 610000)
      : expanded.value || quality.value === 'ultra' ? 5760000 : 3686400
    const dpr = Math.max(lite ? 1 : 1.2, window.devicePixelRatio || 1)
    const ratio = Math.min(dpr, 2, Math.sqrt(limit / (width * height))) * resolution
    const w = Math.max(2, Math.round(width * ratio))
    const h = Math.max(2, Math.round(height * ratio))
    if (el.width !== w) el.width = w
    if (el.height !== h) el.height = h
    const t = Math.min(scene.value, 5)
    const narrow = width < height
    // Leave room for the name and controls along the lower edge.
    // The last camera is an alternate view of the same singularity.
    frame.focus = (narrow ? [.27, .435, .747, .362, .577, .5] : [.349, .414, .673, .474, .586, .54])[t]
    frame.height = (narrow ? [.50, .354, .422, .425, .404, .435] : [.492, .356, .488, .475, .383, .459])[t]
  }
  function render(elapsed = 0) {
    if (!draw || !visible.value || !width || !height) return
    if (active >= 5) {
      // Keep the path reversible, even when the user changes direction mid-flight.
      const step = Math.min(100, elapsed) / 1900
      position = active === 6 ? Math.min(1, position + step) : Math.max(0, position - step)
      frame.travel = position * position * (3 - 2 * position)
    }
    draw(frame)
    ready.value = true
  }
  function tick(now: number) {
    frameId = 0
    if (!draw || !visible.value || paused.value) return
    const { gap, late } = framePacing(quality.value)
    if (!previous || now - previous >= gap) {
      const elapsed = previous ? now - previous : 0
      const seconds = Math.min(quality.value === 'lite' ? .075 : 1 / 24, elapsed / 1000)
      previous = now
      const floor = scene.value === 4 ? .88 : .70
      const action = probe(elapsed, late, resolution > floor ? 18 : 42)
      if (action === 'skip') {
        frameId = requestAnimationFrame(tick)
        return
      }
      if (action === 'reduce') {
        if (resolution > floor) {
          resolution = Math.max(floor, resolution * .84)
          resize()
        } else slow()
      }
      // Follow elapsed time through low refresh rates without speeding up pointer easing.
      frame.time += active === 6 ? Math.min(.12, elapsed / 1000) : seconds
      if (frame.wave >= 0) {
        frame.wave = camera?.pulseTime() ?? (frame.wave + Math.min(.12, elapsed / 1000))
        if (frame.wave > 5) frame.wave = -1
      }
      const ease = 1 - Math.exp(-seconds * (drag ? 15 : 6))
      frame.x += (targetX - frame.x) * ease
      frame.y += (targetY - frame.y) * ease
      render(elapsed)
    }
    frameId = requestAnimationFrame(tick)
  }
  function refresh() {
    stop()
    camera?.running(visible.value && !paused.value)
    if (!draw || !visible.value) return
    resize()
    render()
    if (!paused.value) frameId = requestAnimationFrame(tick)
  }
  watch(quality, () => {
    if (quality.value === 'static') return stop()
    resolution = 1
    refresh()
  })
  watch([visible, expanded, paused], refresh, { flush: 'post' })

  watch(canvas, (el, _, cleanup) => {
    if (!el) return
    width = el.clientWidth
    height = el.clientHeight
    const size = new ResizeObserver(([entry]) => {
      width = entry.contentRect.width
      height = entry.contentRect.height
      refresh()
    })
    const contextLost = () => {
      stop()
      failed.value = true
    }
    size.observe(el)
    el.addEventListener('webglcontextlost', contextLost)
    cleanup(() => {
      size.disconnect()
      el.removeEventListener('webglcontextlost', contextLost)
      stop()
      draw = undefined
      renderer?.dispose()
      renderer = undefined
      ready.value = false
    })
  }, { flush: 'post' })

  watch([canvas, scene, ready], ([el, tier, live], _, cleanup) => {
    if (!el?.animate || !renderer || tier < 5 || !live) return
    camera = renderer.cameraMotion(el, tier === 6)
    camera.running(visible.value && !paused.value)
    cleanup(() => {
      camera?.dispose()
      camera = undefined
    })
  }, { flush: 'post' })

  const detailedEarth = () => scene.value === 2 && quality.value !== 'lite'
  watch([canvas, scene, visible, detailedEarth], ([el, finish, , detailed], old, cleanup) => {
    // Let the current disk keep moving until the other lens and its maps are ready.
    const switching = el === old[0] && !!draw && active >= 5 && finish >= 5
    if (!switching && (old[1] !== finish || el !== old[0])) {
      stop()
      ready.value = false
      draw = undefined
      drag = null
      targetX = targetY = frame.x = frame.y = 0
      resolution = 1
      frame.time = [.64, .81, .53, 1.08, .46, .043, .63][finish]
      frame.wave = -1
    }
    // Replace the maps without replaying the launch or resetting the camera.
    if (finish === 2 && detailed !== old[3] && draw) {
      stop()
      draw = undefined
    }
    if (!el || (draw && active === finish)) return
    if (!visible.value) {
      if (!draw) renderer?.clearScene()
      return
    }
    const controller = new AbortController()
    // A stalled request must not leave the previous planet frozen indefinitely.
    const timeout = window.setTimeout(() => {
      controller.abort()
      failed.value = true
    }, 15000)
    cleanup(() => {
      window.clearTimeout(timeout)
      controller.abort()
    })
    const { signal } = controller
    // Request this view and the common renderer in parallel, only while on screen.
    void Promise.all([import('./renderer'), skies[finish]()]).then(async ([module, sky]) => {
      if (signal.aborted) return
      renderer ??= module.createRenderer(el)
      const source = sky.default
      const view = detailed && 'hdMaps' in source ? { ...source, maps: source.hdMaps } : source
      const paint = await renderer.prepare(finish, signal, view)
      if (signal.aborted) return
      active = finish
      if (!switching || paused.value) position = finish === 6 ? 1 : 0
      draw = paint
      refresh()
    }).catch(error => {
      if (signal.aborted) return
      failed.value = true
      if (import.meta.env.DEV) console.warn('Using the static member sky', error)
    }).finally(() => window.clearTimeout(timeout))
  }, { flush: 'post' })

  function press(event: PointerEvent) {
    if (event.button !== 0 || drag || !ready.value || paused.value) return
    drag = { id: event.pointerId, x: event.clientX, y: event.clientY, fromX: targetX, fromY: targetY }
    dragged = false
    const target = event.currentTarget as HTMLElement
    target.setPointerCapture(event.pointerId)
  }
  function move(event: PointerEvent) {
    if (!ready.value || paused.value || (drag && drag.id !== event.pointerId)) return
    if (drag) {
      const dx = event.clientX - drag.x
      const dy = event.clientY - drag.y
      if (Math.abs(dx) + Math.abs(dy) > 5) dragged = true
      targetX = clamp(drag.fromX + 2.6 * dx / width)
      targetY = clamp(drag.fromY + 2.6 * dy / height)
    } else if (event.pointerType === 'mouse') {
      targetX = clamp(event.offsetX * 2 / width - 1)
      targetY = clamp(event.offsetY * 2 / height - 1)
    }
  }
  function release() { drag = null }
  function leave() { if (!drag) targetX = targetY = 0 }
  function pulse() {
    if (!ready.value) return
    paused.value = false
    if (frame.wave < 0 || frame.wave > (camera ? 2.5 : scene.value === 3 ? 4.85 : 3.65)) {
      frame.wave = 0
      camera?.pulse()
    }
  }
  function activate(event: MouseEvent) {
    if (!dragged || !event.detail) pulse()
    dragged = false
  }
  return { ready, failed, paused, reduced, press, move, release, leave, pulse, activate }
}
