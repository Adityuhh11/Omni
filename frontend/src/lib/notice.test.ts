import assert from "node:assert/strict";
import { test } from "node:test";
import { dismiss, notify, watch, type Notice } from "./notice.ts";

function track() {
  let now: Notice[] = [];
  const stop = watch((list) => (now = list));
  return { messages: () => now.map((n) => n.message), first: () => now[0], stop };
}

const later = (ms: number) => new Promise((done) => setTimeout(done, ms));

test("a message goes away by itself", async () => {
  const seen = track();
  notify("gone soon", { ms: 10 });
  assert.deepEqual(seen.messages(), ["gone soon"]);
  await later(40);
  assert.deepEqual(seen.messages(), []);
  seen.stop();
});

test("the same message is not shown twice, and only the latest few are kept", async () => {
  const seen = track();
  notify("one", { ms: 20 });
  notify("one", { ms: 20 });
  notify("two", { ms: 20 });
  notify("three", { ms: 20 });
  notify("four", { ms: 20 });
  assert.deepEqual(seen.messages(), ["two", "three", "four"]);
  await later(40); // the next test starts from an empty window
  seen.stop();
});

test("a message can be sent away early, and offers the log only when it says so", async () => {
  const seen = track();
  notify("check", { log: true, ms: 20 });
  assert.equal(seen.first().log, true);
  dismiss(seen.first().id);
  assert.equal(seen.first(), undefined);
  await later(40); // the timer of a message already gone does nothing
  assert.deepEqual(seen.messages(), []);
  seen.stop();
});
