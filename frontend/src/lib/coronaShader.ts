import { ALONG } from "./ringShader";

/** The light round a dark body (the Eclipse style): what shows of the sun behind the voice's pill, the timer's clock and the timer's moon.
 *  The body is a rounded rectangle, so one shader draws a disc and a capsule. Streams of light leave its outline, longer where slow noise
 *  is high, and fall away before the canvas ends. The body itself is left clear: the page draws it. */
export const coronaShader = `#version 300 es
precision mediump float; // as ShaderMount's vertex shader declares u_resolution (see ringShader.ts)

uniform vec2 u_resolution;
uniform float u_pixelRatio;
uniform float u_time;
uniform vec4 u_color;
uniform vec2 u_half;    // half the body's size, in CSS pixels
uniform float u_radius; // its corners
uniform float u_reach;  // how far from it the light may go
uniform float u_level;  // 0 a thin ring, 1 a flare
uniform float u_arc;    // the share of the outline that is lit, clockwise from the top, with a bead at its end; below 0 all of it
uniform float u_moon;   // the body is the sun and a moon crosses it, 0 just touching to 1 total; below 0 there is none
uniform float u_sweep;  // 1 while something is being worked out: the light runs round
uniform float u_core;   // how white the brightest light gets (0 on a light theme, where white is nothing)

out vec4 fragColor;

const float TAU = 6.28318530718;
${ALONG}
float hash(vec3 p) {
  p = fract(p * 0.1031);
  p += dot(p, p.zyx + 31.32);
  return fract((p.x + p.y) * p.z);
}
float noise(vec3 p) {
  vec3 i = floor(p), f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  return mix(
    mix(mix(hash(i), hash(i + vec3(1, 0, 0)), f.x), mix(hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)), f.x), f.y),
    mix(mix(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), f.x), mix(hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)), f.x), f.y),
    f.z);
}

void main() {
  vec2 p = (gl_FragCoord.xy - 0.5 * u_resolution) / u_pixelRatio;
  vec2 m = u_half - u_radius;
  vec2 q = abs(p) - m;
  float d = length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - u_radius; // distance from the outline, below 0 inside
  float s = along(p, u_half, u_radius);
  float around = 4.0 * (m.x + m.y) + TAU * u_radius;

  // Noise read on a circle as long as the outline, so it meets itself without a seam.
  vec2 c = vec2(cos(TAU * s), sin(TAU * s)) * around / TAU + 100.0;
  float broad = noise(vec3(c / 46.0, u_time * 0.35));
  float stream = noise(vec3(c / 11.0, u_time * 0.5));
  float fine = noise(vec3(c / 2.6, u_time * 0.3 + d * 0.015));

  float level = u_level;
  if (u_moon >= 0.0) level = 0.12 + 0.7 * smoothstep(0.8, 1.0, u_moon);
  float reach = u_reach * (0.07 + 0.5 * level) * (0.3 + 1.5 * stream * stream) * (0.45 + 1.1 * broad);
  float out_ = max(d, 0.0);
  float light = exp(-out_ / 1.3) + (0.45 + 0.4 * level) * exp(-out_ / reach) * (0.45 + 1.1 * fine);

  if (u_sweep > 0.5) {
    float behind = fract(u_time * 0.42 - s);
    light *= 0.22 + 1.7 * exp(-4.5 * behind) * smoothstep(0.0, 0.1, behind);
  }
  if (u_arc >= 0.0) {
    float lit = u_arc >= 1.0 ? 1.0 : smoothstep(0.0, 3.0 / around, u_arc - s);
    light *= mix(0.13, 1.0, lit);
    float gap = abs(fract(s - u_arc + 0.5) - 0.5) * around;
    light += exp(-gap * gap / 90.0) * 1.2 * exp(-out_ / 9.0) + exp(-(gap * gap + out_ * out_) / 900.0) * 0.5;
  }
  light *= smoothstep(-0.7, 0.7, d) * (1.0 - smoothstep(0.5, 1.0, out_ / u_reach));

  if (u_moon >= 0.0) {
    vec2 off = vec2(0.92, 0.39) * (1.0 - u_moon) * 2.04 * u_radius;
    float moon = smoothstep(-0.7, 0.7, length(p - off) - u_radius * 1.005);
    light = max(light, smoothstep(0.7, -0.7, d)) * moon;
  }
  float a = clamp(light, 0.0, 1.0);
  a = clamp(a + (hash(vec3(gl_FragCoord.xy, 1.0)) - 0.5) / 160.0 * step(0.004, a), 0.0, 1.0); // breaks up the steps of a faint fade
  fragColor = vec4(mix(u_color.rgb, vec3(1.0), u_core * smoothstep(0.55, 1.0, a)) * a, a);
}
`;
