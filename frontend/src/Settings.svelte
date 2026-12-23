<script lang="ts">
  import { onMount } from "svelte";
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
  import General from "./lib/settings/General.svelte";
  import OmniAI from "./lib/settings/OmniAI.svelte";
  import Quicklinks from "./lib/settings/Quicklinks.svelte";
  import Hotkeys from "./lib/settings/Hotkeys.svelte";
  import Snippets from "./lib/settings/Snippets.svelte";
  import TimerSettings from "./lib/settings/TimerSettings.svelte";

  // The sidebar is in three parts; a section with a heading starts a part.
  const SECTIONS = [
    { id: "general", label: "General", icon: "settings" },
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

<Card>
<div class="settings">
  <div class="drag" aria-hidden="true"></div>
  <div class="close"><RoundButton icon="close" label="Close" onclick={() => Window.Close()} /></div>
  <nav aria-label="Settings sections">
    <h1>Settings</h1>
    {#each SECTIONS as s (s.id)}
      {#if "heading" in s}
        {#if s.heading}<h2>{s.heading}</h2>{:else}<hr />{/if}
      {/if}
      <button type="button" class:on={section === s.id} data-pick={section === s.id} aria-current={section === s.id ? "page" : undefined} onclick={() => (section = s.id)}>
        <Icon name={s.icon} size={18} />
        {s.label}
      </button>
    {/each}
  </nav>
  <main>
    {#if view}
      <!-- A page of its own for each section, so a change of section rises in like a window does. -->
      {#key section}
        <div class="pane">
          {#if section === "general"}
            <General {view} />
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
    grid-template-columns: 196px minmax(0, 1fr);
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
