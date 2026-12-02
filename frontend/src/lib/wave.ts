/** The dictation pill's wave: how loud the voice was, sent out from the middle toward both ends. */

/** Columns from the middle to one end, the middle counted (the pill's matrix is 2 * HALF - 1 columns wide). */
export const HALF = 25;
/** How fast the wave travels, in columns a second: the middle to an end in about two thirds of a second. */
const SPEED = 38;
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
