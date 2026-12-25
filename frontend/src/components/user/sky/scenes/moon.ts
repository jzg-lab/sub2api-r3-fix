import solar from '../shaders/solar.glsl?raw'
import system from '../shaders/system.glsl?raw'
import probe from '../shaders/probe.glsl?raw'
import moon from '../shaders/moon.glsl?raw'
import rings from '../shaders/rings.glsl?raw'
import diffraction from '../shaders/diffraction.glsl?raw'
import noiseMap from '@/assets/member/textures/filaments.webp'
import moonMap from '@/assets/member/textures/lro.webp'
import oceanMap from '@/assets/member/textures/ocean.webp'

export default {
  maps: { noiseMap, moonMap, oceanMap },
  shared: solar,
  surface: system + probe + moon,
  points: { vertex: rings, fragment: diffraction, count: 360 }
}
