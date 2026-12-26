import solar from '../shaders/solar.glsl?raw'
import system from '../shaders/system.glsl?raw'
import planet from '../shaders/planet.glsl?raw'
import links from '../shaders/links.glsl?raw'
import diffraction from '../shaders/diffraction.glsl?raw'
import noiseMap from '@/assets/member/textures/filaments.webp'
import oceanMap from '@/assets/member/textures/terra.webp'
import weather from '@/assets/member/textures/weather.webp'
import cities from '@/assets/member/textures/cities.webp'
import terrainHD from '@/assets/member/textures/terra-hd.webp'
import weatherHD from '@/assets/member/textures/weather-hd.webp'
import lightsHD from '@/assets/member/textures/cities-hd.webp'

export default {
  hdMaps: { noiseMap, oceanMap: terrainHD, weather: weatherHD, cities: lightsHD },
  maps: { noiseMap, oceanMap, weather, cities },
  shared: solar,
  surface: system + planet,
  points: { vertex: links, fragment: diffraction, count: 48 * 72 }
}
