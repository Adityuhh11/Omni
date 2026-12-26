import "./theme.css";
import "./styles/matrix.css";
import "./styles/eclipse.css";
import "./styles/loud.css";
import { mount } from "svelte";
import App from "./App.svelte";
import Notices from "./lib/Notices.svelte";
import { catchUnexpected } from "./lib/oops";
import { followLook } from "./lib/theme";

catchUnexpected();
followLook();

// Line icons are drawn with a stroke of a whole number of device pixels, the only width a screen draws sharply: at 125% a
// 1.6 px line is a blurred 2 px one. The resize event also fires when the window moves to a screen of another scale.
function setLineWidth() {
  const dpr = window.devicePixelRatio || 1;
  document.documentElement.style.setProperty("--line-width", `${Math.max(1, Math.round(1.6 * dpr)) / dpr}px`);
}
setLineWidth();
window.addEventListener("resize", setLineWidth);

const target = document.getElementById("app")!;
mount(Notices, { target: document.body }); // the notes of a failure (lib/notice.ts), in every window
if (location.hash.startsWith("#setup")) {
  import("./Setup.svelte").then(({ default: Setup }) => mount(Setup, { target }));
} else if (location.hash.startsWith("#notes-history")) {
  import("./NotesHistory.svelte").then(({ default: NotesHistory }) => mount(NotesHistory, { target }));
} else if (location.hash.startsWith("#notes")) {
  import("./Notes.svelte").then(({ default: Notes }) => mount(Notes, { target }));
} else if (location.hash.startsWith("#chat")) {
  import("./Chat.svelte").then(({ default: Chat }) => mount(Chat, { target }));
} else if (location.hash.startsWith("#calendar")) {
  import("./Calendar.svelte").then(({ default: Calendar }) => mount(Calendar, { target }));
} else if (location.hash.startsWith("#map")) {
  import("./IndexMap.svelte").then(({ default: IndexMap }) => mount(IndexMap, { target }));
} else if (location.hash.startsWith("#pill")) {
  import("./Pill.svelte").then(({ default: Pill }) => mount(Pill, { target }));
} else if (location.hash.startsWith("#dictation-history")) {
  import("./DictationHistory.svelte").then(({ default: DictationHistory }) => mount(DictationHistory, { target }));
} else if (location.hash.startsWith("#timer-set")) {
  import("./TimerSet.svelte").then(({ default: TimerSet }) => mount(TimerSet, { target }));
} else if (location.hash.startsWith("#timer")) {
  import("./Timer.svelte").then(({ default: Timer }) => mount(Timer, { target }));
} else if (location.hash.startsWith("#settings")) {
  // Its own chunk: the search bar's page never loads or runs the settings code.
  import("./Settings.svelte").then(({ default: Settings }) => mount(Settings, { target }));
} else {
  mount(App, { target });
}
