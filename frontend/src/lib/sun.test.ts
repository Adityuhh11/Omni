import assert from "node:assert/strict";
import { test } from "node:test";
import { sunAt } from "./sun.ts";

const at = (h: number, m = 0) => sunAt(new Date(2026, 11, 24, h, m));

test("the sun crosses the window's edge by day and comes back by night", () => {
  assert.equal(at(6), 18);
  assert.equal(at(12), 50);
  assert.equal(at(18), 82);
  assert.equal(at(0), 50);
  assert.ok(at(9) < at(15) && at(20) > at(3));
  assert.ok(Math.abs(at(5, 59) - at(6, 1)) <= 1, "without a jump");
});
