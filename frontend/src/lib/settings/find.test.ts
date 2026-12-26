import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { ALL, find } from "./find.ts";

// Which files each page of Settings is made of.
const FILES: Record<string, string[]> = {
  general: ["General"],
  look: ["Look", "LookPicker"],
  quicklinks: ["Quicklinks"],
  snippets: ["Snippets"],
  hotkeys: ["Hotkeys"],
  clipboard: ["Clipboard"],
  timer: ["TimerSettings"],
  calendar: ["CalendarSettings"],
  search: ["FileSearch"],
  "omni-ai": ["OmniAI"],
  dictation: ["Dictation"],
  "ai-apps": ["AIApps"],
  about: ["About"],
};

test("every setting that can be found is still on its page, under that name", () => {
  for (const { page, name } of ALL) {
    const source = FILES[page].map((f) => readFileSync(new URL(`./${f}.svelte`, import.meta.url), "utf8")).join("\n");
    assert.ok(source.includes(`>${name}<`) || source.includes(`<DotText text="${name}" />`), `${page}: “${name}”`);
  }
});

test("a setting is found by its name, by other words for it, and by its page", () => {
  assert.deepEqual(find("theme")[0], { page: "look", name: "Theme" });
  assert.deepEqual(find("dark mode")[0], { page: "look", name: "Theme" });
  assert.equal(find("ring")[0].name, "Metal ring");
  assert.ok(find("vram").some((f) => f.page === "dictation"));
  assert.ok(find("dictation", { dictation: "Dictation" }).length >= 5, "a page's name finds what is on it");
  assert.equal(find("KEY")[0].name, "Key", "the name itself comes before a word that only describes");
});

test("nothing typed and nonsense find nothing", () => {
  assert.deepEqual(find("  "), []);
  assert.deepEqual(find("zzzz"), []);
});
