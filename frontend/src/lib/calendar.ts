/** The week view's arithmetic: which days a week has, which part of an event falls on a day, and how events that overlap share
 *  the width of the day. The page only draws what these return. */

export type Span = { id: string; start: Date; end: Date; allDay: boolean };

/** A placed event: its part of the day in minutes from midnight, and its lane of lanes (side by side when they overlap). */
export type Placed<T> = { event: T; from: number; to: number; lane: number; lanes: number };

const DAY = 24 * 60;

/** Midnight at the start of the Monday of the week that holds day. ponytail: weeks start on Monday everywhere. */
export function weekStart(day: Date): Date {
  const d = new Date(day.getFullYear(), day.getMonth(), day.getDate());
  d.setDate(d.getDate() - ((d.getDay() + 6) % 7));
  return d;
}

/** The seven midnights of the week that starts at start. */
export function weekDays(start: Date): Date[] {
  return Array.from({ length: 7 }, (_, i) => new Date(start.getFullYear(), start.getMonth(), start.getDate() + i));
}

export function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

/** Whether an all-day event (or one that spans whole days) is on day. */
export function covers(e: Span, day: Date): boolean {
  const next = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 1);
  return e.start < next && e.end > day;
}

/** The timed events of a day, each cut to the day (one that runs past midnight shows on both days) and given a lane. Events that
 *  overlap, directly or through others, share the day's width equally; a short event still gets a usable height (minMinutes). */
export function placeDay<T extends Span>(events: T[], day: Date, minMinutes = 20): Placed<T>[] {
  // Positions are the time the clock shows, not time elapsed since midnight: on the days the clocks change a day is 23 or 25
  // hours long, and an event at 15:00 still belongs at the 15:00 line.
  const next = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 1);
  const clock = (d: Date) => d.getHours() * 60 + d.getMinutes() + d.getSeconds() / 60;
  const parts = events
    .filter((e) => !e.allDay && e.start < next && (e.end > day || (e.end.getTime() === e.start.getTime() && e.start >= day)))
    .map((e) => ({ event: e, from: e.start < day ? 0 : clock(e.start), to: e.end >= next ? DAY : clock(e.end) }))
    .map((p) => ({ ...p, to: Math.max(p.to, p.from + minMinutes) }))
    .sort((a, b) => a.from - b.from || b.to - a.to || a.event.id.localeCompare(b.event.id));

  const placed: Placed<T>[] = [];
  let cluster: Placed<T>[] = [];
  let laneEnds: number[] = [];
  let clusterEnd = -1;
  const close = () => {
    for (const p of cluster) p.lanes = laneEnds.length;
    cluster = [];
    laneEnds = [];
  };
  for (const p of parts) {
    if (p.from >= clusterEnd) close();
    let lane = laneEnds.findIndex((end) => end <= p.from);
    if (lane < 0) lane = laneEnds.push(0) - 1;
    laneEnds[lane] = p.to;
    const item = { ...p, lane, lanes: 1 };
    cluster.push(item);
    placed.push(item);
    clusterEnd = Math.max(clusterEnd, p.to);
  }
  close();
  return placed;
}

/** The colour of the nth calendar: muted metals, the same family as the ring, so the plate stays black and chrome. */
export const CALENDAR_COLORS = ["#8fb8d8", "#c98a5e", "#6fbf95", "#a690d8", "#d88fa6", "#cdb06a"];

export const colorOf = (n: number) => CALENDAR_COLORS[((n % CALENDAR_COLORS.length) + CALENDAR_COLORS.length) % CALENDAR_COLORS.length];

/** The service a meeting link is on, for the Join button: "Zoom", "Google Meet", "Teams", "Webex". */
export function meetingName(link: string): string {
  const host = link.match(/^https:\/\/([^/]+)/)?.[1] ?? "";
  if (host.endsWith("zoom.us")) return "Zoom";
  if (host === "meet.google.com") return "Google Meet";
  if (host.startsWith("teams.")) return "Teams";
  if (host.endsWith("webex.com")) return "Webex";
  return "the meeting";
}

const entities: Record<string, string> = { amp: "&", lt: "<", gt: ">", quot: '"', "#39": "'", apos: "'", nbsp: " " };

/**
 * An event's notes as markdown. Google and Outlook write them as HTML (line breaks, links, bold); that becomes the markdown
 * it means and every other tag is dropped, so the page's markdown renderer, which escapes everything, can show it.
 */
export function notesMarkdown(notes: string): string {
  if (!/<\/?[a-z][^>]*>/i.test(notes)) return notes;
  return notes
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/(p|div|h\d|ul|ol)>/gi, "\n\n")
    .replace(/<li[^>]*>/gi, "\n- ")
    .replace(/<a\s[^>]*href="(https?:[^"]*)"[^>]*>([\s\S]*?)<\/a>/gi, (_, href, text) => {
      const words = text.replace(/<[^>]*>/g, "").trim();
      return !words || words === href ? href : `[${words}](${href})`;
    })
    .replace(/<\/?(b|strong)>/gi, "**")
    .replace(/<\/?(i|em)>/gi, "_")
    .replace(/<[^>]*>/g, "")
    .replace(/&(amp|lt|gt|quot|#39|apos|nbsp);/g, (_, name) => entities[name])
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

const pad = (n: number) => String(n).padStart(2, "0");

/** A day as an `<input type="date">` holds it ("2026-12-03"), in local time. */
export const dateValue = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** A time of day as an `<input type="time">` holds it ("09:30"). */
export const timeValue = (d: Date) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;

/** The moment a date input and a time input name together, in local time; an invalid date when either is empty. */
export function fromValues(date: string, time = "00:00"): Date {
  const [y, m, d] = date.split("-").map(Number);
  const [h, min] = time.split(":").map(Number);
  return date && time ? new Date(y, m - 1, d, h, min) : new Date(NaN);
}

/** An event's fields as the editor shows them. An all-day event's end is its last day, not the midnight after it. */
export type Fields = { title: string; location: string; notes: string; allDay: boolean; startDate: string; startTime: string; endDate: string; endTime: string };

export function fieldsOf(e: { title: string; location: string; notes: string; start: Date; end: Date; allDay: boolean }): Fields {
  const last = e.allDay ? new Date(e.end.getTime() - 1) : e.end;
  return { title: e.title, location: e.location, notes: e.notes, allDay: e.allDay, startDate: dateValue(e.start), startTime: timeValue(e.start), endDate: dateValue(last), endTime: timeValue(e.end) };
}

/** The start and end the fields name, or the reason they name none. */
export function spanOf(f: Fields): { start: Date; end: Date } | string {
  const start = fromValues(f.startDate, f.allDay ? "00:00" : f.startTime);
  let end = fromValues(f.endDate, f.allDay ? "00:00" : f.endTime);
  if (isNaN(start.getTime()) || isNaN(end.getTime())) return "Choose when it starts and ends";
  if (f.allDay) end = new Date(end.getFullYear(), end.getMonth(), end.getDate() + 1);
  return end > start ? { start, end } : "It must end after it starts";
}

/** The fields after the start moved, the end moved with it, so the event keeps its length. */
export function moveStart(f: Fields, startDate: string, startTime: string): Fields {
  const before = spanOf(f);
  const next = { ...f, startDate, startTime };
  const start = fromValues(startDate, f.allDay ? "00:00" : startTime);
  if (typeof before === "string" || isNaN(start.getTime())) return next;
  const end = new Date(start.getTime() + (before.end.getTime() - before.start.getTime()));
  return { ...next, ...(f.allDay ? { endDate: dateValue(new Date(end.getTime() - 1)) } : { endDate: dateValue(end), endTime: timeValue(end) }) };
}
