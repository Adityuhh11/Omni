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
