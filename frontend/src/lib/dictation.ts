// Words for dictation's pages: where something was dictated, and how often a speech model gets a word wrong.

/** The program a dictation went to, as people name it: "zen.exe" is Zen, "WindowsTerminal.exe" is WindowsTerminal. */
export function programLabel(app: string): string {
  const name = app.replace(/\.exe$/i, "");
  return name ? name[0].toUpperCase() + name.slice(1) : "Unknown program";
}

/** A model's published accuracy in plain words: "About 1 in 63 words wrong". */
export function wordsWrong(wordsPerError: number): string {
  return wordsPerError > 0 ? `About 1 in ${wordsPerError} words wrong` : "";
}

/** How long someone spoke, from Go's nanoseconds: "4 s", "1 min 12 s". */
export function spokenFor(ns: number): string {
  const s = Math.max(1, Math.round(ns / 1e9));
  return s < 60 ? `${s} s` : `${Math.floor(s / 60)} min ${s % 60} s`;
}

/** The words in a dictation, for the history's total. */
export function wordCount(text: string): number {
  return text.split(/\s+/).filter(Boolean).length;
}
