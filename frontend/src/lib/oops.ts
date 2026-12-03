/**
 * The safety net for every window: a script error nobody expected shows a short message in the window for a few seconds instead of
 * leaving it blank or stuck. The person is told that something went wrong; the error, with the window it came from, goes to the log
 * behind a code a developer can search for (docs/ERRORS.md).
 */
import { Service as Status } from "../../bindings/omni/internal/status";
import { notify } from "./notice";

/** What went wrong as text: an error's stack when it has one. */
function describe(error: unknown): string {
  if (error instanceof Error) return error.stack ?? error.message;
  return String(error);
}

/** Which window this page is: "settings", "chat", ... and "search" for the search bar. */
function windowName(): string {
  return location.hash.replace(/^#/, "").split(/[/?]/)[0] || "search";
}

const MESSAGE = "Something went wrong. Try again.";

let place: ((message: string) => void) | null = null;

/**
 * A page whose window is more than its card (the search bar's is taller, for the shadow and for the results to grow into) says
 * where the message goes: a note pinned to the window's bottom would float in the clear space under the card.
 */
export function showUnexpectedIn(show: (message: string) => void) {
  place = show;
}

export function catchUnexpected() {
  const show = (error: unknown) => {
    // A browser notice, not a failure: layout settled over two frames instead of one.
    if (typeof error === "string" && error.startsWith("ResizeObserver loop")) return;
    console.error(error);
    Status.PageError(`[page.unexpected] ${windowName()}: ${describe(error)}`).catch(() => {});
    if (place) return place(MESSAGE);
    notify(MESSAGE, { log: true }); // nothing in it says what to do; the log does
  };

  window.addEventListener("error", (e) => show(e.error ?? e.message));
  window.addEventListener("unhandledrejection", (e) => show(e.reason));
  watchStalls();
}

/** The page's own thread busy this long is a freeze someone feels; the log is the only place that can say when it happened. */
const STALL_MS = 200;

function watchStalls() {
  if (!PerformanceObserver.supportedEntryTypes?.includes("longtask")) return; // WebKit (the Mac) has no long tasks
  new PerformanceObserver((list) => {
    for (const task of list.getEntries()) {
      if (task.duration < STALL_MS) continue;
      Status.PageError(`[page.stall] ${windowName()}: ${Math.round(task.duration)} ms`).catch(() => {});
    }
  }).observe({ type: "longtask" });
}
