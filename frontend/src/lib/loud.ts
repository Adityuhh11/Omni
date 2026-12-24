/** How heavy a word is shown, 0 to 1, for how loudly it was said. It is measured against the words before it, so a quiet speaker's loud words
 *  are as heavy as a loud speaker's: twice as loud as usual is as heavy as it gets, half as loud close to as light. */
export function heft(loud: number, before: number[]): number {
  const recent = before.slice(-12).filter((v) => v > 0).sort((a, b) => a - b);
  if (loud <= 0 || recent.length === 0) return 0.5;
  const usual = recent[Math.floor(recent.length / 2)];
  return Math.max(0.05, Math.min(1, 0.5 + 0.5 * Math.log2(loud / usual)));
}

/** The type of a word this heavy: thin, narrow and small for a whisper; black, wide and large for a shout. */
export function type(heft: number): string {
  return `font-weight:${Math.round(200 + 700 * heft)};font-stretch:${Math.round(65 + 75 * heft)}%;font-size:${Math.round(20 + 13 * heft)}px`;
}

/** The size and width that make a line fill `room` px: as large as `max` allows and then wider, up to one and a half times. `normal` and `wide`
 *  are how wide the line is at 100 px, at its normal width and at its widest. */
export function fit(room: number, max: number, normal: number, wide: number): { size: number; stretch: number } {
  if (normal <= 0 || room <= 0) return { size: max, stretch: 100 };
  const size = Math.min(max, (room / normal) * 100);
  const left = room - (normal * size) / 100;
  const more = ((wide - normal) * size) / 100;
  return { size, stretch: 100 + 50 * (more > 0 ? Math.min(1, Math.max(0, left / more)) : 0) };
}
