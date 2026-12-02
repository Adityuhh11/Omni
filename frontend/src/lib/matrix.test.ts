import assert from "node:assert/strict";
import { test } from "node:test";
import { edgeFade, lift, ROWS, sweepDot, voiceDot } from "./matrix.ts";

const mid = (ROWS - 1) / 2;

test("silence lights only the middle row, dimly", () => {
  assert.ok(voiceDot(0, mid) > 0.3 && voiceDot(0, mid) < 1);
  for (let r = 0; r < ROWS; r++) if (r !== mid) assert.equal(voiceDot(0, r), 0);
});

test("a loud voice lights the whole column, and a middling one only the middle of it", () => {
  for (let r = 0; r < ROWS; r++) assert.equal(voiceDot(1, r), 1);
  assert.equal(voiceDot(0.5, mid), 1);
  assert.equal(voiceDot(0.5, 0), 0);
});

test("the sweep is one band: bright where it is, dark at the far end", () => {
  const cols = 49;
  const now = 0; // sin(0) = 0: the band is in the middle
  assert.ok(sweepDot(24, cols, now) > 0.99);
  assert.ok(sweepDot(0, cols, now) < 0.01);
  assert.ok(sweepDot(48, cols, now) < 0.01);
});

test("the ends fade but never vanish", () => {
  assert.equal(edgeFade(0, 24), 1);
  assert.ok(edgeFade(24, 24) < edgeFade(12, 24));
  assert.ok(edgeFade(24, 24) > 0);
});

test("silence stays dark, typical speech fills about half the column and loud speech all of it", () => {
  assert.equal(lift(0.004 ** 2), 0);
  const typical = lift(0.18 ** 2);
  assert.ok(typical > 0.35 && typical < 0.6, `typical speech at ${typical}`);
  assert.ok(lift(0.375 ** 2) > 0.9, "loud speech nearly fills the column");
  assert.equal(lift(0.52 ** 2), 1);
});
