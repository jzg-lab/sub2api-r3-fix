// Camera motion changes texture coordinates, never the read-only paths.
const tables: Partial<Record<'wide' | 'near', ReturnType<typeof traceRays>>> = {}
export function rayTable(camera: 'wide' | 'near' = 'wide') {
  return tables[camera] ??= traceRays(camera === 'near')
}

// Sample the null geodesic u'' = 3u² - u, u = M/r, in a Schwarzschild field.
// Concentrate samples around the critical impact parameter. The lookup is shared
// by both images of the disk, so the fragment shader never integrates per pixel.
function traceRays(near: boolean) {
  const width = near ? 144 : 672
  const height = near ? 128 : 416
  // The panorama observes from infinity. The close view starts at a
  // stationary local observer 10.5 M from the centre (G = c = 1).
  const observerU = near ? 1 / 10.5 : 0
  const potential = observerU ** 2 * (1 - 2 * observerU)
  const steps = 3 * height
  const dt = 2 * Math.PI / steps
  const paths = new Uint8Array(width * height * 2)
  const bending = new Uint8Array(near ? 0 : width * 2)
  const acceleration = (u: number) => 3 * u * u - u

  // The close shader only samples b >= sqrt(27) M outside the shadow.
  // Its smaller table devotes all columns to escaping rays.
  for (let x = 0; x < width; x++) {
    const t = (x + .5) / width
    const delta = t - .34
    const impactOffset = near ? t * t : Math.sign(delta) * (delta / (delta < 0 ? .34 : .22)) ** 2
    const impact = (1 + impactOffset) * Math.sqrt(27)
    let u = observerU
    // Null orbit first integral, (du/dφ)² = 1/b² - u²(1 - 2u).
    let v = near ? Math.sqrt(Math.max(0, 1 / impact ** 2 - potential)) : 1 / impact
    for (let k = 0; k < steps; k++) {
      // Split the scalar into two bytes to use linearly filtered RG8 textures.
      if (k % 3 === 0) {
        const value = Math.round(131070 * u)
        const offset = (x + k / 3 * width) * 2
        paths[offset] = value >> 8
        paths[offset + 1] = value & 255
      }
      const previous = u
      const u1 = u + dt * v / 2
      const v1 = v + dt * acceleration(u) / 2
      const u2 = u + dt * v1 / 2
      const v2 = v + dt * acceleration(u1) / 2
      const u3 = u + dt * v2
      const v3 = v + dt * acceleration(u2)
      u += dt / 6 * (v + 2 * v1 + 2 * v2 + v3)
      v += dt / 6 * (acceleration(previous) + 2 * (acceleration(u1) + acceleration(u2)) + acceleration(u3))
      if (u > .499) {
        for (let row = Math.ceil((k + 1) / 3); row < height; row++) {
          const offset = (x + row * width) * 2
          paths[offset] = paths[offset + 1] = 255
        }
        break
      }
      if (u <= 0) {
        if (near) break
        const angle = (k + previous / (previous - u)) * dt / Math.PI - 1
        const value = Math.round(65535 * Math.max(0, Math.min(1, angle)))
        bending[x * 2] = value >> 8
        bending[x * 2 + 1] = value & 255
        break
      }
    }
  }
  return { width, height, paths, bending }
}
