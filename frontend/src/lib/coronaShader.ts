import { ALONG } from "./ringShader";

/** The light round a dark body (the Eclipse style): what shows of the sun behind the voice's pill, the timer's clock and the timer's moon.
 *  The body is a rounded rectangle, so one shader draws a disc and a capsule. Streams of light leave its outline, longer where slow noise
 *  is high, and fall away before the canvas ends. The body itself is left clear: the page draws it. */
export const coronaShader = `#version 300 es
precision mediump float; // as ShaderMount's vertex shader declares u_resolution (see ringShader.ts)

uniform vec2 u_resolution;
uniform float u_pixelRatio;
uniform float u_clock; // seconds
uniform float u_flow;  // how far the light has streamed outward: faster while it is brighter
uniform vec4 u_color;
uniform vec2 u_half;    // half the body's size, in CSS pixels
uniform float u_radius; // its corners
uniform float u_reach;  // how far from it the light may go
uniform float u_spill;  // how far it spills in over the body's edge
uniform float u_level;  // 0 a thin ring, 1 a flare
uniform float u_arc;    // the share of the outline that is lit, clockwise from the top, with a bead at its end; below 0 all of it
uniform float u_moon;   // the body is the sun and a moon crosses it, 0 just touching to 1 total; below 0 there is none
uniform float u_sweep;  // towards 1 while something is being worked out: the light runs round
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
  if (d > u_reach || (u_moon < 0.0 && d < -2.0 - 3.0 * u_spill)) { // nothing here: most of a pill's inside, and the corners
    fragColor = vec4(0.0);
    return;
  }
  float s = along(p, u_half, u_radius);
  float around = 4.0 * (m.x + m.y) + TAU * u_radius;

  float out_ = max(d, 0.0);

  // Noise read on a circle as long as the outline, so it meets itself without a seam. The rays sway a little as they leave, more the
  // farther out they are: straight ones stand on the long sides of a capsule like a barcode.
  float turn = TAU * s;
  vec2 c = vec2(cos(turn), sin(turn)) * around / TAU + 100.0;
  float sway = noise(vec3(c / 38.0, u_clock * 0.22)) - 0.5;
  turn += TAU * sway * out_ * 0.9 / around;
  c = vec2(cos(turn), sin(turn)) * around / TAU + 100.0;

  // Everything slow is in where the light reaches, everything quick in how it flows outward (u_flow), so a voice never makes it jump.
  float lobes = noise(vec3(c / 40.0, u_clock * 0.28));
  float rays = noise(vec3(c / 8.0, u_clock * 0.45 + 7.0));
  float silk = noise(vec3(c / 14.0, u_flow - out_ * 0.045));

  float level = u_level;
  if (u_moon >= 0.0) level = 0.14 + 0.6 * smoothstep(0.75, 1.0, u_moon) + 0.07 * sin(1.3 * u_clock) * smoothstep(0.98, 1.0, u_moon);
  float reach = u_reach * (0.05 + 0.38 * level) * (0.6 + 0.8 * lobes) * (0.45 + 1.1 * rays);
  float light = u_spill > 0.0 && d < 0.0 ? 0.8 * exp(d / (0.9 + u_spill * 0.45 * level)) : exp(-out_ / 1.2) + 0.3 * exp(-out_ / 4.5) + (0.3 + 0.42 * level) * exp(-out_ / reach) * mix(1.0, 0.5 + silk, 0.25 * smoothstep(0.0, 7.0, out_));

  float behind = fract(u_clock * 0.42 - s);
  light *= mix(1.0, 0.2 + 1.5 * exp(-4.0 * behind) * smoothstep(0.0, 0.16, behind), u_sweep);
  if (u_arc >= 0.0) {
    float lit = u_arc >= 1.0 ? 1.0 : smoothstep(0.0, 14.0 / around, u_arc - s) * smoothstep(0.0, 16.0 / around, s); // both ends soft
    light *= mix(0.13, 1.0, lit);
    float gap = abs(fract(s - u_arc + 0.5) - 0.5) * around;
    light += exp(-gap * gap / 90.0) * 1.2 * exp(-out_ / 9.0) + exp(-(gap * gap + out_ * out_) / 900.0) * 0.5;
  }
  light *= (u_spill > 0.0 ? 1.0 : smoothstep(-0.7, 0.7, d)) * (1.0 - smoothstep(0.35, 1.0, out_ / u_reach));

  float disc = 0.0;
  if (u_moon >= 0.0) {
    vec2 off = vec2(0.92, 0.39) * (1.0 - u_moon) * 2.04 * u_radius;
    float moon = smoothstep(-0.7, 0.7, length(p - off) - u_radius * 1.005);
    disc = smoothstep(1.3, -0.3, d); // over the light's inner edge, so no dark line stands between the two
    light = max(light * mix(0.6, 1.0, smoothstep(0.85, 1.0, u_moon)), disc) * moon;
  }
  float a = clamp(light, 0.0, 1.0);
  a = clamp(a + (hash(vec3(gl_FragCoord.xy, 1.0)) - 0.5) / 160.0 * step(0.004, a), 0.0, 1.0); // breaks up the steps of a faint fade
  vec3 color = mix(u_color.rgb, vec3(1.0), u_core * smoothstep(0.55, 1.0, a));
  // The sun is no lamp: it deepens towards its limb, as the real one does.
  float limb = min(length(p) / u_radius, 1.0);
  color = mix(color, pow(u_color.rgb, vec3(1.0 + 2.2 * limb * limb * limb)), disc);
  fragColor = vec4(color * a, a);
}
`;
