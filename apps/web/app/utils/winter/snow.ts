import { createSnowAtlas } from './snowAtlas'
import { SNOW_FRAGMENT_SHADER, SNOW_VERTEX_SHADER } from './snowShader'

export type SnowLayer = 'back' | 'front'

const LAYERS: Record<
  SnowLayer,
  { near: number; far: number; area: number; max: number }
> = {
  back: { far: 0.05, near: 0.66, area: 6500, max: 320 },
  front: { far: 0.5, near: 1, area: 80000, max: 26 }
}

const PALETTES = {
  light: {
    core: [1, 1, 1],
    halo: [0.25, 0.47, 0.72],
    haloAlpha: 0.78,
    haloOffset: 0.14,
    nearAlpha: 0.3
  },
  dark: {
    core: [0.94, 0.97, 1],
    halo: [0.55, 0.78, 1],
    haloAlpha: 0.3,
    haloOffset: 0,
    nearAlpha: 0.12
  }
}

const MAX_DPR = 1.5
const STRIDE = 5

const compile = (gl: WebGLRenderingContext, type: number, source: string) => {
  const shader = gl.createShader(type)!
  gl.shaderSource(shader, source)
  gl.compileShader(shader)
  return shader
}

const createProgram = (gl: WebGLRenderingContext) => {
  const program = gl.createProgram()!
  gl.attachShader(program, compile(gl, gl.VERTEX_SHADER, SNOW_VERTEX_SHADER))
  gl.attachShader(
    program,
    compile(gl, gl.FRAGMENT_SHADER, SNOW_FRAGMENT_SHADER)
  )
  gl.linkProgram(program)
  return gl.getProgramParameter(program, gl.LINK_STATUS) ? program : null
}

const seedFlakes = (layer: SnowLayer) => {
  const { near, far, max } = LAYERS[layer]
  const data = new Float32Array(max * STRIDE)
  for (let i = 0; i < max; i++) {
    data.set(
      [
        Math.random(),
        Math.random(),
        Math.random(),
        Math.random(),
        far + (near - far) * Math.random()
      ],
      i * STRIDE
    )
  }
  return data
}

const windAt = (time: number) =>
  14 +
  16 * Math.sin(time * 0.11) +
  11 * Math.sin(time * 0.29 + 1.3) +
  7 * Math.sin(time * 0.73 + 4.1)

export const createSnow = (canvas: HTMLCanvasElement, layer: SnowLayer) => {
  const gl = canvas.getContext('webgl', {
    alpha: true,
    antialias: false,
    depth: false,
    powerPreference: 'low-power',
    failIfMajorPerformanceCaveat: true
  })
  const atlas = createSnowAtlas()
  const program = gl && createProgram(gl)
  if (!gl || !atlas || !program) {
    return null
  }

  gl.useProgram(program)
  gl.enable(gl.BLEND)
  gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)

  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer())
  gl.bufferData(gl.ARRAY_BUFFER, seedFlakes(layer), gl.STATIC_DRAW)
  const seed = gl.getAttribLocation(program, 'a_seed')
  const depth = gl.getAttribLocation(program, 'a_depth')
  gl.enableVertexAttribArray(seed)
  gl.vertexAttribPointer(seed, 4, gl.FLOAT, false, STRIDE * 4, 0)
  gl.enableVertexAttribArray(depth)
  gl.vertexAttribPointer(depth, 1, gl.FLOAT, false, STRIDE * 4, 16)

  gl.bindTexture(gl.TEXTURE_2D, gl.createTexture())
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, atlas)
  gl.generateMipmap(gl.TEXTURE_2D)
  gl.texParameteri(
    gl.TEXTURE_2D,
    gl.TEXTURE_MIN_FILTER,
    gl.LINEAR_MIPMAP_LINEAR
  )
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)

  const uniform = (name: string) => gl.getUniformLocation(program, name)
  const uniforms = {
    size: uniform('u_size'),
    dpr: uniform('u_dpr'),
    time: uniform('u_time'),
    wind: uniform('u_wind'),
    scroll: uniform('u_scroll'),
    core: uniform('u_core'),
    halo: uniform('u_halo'),
    haloAlpha: uniform('u_haloAlpha'),
    haloOffset: uniform('u_haloOffset'),
    nearAlpha: uniform('u_nearAlpha')
  }

  let frame = 0
  let last = 0
  let time = Math.random() * 100
  let wind = 0
  let scroll = window.scrollY
  let count = 0

  const resize = () => {
    const width = canvas.clientWidth
    const height = canvas.clientHeight
    const dpr = Math.min(window.devicePixelRatio, MAX_DPR)
    canvas.width = Math.round(width * dpr)
    canvas.height = Math.round(height * dpr)
    gl.viewport(0, 0, canvas.width, canvas.height)
    gl.uniform2f(uniforms.size, width, height)
    gl.uniform1f(uniforms.dpr, dpr)
    const { area, max } = LAYERS[layer]
    count = Math.min(max, Math.round((width * height) / area))
  }

  const setDark = (dark: boolean) => {
    const palette = PALETTES[dark ? 'dark' : 'light']
    gl.uniform3fv(uniforms.core, palette.core)
    gl.uniform3fv(uniforms.halo, palette.halo)
    gl.uniform1f(uniforms.haloAlpha, palette.haloAlpha)
    gl.uniform1f(uniforms.haloOffset, palette.haloOffset)
    gl.uniform1f(uniforms.nearAlpha, palette.nearAlpha)
  }

  const render = (now: number) => {
    const delta = Math.min((now - last) / 1000, 0.05)
    last = now
    time += delta
    wind += windAt(time) * delta
    scroll += (window.scrollY - scroll) * Math.min(delta * 7, 1)

    gl.uniform1f(uniforms.time, time)
    gl.uniform1f(uniforms.wind, wind)
    gl.uniform1f(uniforms.scroll, scroll)
    gl.clear(gl.COLOR_BUFFER_BIT)
    gl.drawArrays(gl.POINTS, 0, count)
    frame = requestAnimationFrame(render)
  }

  const stop = () => {
    cancelAnimationFrame(frame)
    frame = 0
  }

  const start = () => {
    if (!frame) {
      last = performance.now()
      frame = requestAnimationFrame(render)
    }
  }

  const destroy = () => {
    stop()
    gl.getExtension('WEBGL_lose_context')?.loseContext()
  }

  return { resize, setDark, start, stop, destroy }
}
