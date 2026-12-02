import { test } from "node:test";
import assert from "node:assert/strict";
import { colorOf, covers, fieldsOf, meetingName, moveStart, notesMarkdown, placeDay, spanOf, weekDays, weekStart, type Span } from "./calendar.ts";

const at = (d: number, h: number, m = 0) => new Date(2026, 10, d, h, m); // November 2026; the 2nd is a Monday
const ev = (id: string, start: Date, end: Date, allDay = false): Span => ({ id, start, end, allDay });

test("a week starts on its Monday, whatever day is asked", () => {
  for (const day of [at(2, 9), at(4, 23, 59), at(8, 0)]) assert.deepEqual(weekStart(day), at(2, 0));
  assert.deepEqual(weekStart(at(9, 0)), at(9, 0));
  const days = weekDays(at(30, 0)); // the week runs into December
  assert.equal(days.length, 7);
  assert.deepEqual(days[6], new Date(2026, 11, 6));
});

test("events that overlap share the width, the rest have it all", () => {
  const placed = placeDay(
    [
      ev("a", at(3, 9), at(3, 10)),
      ev("b", at(3, 9, 30), at(3, 11)),
      ev("c", at(3, 10), at(3, 10, 30)), // fits in a's lane once a is over: still in the cluster of three
      ev("d", at(3, 13), at(3, 14)),
      ev("all", at(3, 0), at(4, 0), true),
    ],
    at(3, 0),
  );
  const by = Object.fromEntries(placed.map((p) => [p.event.id, `${p.lane}/${p.lanes} ${p.from}-${p.to}`]));
  assert.deepEqual(by, { a: "0/2 540-600", b: "1/2 570-660", c: "0/2 600-630", d: "0/1 780-840" });
});

test("a night event shows on both days, cut at midnight, and a short one keeps a usable height", () => {
  const night = ev("n", at(3, 22), at(4, 2));
  assert.deepEqual(placeDay([night], at(3, 0)).map((p) => [p.from, p.to]), [[1320, 1440]]);
  assert.deepEqual(placeDay([night], at(4, 0)).map((p) => [p.from, p.to]), [[0, 120]]);
  assert.deepEqual(placeDay([ev("s", at(3, 9), at(3, 9, 5))], at(3, 0)).map((p) => p.to - p.from), [20]);
  assert.equal(placeDay([night], at(5, 0)).length, 0);
});

test("all-day events cover each day they span", () => {
  const trip = ev("t", at(4, 0), at(7, 0), true);
  assert.deepEqual(weekDays(at(2, 0)).map((d) => covers(trip, d)), [false, false, true, true, true, false, false]);
});

test("calendar colours cycle", () => {
  assert.equal(colorOf(0), colorOf(6));
  assert.notEqual(colorOf(0), colorOf(1));
});

test("a meeting link names its service", () => {
  assert.equal(meetingName("https://us02web.zoom.us/j/123"), "Zoom");
  assert.equal(meetingName("https://meet.google.com/abc-defg-hij"), "Google Meet");
  assert.equal(meetingName("https://teams.microsoft.com/l/meetup-join/x"), "Teams");
  assert.equal(meetingName("https://acme.webex.com/meet/x"), "Webex");
  assert.equal(meetingName("https://example.com/zoom.us"), "the meeting");
});

test("notes written as HTML become markdown, plain notes stay as they are", () => {
  assert.equal(notesMarkdown("Agenda:\n- one\n2 < 3"), "Agenda:\n- one\n2 < 3");
  assert.equal(
    notesMarkdown('<b>Agenda</b><br>Read <a href="https://a.com/x?y=1&amp;z=2">the doc</a> &amp; <a href="https://b.com">https://b.com</a><ul><li>one</li><li>two</li></ul><script>x</script>'),
    "**Agenda**\nRead [the doc](https://a.com/x?y=1&z=2) & https://b.com\n- one\n- two\n\nx",
  );
});

test("the editor's fields name the event they came from, an all-day event by its last day", () => {
  const timed = fieldsOf({ title: "Call", location: "", notes: "", start: at(3, 9, 30), end: at(3, 10, 15), allDay: false });
  assert.deepEqual([timed.startDate, timed.startTime, timed.endDate, timed.endTime], ["2026-11-03", "09:30", "2026-11-03", "10:15"]);
  assert.deepEqual(spanOf(timed), { start: at(3, 9, 30), end: at(3, 10, 15) });
  const trip = fieldsOf({ title: "Trip", location: "", notes: "", start: at(5, 0), end: at(8, 0), allDay: true });
  assert.equal(trip.endDate, "2026-11-07");
  assert.deepEqual(spanOf(trip), { start: at(5, 0), end: at(8, 0) });
});

test("an event that ends before it starts, or has no day, is refused", () => {
  const f = fieldsOf({ title: "x", location: "", notes: "", start: at(3, 9), end: at(3, 10), allDay: false });
  assert.equal(typeof spanOf({ ...f, endTime: "08:00" }), "string");
  assert.equal(typeof spanOf({ ...f, startDate: "" }), "string");
  assert.deepEqual(spanOf({ ...f, allDay: true }), { start: at(3, 0), end: at(4, 0) }, "one all-day day is a whole day");
});

test("moving the start keeps the event's length", () => {
  const f = fieldsOf({ title: "x", location: "", notes: "", start: at(3, 23), end: at(4, 0, 30), allDay: false });
  const moved = moveStart(f, "2026-11-10", "08:00");
  assert.deepEqual(spanOf(moved), { start: at(10, 8), end: at(10, 9, 30) });
  const trip = fieldsOf({ title: "Trip", location: "", notes: "", start: at(5, 0), end: at(8, 0), allDay: true });
  assert.equal(moveStart(trip, "2026-11-20", trip.startTime).endDate, "2026-11-22");
});
