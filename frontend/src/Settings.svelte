<script lang="ts">
  import { onMount, tick } from "svelte";
  import { Service as Settings } from "../bindings/omni/internal/settingsui";
  import type { View } from "../bindings/omni/internal/settingsui";
  import "./lib/settings/forms.css";
  import { Window } from "@wailsio/runtime";
  import Card from "./lib/Card.svelte";
  import Icon from "./lib/Icon.svelte";
  import RoundButton from "./lib/RoundButton.svelte";
  import About from "./lib/settings/About.svelte";
  import AIApps from "./lib/settings/AIApps.svelte";
  import CalendarSettings from "./lib/settings/CalendarSettings.svelte";
  import Clipboard from "./lib/settings/Clipboard.svelte";
  import DictationSettings from "./lib/settings/Dictation.svelte";
  import FileSearch from "./lib/settings/FileSearch.svelte";
  import DotText from "./lib/DotText.svelte";
  import { find, type Found } from "./lib/settings/find";
  import General from "./lib/settings/General.svelte";
  import Look from "./lib/settings/Look.svelte";
  import OmniAI from "./lib/settings/OmniAI.svelte";
  import Quicklinks from "./lib/settings/Quicklinks.svelte";
  import Hotkeys from "./lib/settings/Hotkeys.svelte";
  import Snippets from "./lib/settings/Snippets.svelte";
  import TimerSettings from "./lib/settings/TimerSettings.svelte";

  // The sidebar is in three parts; a section with a heading starts a part.
  const SECTIONS = [
    { id: "general", label: "General", icon: "settings" },
    { id: "look", label: "Look", icon: "look" },
    { id: "quicklinks", label: "Quicklinks", icon: "link", heading: "Features" },
    { id: "snippets", label: "Snippets", icon: "snippet" },
    { id: "hotkeys", label: "Hotkeys", icon: "app" },
    { id: "clipboard", label: "Clipboard", icon: "clip" },
    { id: "timer", label: "Focus & timer", icon: "timer" },
    { id: "calendar", label: "Calendar", icon: "calendar" },
    { id: "search", label: "File search", icon: "search", heading: "Intelligence" },
    { id: "omni-ai", label: "Omni AI", icon: "spark" },
    { id: "dictation", label: "Dictation", icon: "mic" },
    { id: "ai-apps", label: "AI apps", icon: "link" },
    { id: "about", label: "About", icon: "info", heading: "" },
  ] as const;

  // A window opened on a section ("#settings/about", after an update) starts there.
  const wanted = location.hash.split("/")[1];
  let section = $state<(typeof SECTIONS)[number]["id"]>(SECTIONS.find((s) => s.id === wanted)?.id ?? "general");
  let view = $state<View | null>(null);
  const reload = async () => {
    view = await Settings.View();
  };

  // The bar can open this window on a page while it is already open: the address changes and the page follows.
  const follow = () => {
    const next = SECTIONS.find((s) => s.id === location.hash.split("/")[1]);
    if (next) section = next.id;
  };

  // Finding a setting: what was typed takes the place of the list of pages, and picking one opens its page and points at it.
  const NAMES = Object.fromEntries(SECTIONS.map((s) => [s.id, s.label]));
  let typed = $state("");
  let at = $state(0);
  let field: HTMLInputElement;
  let page: HTMLElement;
  const found = $derived(find(typed, NAMES));

  async function show(setting: Found) {
    typed = "";
    section = setting.page as typeof section;
    // A page reads its settings after it opens, so what is looked for may take a moment to be there.
    for (let tries = 0; tries < 20; tries++) {
      await tick();
      const name = [...page.querySelectorAll<HTMLElement>(".name, .group-title")].find((e) => e.textContent?.trim() === setting.name);
      if (name) {
        name.closest("details")?.setAttribute("open", "");
        const row = name.closest<HTMLElement>(".item") ?? name;
        row.scrollIntoView({ block: "center" });
        row.classList.add("found");
        setTimeout(() => row.classList.remove("found"), 1600);
        return;
      }
      await new Promise((resolve) => setTimeout(resolve, 50));
    }
  }

  function onSearchKey(event: KeyboardEvent) {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      if (found.length > 0) at = (at + (event.key === "ArrowDown" ? 1 : found.length - 1)) % found.length;
    } else if (event.key === "Enter" && found[at]) show(found[at]);
    else if (event.key === "Escape" && typed) typed = "";
    else return;
    event.preventDefault();
  }

  function onKeydown(event: KeyboardEvent) {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "f") {
      event.preventDefault();
      field.focus();
      field.select();
    }
  }

  onMount(() => {
    document.documentElement.dataset.surface = "card";
    reload();
    window.addEventListener("hashchange", follow);
    // A window made ahead of time (internal/settingsui/window.go) was loaded before it was shown: read the settings again when it is.
    window.addEventListener("focus", reload);
    return () => {
      window.removeEventListener("hashchange", follow);
      window.removeEventListener("focus", reload);
    };
  });
</script>

<svelte:window onkeydown={onKeydown} />

<Card>
<div class="settings">
  <div class="drag" aria-hidden="true"></div>
  <div class="close"><RoundButton icon="close" label="Close" onclick={() => Window.Close()} /></div>
  <nav aria-label="Settings sections">
    <h1><DotText text="Settings" /></h1>
    <label class="search">
      <Icon name="search" size={15} />
      <input
        bind:this={field}
        bind:value={typed}
        oninput={() => (at = 0)}
        onkeydown={onSearchKey}
        type="text"
        placeholder="Find a setting"
        aria-label="Find a setting"
        spellcheck="false"
        autocomplete="off"
      />
    </label>
    {#if typed.trim()}
      {#each found as setting, i (setting.page + setting.name)}
        <button type="button" class="result" data-pick={i === at} onmousemove={() => (at = i)} onclick={() => show(setting)}>
          <span>{setting.name}</span>
          <span class="where">{NAMES[setting.page]}</span>
        </button>
      {:else}
        <p class="nothing">No setting is called that.</p>
      {/each}
    {:else}
    {#each SECTIONS as s (s.id)}
      {#if "heading" in s}
        {#if s.heading}<h2>{s.heading}</h2>{:else}<hr />{/if}
      {/if}
      <button type="button" class:on={section === s.id} data-pick={section === s.id} aria-current={section === s.id ? "page" : undefined} onclick={() => (section = s.id)}>
        <Icon name={s.icon} size={18} />
        {s.label}
      </button>
    {/each}
    {/if}
  </nav>
  <main bind:this={page}>
    {#if view}
      <!-- A page of its own for each section, so a change of section rises in like a window does. -->
      {#key section}
        <div class="pane">
          {#if section === "general"}
            <General {view} />
          {:else if section === "look"}
            <Look {view} />
          {:else if section === "quicklinks"}
            <Quicklinks {view} />
          {:else if section === "snippets"}
            <Snippets {view} />
          {:else if section === "hotkeys"}
            <Hotkeys {view} />
          {:else if section === "search"}
            <FileSearch {view} {reload} />
          {:else if section === "clipboard"}
            <Clipboard />
          {:else if section === "omni-ai"}
            <OmniAI />
          {:else if section === "dictation"}
            <DictationSettings />
          {:else if section === "ai-apps"}
            <AIApps />
          {:else if section === "calendar"}
            <CalendarSettings />
          {:else if section === "timer"}
            <TimerSettings {view} />
          {:else}
            <About {view} />
          {/if}
        </div>
      {/key}
    {/if}
  </main>
</div>
</Card>

<style>
  .settings {
    position: relative;
    display: grid;
    flex: 1;
    grid-template-columns: 212px minmax(0, 1fr);
    min-height: 0;
    color: var(--text);
  }
  /* The top of the window drags it; the close button sits above that strip. */
  .drag {
    position: absolute;
    top: 0;
    right: 0;
    left: 0;
    z-index: 1;
    height: 46px;
    --wails-draggable: drag;
  }
  .close {
    position: absolute;
    top: 10px;
    right: 14px;
    z-index: 2;
  }
  nav {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 24px 12px;
    border-right: 1px solid var(--line);
    overflow-y: auto;
  }
  nav h1 {
    margin: 0 0 14px;
    padding: 0 12px;
    font: 620 var(--t-xl)/1.2 var(--sans);
    letter-spacing: -0.01em;
  }
  .search {
    display: flex;
    flex: none;
    align-items: center;
    gap: 8px;
    height: 34px;
    margin-bottom: 10px;
    padding: 0 10px;
    border: 1px solid var(--line);
    border-radius: var(--r-m);
    background: var(--tile);
    color: var(--text-3);
    transition: border-color var(--fast);
  }
  .search:focus-within {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
    color: var(--chrome);
  }
  .search input {
    flex: 1;
    min-width: 0;
    padding: 0;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text);
    font: 450 var(--t-m)/1 var(--sans);
  }
  .search input::placeholder {
    color: var(--text-3);
  }
  nav .result {
    flex: none;
    flex-direction: column;
    align-items: flex-start;
    justify-content: center;
    gap: 4px;
    height: auto;
    padding: 9px 12px;
    font: 540 var(--t-m)/1.25 var(--sans);
  }
  nav .result[data-pick="true"] {
    background: var(--lift);
    color: var(--text);
  }
  .where {
    color: var(--text-3);
    font-size: var(--t-s);
    font-weight: 450;
  }
  .nothing {
    margin: 6px 12px;
    color: var(--text-3);
    font-size: var(--t-m);
    line-height: 1.4;
  }
  /* The setting that was looked for is lit for a moment. */
  main :global(.found) {
    animation: found 1.6s var(--ease);
  }
  @keyframes found {
    0%,
    60% {
      background: color-mix(in srgb, var(--chrome) 22%, transparent);
    }
  }
  nav h2 {
    margin: 16px 0 4px;
    padding: 0 12px;
    color: var(--text-3);
    font: 540 var(--t-s)/1.2 var(--sans);
  }
  nav hr {
    width: calc(100% - 24px);
    margin: 12px auto;
    border: 0;
    border-top: 1px solid var(--line);
  }
  nav button {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 36px;
    padding: 0 12px;
    border: 0;
    border-radius: var(--r-m);
    background: transparent;
    color: var(--text-2);
    font: 540 var(--t-l)/1 var(--sans);
    text-align: left;
    cursor: pointer;
    transition: background-color var(--fast), color var(--fast);
  }
  nav button:hover {
    background: var(--tile);
    color: var(--text);
  }
  nav button:active {
    background: var(--lift);
  }
  nav button.on,
  nav button.on:hover {
    background: var(--lift);
    color: var(--text);
    font-weight: 620;
  }
  /* the page you are on: its icon wears the accent */
  nav button.on :global(svg) {
    color: var(--chrome);
  }
  nav button:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: -1px;
  }
  main {
    min-height: 0;
    padding: 36px 40px 48px;
    overflow-y: auto;
  }
  main > :global(*) {
    max-width: 640px;
  }
  .pane {
    animation: pane-in var(--fast) var(--ease) backwards;
  }
  @keyframes pane-in {
    from {
      opacity: 0;
      transform: translateY(4px);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .pane {
      animation: none;
    }
  }
</style>
