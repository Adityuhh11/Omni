/** The dictation pill's dot matrix: how lit each dot is, 0 to 1. The motion of the voice itself is `wave.ts`'s. */

/** Rows of dots; the middle one is the resting line. */
export const ROWS = 7;
const MID = (ROWS - 1) / 2;
/** How lit the resting line is while listening, so a silent microphone still shows it is on. */
const REST = 0.55;

/** A dot `row` of a column whose voice stands at `lift` (0 to 1): the column lights from the middle row outward. */
export function voiceDot(lift: number, row: number): number {
  const reach = lift * (MID + 0.5) + REST;
  return Math.max(0, Math.min(1, reach - Math.abs(row - MID)));
}

/** Writing it down: a band of light `width` columns wide that sweeps from end to end and back, slowing at each end. */
export function sweepDot(col: number, cols: number, now: number, width = 3.2): number {
  const at = ((cols - 1) / 2) * (1 + Math.sin(now / 520));
  return Math.exp(-(((col - at) / width) ** 2));
}

/** Columns farther from the middle are dimmer, so the box's ends fade out. `half` is the columns on one side. */
export function edgeFade(k: number, half: number): number {
  return Math.max(0.22, 1 - (k / (half + 1)) ** 2) ** 0.7;
}
