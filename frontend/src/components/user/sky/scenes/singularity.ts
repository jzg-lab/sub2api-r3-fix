import deep from '../shaders/deep.glsl?raw'
import pulse from '../shaders/pulse.glsl?raw'
import lens from '../shaders/lens.glsl?raw'
import flecks from '@/assets/member/textures/filaments.webp'
import dustMap from '@/assets/member/textures/dust.webp'
import { rayTable } from '../rayTable'

export default {
  maps: { flecks, dust: dustMap },
  shared: deep + pulse,
  surface: lens,
  rays: () => rayTable('wide')
}
