import assert from "node:assert/strict";
import { test } from "node:test";
import { clear, LIFE_MS, ring } from "./ripple.ts";

test("a ring runs outward, fades and ends", () => {
  assert.ok(ring(0, 0) > 0.99);
  assert.ok(ring(62, 100) > ring(0, 100), "after 100 ms it has left the middle");
  assert.ok(ring(62, 100) > ring(310, 500), "and it is weaker farther out");
  assert.equal(ring(0, LIFE_MS + 1), 0);
});

test("no dot is drawn beside the words", () => {
  assert.equal(clear(-10), 0);
  assert.equal(clear(26), 0);
  assert.equal(clear(400), 1);
});
