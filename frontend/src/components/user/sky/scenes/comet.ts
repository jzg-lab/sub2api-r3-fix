import solar from '../shaders/solar.glsl?raw'
import system from '../shaders/system.glsl?raw'
import comet from '../shaders/comet.glsl?raw'
import rings from '../shaders/rings.glsl?raw'
import diffraction from '../shaders/diffraction.glsl?raw'
import noiseMap from '@/assets/member/textures/filaments.webp'
import moonMap from '@/assets/member/textures/stellar.webp'

export default {
  maps: { noiseMap, moonMap },
  shared: solar,
  surface: system + comet,
  points: { vertex: rings, fragment: diffraction, count: 1950 }
}
