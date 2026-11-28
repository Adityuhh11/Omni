import { test } from "node:test";
import assert from "node:assert/strict";
import { programLabel, spokenFor, wordCount, wordsWrong } from "./dictation.ts";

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

test("speech length reads in seconds, then minutes", () => {
  assert.equal(spokenFor(4.4e9), "4 s");
  assert.equal(spokenFor(0.2e9), "1 s"); // a short word still took a second
  assert.equal(spokenFor(72e9), "1 min 12 s");
});

test("words are counted however they are spaced", () => {
  assert.equal(wordCount("  Hello   there,\nSam. "), 3);
  assert.equal(wordCount(""), 0);
});
