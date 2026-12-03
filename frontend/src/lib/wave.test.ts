import assert from "node:assert/strict";
import { test } from "node:test";
import { HALF, Wave } from "./wave.ts";

const run = (w: Wave, from: number, to: number) => {
  for (let t = from; t <= to; t += 16) w.step(t);
};

test("a wave that has heard nothing is a flat line", () => {
  const w = new Wave();
  run(w, 0, 500);
  for (let k = 0; k < HALF; k++) assert.equal(w.at(k), 0);
  assert.ok(w.flat);
});

test("a voice rises in the middle and is then sent out toward both ends, getting smaller", () => {
  const w = new Wave();
  w.hear(1);
  run(w, 0, 300);
  assert.ok(w.at(0) > 0.9, "loud in the middle while the voice is loud");
  assert.ok(w.at(10) > 0 && w.at(10) < w.at(0), "smaller farther out");
  assert.ok(w.at(HALF - 1) < w.at(10), "dying out at the end");
});

test("when the voice stops the middle goes flat and the wave goes on out, then dies", () => {
  const w = new Wave();
  w.hear(1);
  run(w, 0, 300);
  w.hear(0);
  run(w, 316, 900);
  assert.ok(w.at(0) < 0.05, "the middle is flat");
  assert.ok(w.at(8) > w.at(0), "what was said is farther out");
  run(w, 916, 2500);
  assert.ok(w.flat);
});
