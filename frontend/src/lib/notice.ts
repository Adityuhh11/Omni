/**
 * A failure is told once and goes away by itself (docs/ERRORS.md). `notify` puts a note in the window; <Notices/> draws them.
 * A message that stays is for a state ("the download failed" while it is true), not for the answer to something just done.
 */

/** How long a message stays: long enough to read a sentence, short enough not to be in the way. */
export const NOTICE_MS = 7000;

const MOST_AT_ONCE = 3;

export interface Notice {
  id: number;
  message: string;
  /** Offers Open logs: for a failure whose message cannot say what to do. */
  log: boolean;
}

type Listener = (notices: Notice[]) => void;

let notices: Notice[] = [];
let next = 1;
const listeners = new Set<Listener>();

function emit() {
  for (const listener of listeners) listener(notices);
}

/** Shows a message for `ms` (a test passes a short one). The same message already showing is not shown twice. */
export function notify(message: string, options: { log?: boolean; ms?: number } = {}) {
  if (notices.some((n) => n.message === message)) return;
  const notice = { id: next++, message, log: options.log ?? false };
  notices = [...notices, notice].slice(-MOST_AT_ONCE);
  emit();
  setTimeout(() => dismiss(notice.id), options.ms ?? NOTICE_MS);
}

export function dismiss(id: number) {
  if (!notices.some((n) => n.id === id)) return;
  notices = notices.filter((n) => n.id !== id);
  emit();
}

/** Calls `listener` now and on every change; returns the way to stop. */
export function watch(listener: Listener): () => void {
  listeners.add(listener);
  listener(notices);
  return () => listeners.delete(listener);
}
