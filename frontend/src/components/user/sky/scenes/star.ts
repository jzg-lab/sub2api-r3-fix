import deep from '../shaders/deep.glsl?raw'
import flare from '../shaders/flare.glsl?raw'
import plasma from '../shaders/plasma.glsl?raw'
import particles from '../shaders/particles.glsl?raw'
import diffraction from '../shaders/diffraction.glsl?raw'
import flecks from '@/assets/member/textures/filaments.webp'
import dustMap from '@/assets/member/textures/dust.webp'
import cells from '@/assets/member/textures/cells.webp'

export default {
  maps: { flecks, dust: dustMap, cells },
  shared: deep + flare,
  surface: plasma,
  points: { vertex: particles, fragment: diffraction, count: 288 * 144 }
}
