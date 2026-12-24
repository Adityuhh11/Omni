import assert from "node:assert/strict";
import { test } from "node:test";
import { Glow, toward } from "./ease.ts";

test("easing takes the same path at 60 frames a second as at 144", () => {
  const run = (hz: number) => {
    let x = 0;
    for (let i = 0; i < hz; i++) x = toward(x, 1, 1000 / hz, 300);
    return x;
  };
  assert.ok(Math.abs(run(60) - run(144)) < 1e-9);
});

test("a voice heard 20 times a second moves the light a little each frame, up and down", () => {
  const glow = new Glow();
  let before = 0;
  let largest = 0;
  let highest = 0;
  for (let ms = 0; ms < 3000; ms += 16) {
    const heard = ms > 1500 ? 0 : [0.9, 0.2, 0.7, 0.4][Math.floor(ms / 50) % 4];
    const now = glow.step(heard, 16);
    largest = Math.max(largest, Math.abs(now - before));
    highest = Math.max(highest, now);
    before = now;
  }
  assert.ok(highest > 0.5, `rises with the voice: ${highest}`);
  assert.ok(largest < 0.06, `no leap between two frames: ${largest}`);
  assert.ok(before < 0.05, `falls in silence: ${before}`);
});
