/** The dots at the end of the search bar: every key sends a ring of light out from where the text ends. */

/** How long a ring lives, and how fast and how thick it is. */
export const LIFE_MS = 900;
const SPEED = 0.62; // pixels a millisecond
const BAND = 20;

/** How lit a dot is, 0 to 1, `distance` pixels from where the ring started `age` milliseconds ago. */
export function ring(distance: number, age: number): number {
  if (age < 0 || age > LIFE_MS) return 0;
  return Math.exp(-(((distance - age * SPEED) / BAND) ** 2)) * (1 - age / LIFE_MS);
}

/** How present a dot is, 0 to 1, `x` pixels past the end of the text: none beside the words, so nothing is ever read through dots. */
export const clear = (x: number): number => Math.max(0, Math.min(1, (x - 26) / 90));
