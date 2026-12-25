import deep from '../shaders/deep.glsl?raw'
import spiral from '../shaders/spiral.glsl?raw'
import space from '../shaders/space.glsl?raw'
import stars from '../shaders/stars.glsl?raw'
import points from '../shaders/points.glsl?raw'
import flecks from '@/assets/member/textures/filaments.webp'
import lanes from '@/assets/member/textures/lanes.webp'
import stellar from '@/assets/member/textures/stellar.webp'

export default {
  maps: { flecks, lanes, spiral: stellar },
  shared: deep + spiral,
  surface: space,
  points: { vertex: stars, fragment: points, count: 97800 }
}
