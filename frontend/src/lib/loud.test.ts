import assert from "node:assert/strict";
import { test } from "node:test";
import { fit, heft, type } from "./loud.ts";

test("a word is as heavy as it was loud, against the words before it", () => {
  assert.equal(heft(0.3, []), 0.5);
  const usual = [0.1, 0.1, 0.12, 0.09];
  assert.ok(heft(0.2, usual) > 0.95 && heft(0.05, usual) < 0.1);
  assert.ok(Math.abs(heft(0.1, usual) - 0.5) < 0.01);
  assert.equal(heft(0.02, [0.01]).toFixed(3), heft(0.4, [0.2]).toFixed(3), "a quiet microphone looks the same");
  assert.equal(heft(0, usual), 0.5, "a word without sound of its own is an ordinary one");
  assert.match(type(1), /font-weight:900;font-stretch:140%;font-size:33px/);
});

test("a line fills its room by size first and by width then", () => {
  assert.deepEqual(fit(300, 60, 1000, 1500), { size: 30, stretch: 100 });
  assert.deepEqual(fit(300, 60, 400, 600), { size: 60, stretch: 125 });
  assert.deepEqual(fit(300, 60, 100, 150), { size: 60, stretch: 150 });
  assert.deepEqual(fit(0, 60, 100, 150), { size: 60, stretch: 100 });
});
