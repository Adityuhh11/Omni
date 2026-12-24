/** Moves `from` towards `to` as `ms` pass, two thirds of the way in `tau` ms: the same path however often it is asked, so a missed frame
 *  shows as nothing. */
export function toward(from: number, to: number, ms: number, tau: number): number {
  return to + (from - to) * Math.exp(-ms / tau);
}

/** A voice as light: quick to rise, slow to fall, and with no corner in between, since it follows a value that itself follows the
 *  loudness. The microphone is heard 20 times a second (levelEvery in cmd/omni/dictation.go); this is what is seen in between. */
export class Glow {
  private lead = 0;
  value = 0;

  step(target: number, ms: number): number {
    const rising = target > this.lead;
    this.lead = toward(this.lead, target, ms, rising ? 110 : 340);
    this.value = toward(this.value, this.lead, ms, 100);
    return this.value;
  }
}
