import assert from "node:assert/strict";
import { test } from "node:test";
import { turn, type } from "./timerset.ts";

test("a place turns by itself and goes round at its end", () => {
  assert.equal(turn(25 * 60, 60, 1), 26 * 60);
  assert.equal(turn(25 * 60 + 30, 60, -1), 24 * 60 + 30);
  assert.equal(turn(99 * 60 + 5, 60, 1), 5);
  assert.equal(turn(0, 60, -1), 99 * 60);
  assert.equal(turn(10 * 60 + 59, 1, 1), 10 * 60, "seconds never carry into the minutes");
  assert.equal(turn(10 * 60, 1, -5), 10 * 60 + 55);
});

test("typed digits move left, and seconds stay under a minute", () => {
  assert.equal(type(type(0, 60, 4), 60, 5), 45 * 60);
  assert.equal(type(45 * 60, 60, 1), 51 * 60);
  assert.equal(type(type(0, 1, 3), 1, 0), 30);
  assert.equal(type(7, 1, 5), 5, "75 seconds is not a place's number: the new digit starts again");
});
