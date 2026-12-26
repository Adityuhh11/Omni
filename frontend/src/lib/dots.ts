/** The letters and digits of the Matrix style, as a 5 by 7 dot matrix. */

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
  A: "01110 10001 10001 11111 10001 10001 10001",
  B: "11110 10001 10001 11110 10001 10001 11110",
  C: "01110 10001 10000 10000 10000 10001 01110",
  D: "11100 10010 10001 10001 10001 10010 11100",
  E: "11111 10000 10000 11110 10000 10000 11111",
  F: "11111 10000 10000 11110 10000 10000 10000",
  G: "01110 10001 10000 10111 10001 10001 01111",
  H: "10001 10001 10001 11111 10001 10001 10001",
  I: "01110 00100 00100 00100 00100 00100 01110",
  J: "00111 00010 00010 00010 00010 10010 01100",
  K: "10001 10010 10100 11000 10100 10010 10001",
  L: "10000 10000 10000 10000 10000 10000 11111",
  M: "10001 11011 10101 10101 10001 10001 10001",
  N: "10001 11001 11001 10101 10011 10011 10001",
  O: "01110 10001 10001 10001 10001 10001 01110",
  P: "11110 10001 10001 11110 10000 10000 10000",
  Q: "01110 10001 10001 10001 10101 10010 01101",
  R: "11110 10001 10001 11110 10100 10010 10001",
  S: "01111 10000 10000 01110 00001 00001 11110",
  T: "11111 00100 00100 00100 00100 00100 00100",
  U: "10001 10001 10001 10001 10001 10001 01110",
  V: "10001 10001 10001 10001 10001 01010 00100",
  W: "10001 10001 10001 10101 10101 10101 01010",
  X: "10001 10001 01010 00100 01010 10001 10001",
  Y: "10001 10001 01010 00100 00100 00100 00100",
  Z: "11111 00001 00010 00100 01000 10000 11111",
  "&": "01100 10010 10100 01000 10101 10010 01101",
  ".": "00000 00000 00000 00000 00000 01100 01100",
  "-": "00000 00000 00000 11111 00000 00000 00000",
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

/** A line of text as one SVG path of dots (each a line of no length with round ends) and how many columns it takes, in capitals and
 *  with narrow letters set narrow. Null when a character has no drawing (a month in another alphabet): it is shown as ordinary text. */
export function lineOf(text: string): { path: string; width: number } | null {
  let path = "";
  let at = 0;
  for (const char of text.toUpperCase()) {
    if (char === " ") {
      at += 3;
      continue;
    }
    if (!GLYPHS[char]) return null;
    const lit = dotsOf(char).filter((d) => d.lit);
    const left = Math.min(...lit.map((d) => d.x));
    for (const d of lit) path += `M${at + d.x - left} ${d.y}h0`;
    at += Math.max(...lit.map((d) => d.x)) - left + 2;
  }
  return path ? { path, width: at - 1 } : null;
}
