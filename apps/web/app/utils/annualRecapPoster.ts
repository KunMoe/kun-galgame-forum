import type { RecapPosterStat } from '~/constants/annualRecap'

const WIDTH = 1080
const PAD = 72
const INK = '#1b2540'
const MUTED = '#5b6785'
const BLUE = '#006fee'
const PAPER = '#dcebff'
const DISC = '#bcd9ff'
const CARD = '#ffffff'

export type RecapPoster = {
  year: number
  ownerName: string
  title: string
  description: string
  mascot: string
  stats: RecapPosterStat[]
  footer: string
}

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

export const drawRecapPoster = async (poster: RecapPoster): Promise<Blob> => {
  const [mascot] = await Promise.all([
    loadImage(`/annual-recap/${poster.mascot}.webp`),
    document.fonts.ready
  ])
  const family = getComputedStyle(document.body).fontFamily
  const rows = Math.ceil(poster.stats.length / 2)
  const statsTop = 800
  const height = statsTop + rows * 172 + 150

  const canvas = document.createElement('canvas')
  canvas.width = WIDTH
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    throw new Error('canvas is not available')
  }
  const font = (weight: number, size: number) => {
    ctx.font = `${weight} ${size}px ${family}`
  }
  const inner = WIDTH - PAD * 2

  ctx.fillStyle = PAPER
  ctx.fillRect(0, 0, WIDTH, height)
  ctx.fillStyle = DISC
  ctx.beginPath()
  ctx.arc(WIDTH - 210, 470, 400, 0, Math.PI * 2)
  ctx.fill()

  const scale = Math.min(500 / mascot.width, 560 / mascot.height)
  const w = mascot.width * scale
  const h = mascot.height * scale
  ctx.drawImage(mascot, WIDTH - 40 - w - (500 - w) / 2, 480 - h / 2, w, h)

  ctx.textBaseline = 'alphabetic'
  ctx.fillStyle = BLUE
  font(700, 34)
  ctx.fillText(`鲲 Galgame 论坛 · ${poster.year} 年终总结`, PAD, 112)

  const left = 470
  ctx.fillStyle = INK
  font(700, 52)
  ctx.fillText(fitText(ctx, poster.ownerName, left), PAD, 252)
  ctx.fillStyle = MUTED
  font(400, 34)
  ctx.fillText('今年的称号是', PAD, 330)

  ctx.fillStyle = BLUE
  let size = 84
  font(800, size)
  while (ctx.measureText(poster.title).width > left && size > 48) {
    size -= 4
    font(800, size)
  }
  ctx.fillText(poster.title, PAD, 430)

  ctx.fillStyle = INK
  font(400, 34)
  wrapPosterText(
    poster.description,
    left - 20,
    (text) => ctx.measureText(text).width
  ).forEach((line, i) => ctx.fillText(line, PAD, 512 + i * 52))

  const gap = 24
  const tile = (inner - gap) / 2
  poster.stats.forEach((stat, i) => {
    const last = i === poster.stats.length - 1 && i % 2 === 0
    const x = PAD + (i % 2) * (tile + gap)
    const y = statsTop + Math.floor(i / 2) * 172
    ctx.fillStyle = CARD
    ctx.beginPath()
    ctx.roundRect(x, y, last ? inner : tile, 148, 28)
    ctx.fill()
    ctx.fillStyle = MUTED
    font(400, 30)
    ctx.fillText(stat.label, x + 32, y + 52)
    ctx.fillStyle = INK
    font(700, 58)
    ctx.fillText(stat.value.toLocaleString('en-US'), x + 32, y + 120)
  })

  ctx.fillStyle = MUTED
  font(400, 28)
  ctx.textAlign = 'center'
  ctx.fillText(fitText(ctx, poster.footer, inner), WIDTH / 2, height - 60)

  return await new Promise((resolve, reject) =>
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error('empty canvas'))),
      'image/png'
    )
  )
}
