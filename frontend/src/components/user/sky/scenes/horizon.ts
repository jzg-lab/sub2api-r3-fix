import deep from '../shaders/deep.glsl?raw'
import pulse from '../shaders/pulse.glsl?raw'
import accretion from '../shaders/accretion.glsl?raw'
import probe from '../shaders/probe.glsl?raw'
import rim from '../shaders/rim.glsl?raw'
import horizon from '../shaders/horizon.glsl?raw'
import infall from '../shaders/infall.glsl?raw'
import diffraction from '../shaders/diffraction.glsl?raw'
import flecks from '@/assets/member/textures/filaments.webp'
import streams from '@/assets/member/textures/veils.webp'
import { rayTable } from '../rayTable'

export default {
  rail: { maps: { flecks }, shared: deep + pulse, surface: rim },
  maps: { flecks, streams },
  shared: deep + pulse + accretion,
  surface: probe + horizon,
  points: { vertex: infall, fragment: diffraction, count: 8192 },
  rays: () => rayTable('near')
}
