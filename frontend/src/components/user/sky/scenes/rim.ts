import deep from '../shaders/deep.glsl?raw'
import pulse from '../shaders/pulse.glsl?raw'
import rim from '../shaders/rim.glsl?raw'
import flecks from '@/assets/member/textures/filaments.webp'

export default { maps: { flecks }, shared: deep + pulse, surface: rim }
