import type { AnnualRecap } from '#shared/utils/api/schemas'
import type { RecapPosterStat } from '~/constants/annualRecap'

const WIDTH = 1080
const HEIGHT = 1620
const EDGE = 26
const PAD = 64
const INK = '#23304d'
const MUTED = '#66718c'
const ACCENT = '#e8590c'
const BLUE = '#1d7be8'
const DISPLAY = '"Kun Recap Display"'

export type RecapPoster = {
  year: number
  ownerName: string
  title: string
  description: string
  scene: string
  figure: string
  stats: RecapPosterStat[]
  footer: string
}

// The site also answers on its backup domain, so a link names the one in use.
export const recapShareLink = (recap: AnnualRecap) =>
  recap.share_token
    ? `${window.location.origin}/annual-recap/share/${recap.share_token}`
    : window.location.origin

const loadImage = (src: string) =>
  new Promise<HTMLImageElement>((resolve, reject) => {
    const image = new Image()
    image.onload = () => resolve(image)
    image.onerror = () => reject(new Error(`cannot load ${src}`))
    image.src = src
  })

export const wrapPosterText = (
  text: string,
  maxWidth: number,
  measure: (text: string) => number
): string[] => {
  const lines: string[] = []
  let line = ''
  for (const char of text) {
    if (line && measure(line + char) > maxWidth) {
      // A closing mark never starts a line.
      if (/[，。！？、）」♡]/.test(char)) {
        lines.push(line + char)
        line = ''
        continue
      }
      lines.push(line)
      line = ''
    }
    line += char
  }
  return line ? [...lines, line] : lines
}

const fitText = (
  ctx: CanvasRenderingContext2D,
  text: string,
  maxWidth: number
) => {
  if (ctx.measureText(text).width <= maxWidth) {
    return text
  }
  let cut = text
  while (cut && ctx.measureText(`${cut}…`).width > maxWidth) {
    cut = [...cut].slice(0, -1).join('')
  }
  return `${cut}…`
}

const drawCover = (
  ctx: CanvasRenderingContext2D,
  image: HTMLImageElement,
  width: number,
  height: number
) => {
  const scale = Math.max(width / image.width, height / image.height)
  const w = image.width * scale
  const h = image.height * scale
  ctx.drawImage(image, (width - w) / 2, (height - h) / 2, w, h)
}

const roundedBox = (
  ctx: CanvasRenderingContext2D,
  color: string,
  x: number,
  y: number,
  w: number,
  h: number,
  radius: number
) => {
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.roundRect(x, y, w, h, radius)
  ctx.fill()
}

const drawTitleStrip = (ctx: CanvasRenderingContext2D, title: string) => {
  const size = 96
  const step = 106
  const w = 156
  const x = WIDTH - PAD - w - 14
  const h = 176 + [...title].length * step
  ctx.fillStyle = '#ffffff'
  ctx.beginPath()
  ctx.moveTo(x, 0)
  ctx.lineTo(x + w, 0)
  ctx.lineTo(x + w, h + 34)
  ctx.lineTo(x + w / 2, h)
  ctx.lineTo(x, h + 34)
  ctx.closePath()
  ctx.fill()
  ctx.textAlign = 'center'
  ctx.fillStyle = MUTED
  ctx.font = `26px ${DISPLAY}`
  ctx.fillText('称号', x + w / 2, 100)
  ctx.fillStyle = ACCENT
  ctx.font = `${size}px ${DISPLAY}`
  ;[...title].forEach((char, i) =>
    ctx.fillText(char, x + w / 2, 216 + i * step)
  )
  ctx.textAlign = 'left'
}

export const drawRecapPoster = async (poster: RecapPoster): Promise<Blob> => {
  const [scene, figure, icon] = await Promise.all([
    loadImage(`/annual-recap/scene/${poster.scene}.webp`),
    loadImage(`/annual-recap/figure/${poster.figure}.webp`),
    loadImage('/favicon.webp'),
    document.fonts.load(`40px ${DISPLAY}`),
    document.fonts.ready
  ])
  const canvas = document.createElement('canvas')
  canvas.width = WIDTH
  canvas.height = HEIGHT
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('canvas is not available')
  }
  const family = getComputedStyle(document.body).fontFamily
  const font = (weight: number, size: number) => {
    ctx.font = `${weight} ${size}px ${family}`
  }

  drawCover(ctx, scene, WIDTH, HEIGHT)
  ctx.strokeStyle = '#ffffff'
  ctx.lineWidth = EDGE * 2
  ctx.strokeRect(0, 0, WIDTH, HEIGHT)

  const figureHeight = 1040
  const figureWidth = (figure.width / figure.height) * figureHeight
  ctx.drawImage(
    figure,
    Math.max(-40, 400 - figureWidth / 2),
    1190 - figureHeight,
    figureWidth,
    figureHeight
  )
  drawTitleStrip(ctx, poster.title)

  const brand = '鲲 Galgame 论坛'
  font(800, 36)
  const brandWidth = ctx.measureText(brand).width
  roundedBox(ctx, '#ffffff', PAD - 14, PAD - 8, brandWidth + 128, 84, 42)
  ctx.drawImage(icon, PAD + 2, PAD + 4, 60, 60)
  ctx.fillStyle = INK
  ctx.textBaseline = 'alphabetic'
  ctx.fillText(brand, PAD + 78, PAD + 47)

  const panelTop = 1056
  const panelWidth = WIDTH - PAD * 2
  roundedBox(
    ctx,
    'rgba(255, 255, 255, 0.94)',
    PAD,
    panelTop,
    panelWidth,
    HEIGHT - panelTop - PAD,
    30
  )

  ctx.save()
  ctx.translate(PAD + 34, panelTop - 40)
  ctx.rotate(-0.02)
  font(800, 44)
  const label = fitText(ctx, poster.ownerName, 520)
  const nameWidth = ctx.measureText(label).width
  ctx.font = `30px ${DISPLAY}`
  const suffix = ` ${poster.year} 年终总结`
  const suffixWidth = ctx.measureText(suffix).width
  roundedBox(ctx, BLUE, 0, 0, nameWidth + suffixWidth + 56, 80, 14)
  ctx.fillStyle = '#ffffff'
  font(800, 44)
  ctx.fillText(label, 28, 55)
  ctx.font = `30px ${DISPLAY}`
  ctx.fillText(suffix, 28 + nameWidth, 53)
  ctx.restore()

  ctx.fillStyle = INK
  font(500, 31)
  const lines = wrapPosterText(
    poster.description,
    panelWidth - 84,
    (text) => ctx.measureText(text).width
  ).slice(0, 2)
  lines.forEach((line, i) =>
    ctx.fillText(line, PAD + 42, panelTop + 96 + i * 46)
  )

  const columns = 4
  const cell = (panelWidth - 56) / columns
  poster.stats.forEach((stat, i) => {
    const x = PAD + 42 + (i % columns) * cell
    const y = panelTop + 214 + Math.floor(i / columns) * 118
    ctx.fillStyle = MUTED
    font(500, 25)
    ctx.fillText(stat.label, x, y)
    ctx.fillStyle = INK
    let size = 48
    ctx.font = `${size}px ${DISPLAY}`
    const value = stat.value.toLocaleString('en-US')
    while (ctx.measureText(value).width > cell - 18 && size > 28) {
      size -= 2
      ctx.font = `${size}px ${DISPLAY}`
    }
    ctx.fillText(value, x, y + 54)
  })

  ctx.textAlign = 'center'
  ctx.fillStyle = MUTED
  font(500, 23)
  ctx.fillText(
    fitText(ctx, poster.footer, panelWidth - 60),
    WIDTH / 2,
    HEIGHT - PAD - 24
  )

  return await new Promise((resolve, reject) =>
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('empty canvas'))),
      'image/png'
    )
  )
}
