/** The dictation pill's wave: how loud the voice was, sent out from the middle toward both ends. */

/** Bars from the middle to one end. */
export const HALF = 13;
/** How fast the wave travels, in bars a second: the middle to an end in about three quarters of a second. */
const SPEED = 17;
// How quickly the middle follows the voice: up fast, down a little slower, so the wave breathes instead of flickering.
const ATTACK = 45;
const RELEASE = 150;

export class Wave {
  private now = 0;
  private level = 0;
  private target = 0;
  private trail: { t: number; v: number }[] = [];

  /** The loudness the microphone reports (0 to 1); call again with 0 for silence. */
  hear(loudness: number) {
    this.target = Math.max(0, Math.min(1, loudness));
  }

  /** Moves the clock on to `now` (milliseconds): the middle follows the voice and what it said moves outward. */
  step(now: number) {
    const dt = Math.max(0, Math.min(100, now - this.now));
    this.now = now;
    const tau = this.target > this.level ? ATTACK : RELEASE;
    this.level += (this.target - this.level) * (1 - Math.exp(-dt / tau));
    this.trail.push({ t: now, v: this.level });
    const keep = now - (HALF / SPEED) * 1000 - 100;
    while (this.trail.length > 2 && this.trail[1].t < keep) this.trail.shift();
  }

  /** How high the bar `k` places from the middle stands, 0 to 1: the voice as it was `k / SPEED` seconds ago, fading toward the end. */
  at(k: number): number {
    const when = this.now - (k / SPEED) * 1000;
    let v = 0;
    for (let i = this.trail.length - 1; i >= 0; i--) {
      const a = this.trail[i];
      if (a.t <= when) {
        const b = this.trail[i + 1];
        v = b ? a.v + ((b.v - a.v) * (when - a.t)) / Math.max(1, b.t - a.t) : a.v;
        break;
      }
    }
    return v * Math.max(0, 1 - (k / HALF) ** 2);
  }

  /** Nothing is moving: the line is flat and quiet. */
  get flat(): boolean {
    return this.target === 0 && this.trail.every((s) => s.v < 0.004);
  }
}

// What the bars stand at with no voice: a low row of small bumps, fading toward the ends.
const REST = 0.15;

/** How high each bar stands (0 to 1), from the left end to the right: the resting bumps, lifted by the voice. */
export function lifts(w: Wave, now: number, writing = false): number[] {
  const out: number[] = [];
  for (let i = -(HALF - 1); i < HALF; i++) {
    const k = Math.abs(i);
    const fade = Math.max(0, 1 - (k / HALF) ** 2);
    // Writing it down: the bumps stay low and a slow ripple passes out from the middle.
    out.push(writing ? fade * (0.12 + 0.1 * Math.sin(k * 0.9 - now / 170)) : REST * fade + w.at(k) * (0.74 + 0.26 * Math.sin(k * 1.9 + now / 210)));
  }
  return out;
}
