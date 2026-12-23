import assert from "node:assert/strict";
import { test } from "node:test";
import { COLS, dotsOf, ROWS } from "./dots.ts";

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
