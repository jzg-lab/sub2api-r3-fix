import QRCode from 'qrcode'
import type { Activity } from '@/api/activities'
import artwork from './invitation.svg?url'

export interface PosterCopy {
  models: string
  pool: string
  site: string
  title: string
  headline: string
  split: string
  cap: string
  ends: string
  scan: string
  code: string
  terms: string
  url: string
  theme: Activity['theme']
}

const themes = {
  midnight: ['#08162f', '#254468'],
  ruby: ['#3d0a1a', '#8e303c'],
  jade: ['#062728', '#1d5954']
}

export async function renderPoster(copy: PosterCopy): Promise<Blob> {
  const canvas = document.createElement('canvas')
  // 2x artwork for a 600 by 860 portrait invitation.
  canvas.width = 1200
  canvas.height = 1720
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('Canvas unavailable')
  const qr = document.createElement('canvas')
  const envelope = new Image()
  envelope.src = artwork
  await Promise.all([
    envelope.decode(),
    copy.url && QRCode.toCanvas(qr, copy.url, { width: 340, margin: 4, errorCorrectionLevel: 'M' })
  ])
  ctx.scale(2, 2)
  const [base, light] = themes[copy.theme]
  const backdrop = ctx.createRadialGradient(300, 318, 48, 300, 318, 450)
  backdrop.addColorStop(0, light)
  backdrop.addColorStop(1, base)
  ctx.fillStyle = backdrop
  ctx.fillRect(0, 0, 600, 860)
  const gold = ctx.createLinearGradient(36, 0, 566, 0)
  gold.addColorStop(0, '#c69952')
  gold.addColorStop(0.5, '#ffedbc')
  gold.addColorStop(1, '#dcb065')
  ctx.strokeStyle = gold
  ctx.lineWidth = 1
  ctx.strokeRect(20, 20, 560, 820)
  ctx.globalAlpha = 0.4
  ctx.strokeRect(25, 25, 550, 810)
  ctx.globalAlpha = 1
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  const label = (value: string, x: number, y: number, size: number, width: number, color: string | CanvasGradient, weight = 500, serif = false) => {
    const family = serif ? 'Georgia, "Songti SC", "STSong", serif' : '"PingFang SC", "Microsoft YaHei", sans-serif'
    const text = value.trim().replace(/\s+/g, ' ')
    ctx.font = `${weight} ${size}px ${family}`
    const scale = Math.min(1, width / Math.max(1, ctx.measureText(text).width))
    ctx.font = `${weight} ${Math.max(size * scale, size * 0.65)}px ${family}`
    let fitted = text
    if (ctx.measureText(fitted).width > width) {
      const chars = Array.from(text)
      while (chars.length && ctx.measureText(chars.join('') + '…').width > width) chars.pop()
      fitted = chars.join('') + '…'
    }
    ctx.fillStyle = color
    ctx.fillText(fitted, x, y)
  }
  label(copy.site, 300, 60, 19, 400, '#ffe5b2', 600)
  label('P E R S O N A L    I N V I T A T I O N', 300, 88, 10, 426, '#d4b479')
  label(copy.title, 300, 135, 36, 502, '#fff6df', 600, true)
  label(copy.models, 300, 178, 18, 510, '#ffe5b2')
  ctx.drawImage(envelope, 110, 189, 380, 254)
  label(copy.headline, 300, 466, 39, 516, gold, 700, true)
  label(copy.split, 300, 514, 23, 510, '#fff4da', 600)
  label(copy.cap, 300, 549, 20, 510, '#ffe5b2', 600)
  label(copy.pool, 300, 581, 16, 510, '#fff3d9')
  ctx.fillStyle = '#fff4d9'
  ctx.fillRect(40, 606, 520, 181)
  if (copy.url) ctx.drawImage(qr, 386, 611, 170, 170)
  else {
    ctx.strokeStyle = '#c69952'
    ctx.strokeRect(402, 627, 138, 138)
    label('QR', 471, 696, 24, 120, '#815826')
  }
  label(copy.scan, 212, 647, 21, 308, base, 600)
  label(copy.code, 212, 691, 19, 300, '#815826', 600)
  label(copy.ends, 212, 734, 15, 304, base)
  label(copy.terms, 300, 814, 14, 514, '#f7e1b7')
  return new Promise<Blob>((resolve, reject) => canvas.toBlob(blob => {
    if (blob) resolve(blob)
    else reject(new Error('PNG unavailable'))
  }, 'image/png'))
}
