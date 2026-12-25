export const SNOW_VERTEX_SHADER = `
attribute vec4 a_seed;
attribute float a_depth;

uniform vec2 u_size;
uniform float u_dpr;
uniform float u_time;
uniform float u_wind;
uniform float u_scroll;
uniform float u_nearAlpha;

varying float v_alpha;
varying float v_soft;
varying float v_blur;
varying float v_cell;
varying vec3 v_spin;

const float PAD = 48.0;
const float FOCUS = 0.62;

void main() {
  float phase = a_seed.z * 6.2831853;
  float vary = a_seed.w;

  float near = smoothstep(FOCUS, 1.0, a_depth);
  float size = mix(2.4, 17.0, pow(a_depth / FOCUS, 1.7));
  size = mix(size, 64.0, near) * mix(0.75, 1.25, vary);

  float fall = mix(16.0, 78.0, a_depth) * mix(0.8, 1.2, vary);
  float sway = sin(u_time * mix(0.35, 0.8, vary) + phase) * mix(5.0, 26.0, a_depth)
    + sin(u_time * 1.9 + phase * 3.0) * mix(1.0, 5.0, a_depth);

  vec2 span = u_size + PAD * 2.0;
  vec2 world = a_seed.xy * span;
  world.x += u_wind * mix(0.3, 1.0, a_depth) + sway;
  world.y += u_time * fall - u_scroll * mix(0.05, 0.4, a_depth);
  vec2 p = mod(world, span) - PAD;

  gl_Position = vec4(p.x / u_size.x * 2.0 - 1.0, 1.0 - p.y / u_size.y * 2.0, 0.0, 1.0);
  gl_PointSize = size * u_dpr;

  v_soft = max(1.0 - smoothstep(5.0, 8.0, size), smoothstep(0.1, 0.45, near));
  v_blur = near * 5.0;
  v_alpha = mix(0.5, 1.0, smoothstep(0.0, FOCUS, a_depth)) * mix(1.0, u_nearAlpha, near);
  v_cell = floor(a_seed.z * 4.0);

  float angle = phase + u_time * mix(-0.5, 0.5, vary);
  float tumble = mix(0.45, 1.0, abs(cos(u_time * mix(0.3, 0.9, a_seed.z) + phase)));
  v_spin = vec3(cos(angle), sin(angle), tumble);
}
`

export const SNOW_FRAGMENT_SHADER = `
precision mediump float;

uniform sampler2D u_atlas;
uniform vec3 u_core;
uniform vec3 u_halo;
uniform float u_haloAlpha;
uniform float u_haloOffset;

varying float v_alpha;
varying float v_soft;
varying float v_blur;
varying float v_cell;
varying vec3 v_spin;

float crystal(vec2 p, float blur) {
  vec2 q = vec2(p.x * v_spin.x - p.y * v_spin.y, (p.x * v_spin.y + p.y * v_spin.x) / v_spin.z);
  vec2 uv = clamp(q, -1.0, 1.0) * 0.5 + 0.5;
  return texture2D(u_atlas, vec2((uv.x + v_cell) * 0.25, uv.y), blur).a;
}

void main() {
  vec2 p = gl_PointCoord * 2.0 - 1.0;
  float r = length(p);
  if (r > 1.0) discard;

  vec2 lit = p - vec2(u_haloOffset * 0.6, u_haloOffset);
  float disc = 1.0 - smoothstep(0.25, 0.95, r);
  float body = mix(crystal(p, v_blur), disc * (1.0 - 0.45 * v_soft * step(v_blur, 0.01)), v_soft);

  float discHalo = (1.0 - smoothstep(0.2, 1.0, length(lit))) * (1.0 - min(v_blur, 1.0));
  float halo = mix(min(crystal(lit, 2.0) * 1.5, 1.0), discHalo, v_soft) * u_haloAlpha;
  float alpha = body + halo * (1.0 - body);
  vec3 color = u_core * body + u_halo * halo * (1.0 - body);

  gl_FragColor = vec4(color, alpha) * v_alpha;
}
`
