const CELL = 256

interface Dendrite {
  branches: number[]
  angle: number
  reach: number
  core: number
}

const DENDRITES: Dendrite[] = [
  { branches: [0.34, 0.52, 0.7, 0.86], angle: 60, reach: 0.4, core: 0.16 },
  { branches: [0.45, 0.74], angle: 60, reach: 0.34, core: 0.3 },
  { branches: [0.28, 0.42, 0.56, 0.7, 0.84], angle: 52, reach: 0.3, core: 0.1 },
  { branches: [0.6, 0.78], angle: 60, reach: 0.44, core: 0.24 }
]

const drawArm = (
  ctx: CanvasRenderingContext2D,
  length: number,
  shape: Dendrite
) => {
  ctx.lineWidth = 9
  ctx.beginPath()
  ctx.moveTo(0, 0)
  ctx.lineTo(length, 0)
  ctx.stroke()

  const angle = (shape.angle * Math.PI) / 180
  ctx.lineWidth = 6.5
  for (const at of shape.branches) {
    const size = length * shape.reach * (1.15 - at)
    for (const side of [-1, 1]) {
      ctx.beginPath()
      ctx.moveTo(length * at, 0)
      ctx.lineTo(
        length * at + Math.cos(angle) * size,
        Math.sin(angle) * size * side
      )
      ctx.stroke()
    }
  }
}

export const createSnowAtlas = () => {
  const canvas = document.createElement('canvas')
  canvas.width = CELL * DENDRITES.length
  canvas.height = CELL
  const ctx = canvas.getContext('2d')
  if (!ctx) {
    return null
  }
  ctx.strokeStyle = '#fff'
  ctx.lineCap = 'round'

  DENDRITES.forEach((shape, index) => {
    const length = CELL * 0.4
    for (let arm = 0; arm < 6; arm++) {
      ctx.save()
      ctx.translate(CELL * (index + 0.5), CELL / 2)
      ctx.rotate((arm * Math.PI) / 3)
      drawArm(ctx, length, shape)
      const radius = length * shape.core
      ctx.lineWidth = 7
      ctx.beginPath()
      ctx.moveTo(radius, 0)
      ctx.lineTo(radius / 2, (radius * Math.sqrt(3)) / 2)
      ctx.stroke()
      ctx.restore()
    }
  })

  return canvas
}
