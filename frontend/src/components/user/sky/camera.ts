// The sweep ends before the next flyby can start, with zero extra speed at both ends.
export function flybyAngle(t: number) {
  const u = Math.max(0, Math.min(1, t / 3.2))
  return .087 * u * u * (3 - 2 * u)
}

// Offsets are percentages of the sensor, never a change of focal length.
// Periodic low-amplitude mount motion, with a continuous seam at 18s.
export function drift(t: number, near = false) {
  const a = 2 * Math.PI * t / 18
  if (near) {
    // At grazing incidence a small pitch change moves the horizon vertically.
    const tremor = .77 + .23*Math.cos(7*a+.8)
    const pitch = .26*Math.sin(9*a+.9) + .18*Math.sin(36*a+2.8) + .19*Math.sin(47*a+1.6) +
      tremor*(.184*Math.sin(63*a) + .155*Math.sin(94*a+.2) + .12*Math.sin(123*a+2.4))
    return [
      .062*Math.sin(8*a) + .034*Math.sin(31*a+2.1) + .021*Math.sin(77*a+.4),
      .84*Math.tanh(pitch/.84),
      .024*Math.sin(12*a+2) + .014*Math.sin(39*a+.5)
    ]
  }
  return [
    .139*Math.sin(5*a) + .061*Math.sin(11*a+.3) + .028*Math.sin(31*a+2.1),
    .197*Math.sin(7*a+.9) + .096*Math.sin(13*a+2.8) + .037*Math.sin(34*a+1.6),
    .029*Math.sin(4*a+2) + .021*Math.sin(15*a+.5)
  ]
}

// Allow the exposure to peak before the camera mount reacts to the impulse.
export function recoil(t: number, near = false) {
  let x = 0, y = 0, roll = 0
  for (const [delay, side, lift, twist] of [
    [.045, -.72, 1.14, .28], [.165, .43, -.76, -.14], [.33, -.22, .34, .17],
    [.59, -.31, -.33, -.07], [.82, .19, .27, -.04], [1.26, .08, -.13, .03]
  ]) {
    const s = t - delay - .20
    if (s <= 0) continue
    const damping = Math.exp(-4.5*s)
    x += side*damping*(Math.sin(24*s)+.32*Math.sin(45*s))
    y += lift*damping*(Math.sin(34*s)+.31*Math.sin(56*s))
    roll += twist*Math.exp(-3.9*s)*Math.sin(18*s)
  }
  // Leave room for the additional pitch on ultrawide screens.
  return [x, y, near ? .53*roll : roll]
}

export function cameraMotion(canvas: HTMLCanvasElement, near = false) {
  // The compositor interpolates independently of expensive disk redraws.
  const rate = near ? 30 : 20
  const idle = canvas.animate(Array.from({ length: 18*rate+1 }, (_, i) => {
    const [x,y,r] = drift(i/rate, near)
    return { translate: `${x}% ${y}%`, rotate: r+'deg' }
  }), {duration: 18000, iterations: Infinity})
  let jolt: Animation | undefined
  return {
    pulse() {
      jolt?.cancel()
      jolt = canvas.animate(Array.from({length: 151}, (_, i) => {
        const [x,y,r] = recoil(i/60, near)
        return {transform: `translate3d(${x}%,${y}%,0) rotate(${r}deg)`}
      }), {duration: 2500})
    },
    // Keep the disk flash on the same clock as the mount, even after a long frame.
    pulseTime() {
      if (jolt && jolt.playState !== 'finished') return Number(jolt.currentTime) / 1000
    },
    running(active: boolean) {
      for (const a of [idle,jolt]) {
        if (a && a.playState !== 'finished') active ? a.play() : a.pause()
      }
    },
    dispose() {
      idle.cancel()
      jolt?.cancel()
    }
  }
}
