/** Setting a timer by hand: minutes and seconds turned, dragged or typed. */

/** What one place of the clock is worth in seconds. */
export type Unit = 60 | 1;

const size = (unit: Unit) => (unit === 60 ? 100 : 60); // minutes go to 99, seconds to 59
const place = (seconds: number, unit: Unit) => (unit === 60 ? Math.floor(seconds / 60) : seconds % 60);

/** The number one place shows. */
export const shown = place;

/** Turns one place by some steps; it goes round at its end and never touches the other place. */
export function turn(seconds: number, unit: Unit, by: number): number {
  const was = place(seconds, unit);
  const now = (((was + by) % size(unit)) + size(unit)) % size(unit);
  return seconds + (now - was) * unit;
}

/** Types a digit into one place, as a microwave takes them: the digits move left ("4" then "5" is 45). Seconds past 59 keep the new digit alone. */
export function type(seconds: number, unit: Unit, digit: number): number {
  const was = place(seconds, unit);
  const next = (was % 10) * 10 + digit;
  return seconds + ((next < size(unit) ? next : digit) - was) * unit;
}
