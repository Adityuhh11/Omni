import assert from "node:assert/strict";
import { test } from "node:test";
import { after, before, stepsFor } from "./flow.ts";

test("file search adds the folders screen", () => {
  assert.deepEqual(stepsFor(true), ["welcome", "hotkey", "look", "models", "features", "files", "done"]);
  assert.deepEqual(stepsFor(false), ["welcome", "hotkey", "look", "models", "features", "done"]);
});

test("walking forward and back stays inside the screens", () => {
  assert.equal(after("look", true), "models");
  assert.equal(after("models", false), "features");
  assert.equal(after("features", true), "files");
  assert.equal(after("features", false), "done");
  assert.equal(after("done", true), "done");
  assert.equal(before("done", false), "features");
  assert.equal(before("done", true), "files");
  assert.equal(before("welcome", true), "welcome");
});

test("the folders screen left behind when file search goes off moves on, not back to the start", () => {
  // an install that fails or is cancelled while the folders screen shows turns `files` off under it
  assert.equal(after("files", false), "done");
  assert.equal(before("files", false), "features");
});
