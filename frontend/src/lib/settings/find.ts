/** Finding a setting by typing: every setting's name, the page it is on and other words a person may look for it with. */

export type Found = { page: string; name: string };

// The names are the ones on the pages (find.test.ts checks that they are still there).
const SETTINGS: Record<string, readonly [name: string, words?: string][]> = {
  general: [
    ["Start when I sign in", "startup boot login autostart"],
    ["Browser", "chrome firefox edge web"],
    ["Search address", "engine google duckduckgo url"],
    ["Show app shortcuts beside the bar", "quick open tiles"],
    ["Suggest apps from how I use Omni", "quick open recommendations"],
    ["Forget my usage history", "privacy clear ranking"],
  ],
  look: [
    ["Style", "design matrix classic eclipse loud appearance dots"],
    ["Theme", "dark light mode colour color black cream yellow sand glass"],
    ["Accent", "colour color highlight"],
    ["Metal ring", "border edge animation"],
    ["Bar edge", "border glass"],
    ["Liquid light", "glow glass animation"],
    ["Lift the selected result", "highlight arrow keys"],
  ],
  quicklinks: [["Quicklinks", "trigger url web search shortcut bang"]],
  snippets: [["Snippets", "text paste template keyword"]],
  hotkeys: [
    ["Search bar", "hotkey shortcut keyboard open alt space"],
    ["Clipboard history", "hotkey shortcut keyboard"],
    ["Omni AI", "hotkey shortcut keyboard chat"],
    ["Notes", "hotkey shortcut keyboard"],
    ["Open an app, run a script or a command from anywhere", "hotkey shortcut keyboard global"],
  ],
  clipboard: [
    ["Remember what I copy", "clipboard history paste"],
    ["Programs to leave out", "clipboard ignore password privacy exclude"],
  ],
  timer: [
    ["Block distractions while I focus", "blocker"],
    ["Sites", "block website youtube"],
    ["Apps", "block program discord"],
    ["Pomodoro", "short long break rounds minutes length"],
    ["Start the next period by itself", "auto automatic pomodoro"],
    ["Quick timers", "countdown preset minutes"],
  ],
  calendar: [
    ["Calendars", "events subscribed"],
    ["Omni's calendar", "export ics own events"],
    ["Add a calendar", "google outlook icloud ics subscribe"],
  ],
  search: [
    ["Folders", "files index add documents"],
    ["Include files in the default search", "bar results"],
    ["Group files by type", "results sort"],
    ["How hard it works", "indexing speed pace cpu gpu"],
    ["Start the search engine", "memory startup load"],
    ["Wait for power", "battery indexing laptop"],
    ["Map of your index", "3d dots visual"],
    ["Remove everything", "delete uninstall index storage"],
    ["Delete the downloaded files", "storage disk models space"],
  ],
  "omni-ai": [
    ["Another model", "openai api key custom server lm studio ollama address"],
    ["Load the model", "memory startup vram"],
    ["Unload it after", "memory vram idle"],
    ["Context", "tokens memory length"],
    ["Think before answering", "reasoning"],
    ["Keep the chat above other windows", "on top pin"],
    ["Tools", "files notes web calendar permissions"],
    ["Your scripts", "automation folder"],
    ["Keep my chats", "history privacy"],
    ["Delete chats not opened for", "history clean days"],
    ["Remove the model", "delete uninstall storage disk"],
  ],
  dictation: [
    ["Speech model", "voice parakeet whisper transcribe download"],
    ["Key", "hotkey dictate push talk voice"],
    ["Run the model on", "gpu cpu graphics processor"],
    ["Unload it after", "memory vram idle voice"],
    ["Keep what I dictate", "history voice privacy"],
    ["Transcription for other programs", "api openai server voice"],
  ],
  "ai-apps": [
    ["Let AI apps on this computer reach Omni", "mcp server claude cursor"],
    ["What they may read", "mcp permissions privacy"],
    ["Connect an app", "mcp claude desktop cursor"],
  ],
  about: [
    ["Check once a day", "update version"],
    ["Get beta versions", "update prerelease"],
    ["Setup guide", "help tour onboarding welcome"],
    ["Diagnostics", "help bug report"],
    ["Log", "files debug error"],
  ],
};

export const ALL: readonly (Found & { words: string })[] = Object.entries(SETTINGS).flatMap(([page, settings]) =>
  settings.map(([name, words = ""]) => ({ page, name, words })),
);

/** The settings every typed word is found in, those whose name has the words first. `pages` are the pages' names, which count as well. */
export function find(typed: string, pages: Record<string, string> = {}): Found[] {
  const wanted = typed.toLowerCase().split(/\s+/).filter(Boolean);
  if (wanted.length === 0) return [];
  // A word counts from its start: "ring" finds the metal ring and not everything that ends so.
  const starts = (text: string, word: string) => (" " + text.toLowerCase()).includes(" " + word);
  return ALL.map((s) => {
    const all = `${s.name} ${s.words} ${pages[s.page] ?? s.page}`;
    const score = wanted.every((w) => starts(s.name, w)) ? 2 : wanted.every((w) => starts(all, w)) ? 1 : 0;
    return { ...s, score };
  })
    .filter((s) => s.score > 0)
    .sort((a, b) => b.score - a.score)
    .map(({ page, name }) => ({ page, name }));
}
