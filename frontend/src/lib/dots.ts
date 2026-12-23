/** The digits of the timer as a 5 by 7 dot matrix, and the word it ends on. */

export const COLS = 5;
export const ROWS = 7;

const GLYPHS: Record<string, string> = {
  "0": "01110 10001 10001 10001 10001 10001 01110", // no slash: with the clock's hinge across it, it read as an 8
  "1": "00100 01100 00100 00100 00100 00100 01110",
  "2": "01110 10001 00001 00010 00100 01000 11111",
  "3": "11111 00010 00100 00010 00001 10001 01110",
  "4": "00010 00110 01010 10010 11111 00010 00010",
  "5": "11111 10000 11110 00001 00001 10001 01110",
  "6": "00110 01000 10000 11110 10001 10001 01110",
  "7": "11111 00001 00010 00100 01000 01000 01000",
  "8": "01110 10001 10001 01110 10001 10001 01110",
  "9": "01110 10001 10001 01111 00001 00010 01100",
  D: "11100 10010 10001 10001 10001 10010 11100",
  O: "01110 10001 10001 10001 10001 10001 01110",
  N: "10001 11001 11001 10101 10011 10011 10001",
  E: "11111 10000 10000 11110 10000 10000 11111",
};

export type Dot = { x: number; y: number; lit: boolean };

/** Every dot of a character, lit or not, row by row; none lit for a character that has no drawing. */
export function dotsOf(char: string): Dot[] {
  const rows = (GLYPHS[char] ?? "").split(" ");
  return Array.from({ length: COLS * ROWS }, (_, i) => {
    const [x, y] = [i % COLS, Math.floor(i / COLS)];
    return { x, y, lit: rows[y]?.[x] === "1" };
  });
}
