import assert from "node:assert/strict";
import { test } from "node:test";
import { COLS, dotsOf, lineOf, ROWS } from "./dots.ts";

test("every character the timer shows is drawn, and can be told from the others", () => {
  const seen = new Set<string>();
  for (const char of "0123456789DONE") {
    const dots = dotsOf(char);
    assert.equal(dots.length, COLS * ROWS, char);
    assert.ok(dots.filter((d) => d.lit).length >= 7, `${char} is drawn`);
    seen.add(dots.map((d) => (d.lit ? "1" : "0")).join(""));
  }
  assert.equal(seen.size, 13, "only 0 and O look the same");
});

test("a character without a drawing is an empty matrix", () => {
  assert.ok(dotsOf("?").every((d) => !d.lit));
});

test("a line of dots is as wide as its letters, and unknown letters are left to ordinary type", () => {
  assert.equal(lineOf("I")?.width, 3, "a narrow letter is set narrow");
  assert.equal(lineOf("AI")?.width, 5 + 1 + 3);
  assert.equal(lineOf("a i")?.width, 5 + 1 + 3 + 3, "small letters are drawn as capitals");
  assert.equal(lineOf("AI")?.path.match(/M/g)?.length, dotsOf("A").concat(dotsOf("I")).filter((d) => d.lit).length);
  assert.equal(lineOf("Décembre"), null);
  assert.equal(lineOf(""), null);
});
