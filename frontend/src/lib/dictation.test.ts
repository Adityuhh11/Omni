import { test } from "node:test";
import assert from "node:assert/strict";
import { programLabel, wordsWrong } from "./dictation.ts";

test("a program is named without .exe and with a capital", () => {
  assert.equal(programLabel("zen.exe"), "Zen");
  assert.equal(programLabel("WhatsApp.EXE"), "WhatsApp");
  assert.equal(programLabel("Discord"), "Discord"); // a Mac app's name is already right
  assert.equal(programLabel(""), "Unknown program");
});

test("accuracy reads as one word in so many", () => {
  assert.equal(wordsWrong(63), "About 1 in 63 words wrong");
  assert.equal(wordsWrong(0), "");
});
