<script lang="ts">
  import { onMount, tick } from "svelte";
  import { Clipboard, Window } from "@wailsio/runtime";
  import { HistoryService as History } from "../bindings/omni/internal/dictation";
  import type { Entry } from "../bindings/omni/internal/dictation";
  import "./lib/settings/forms.css";
  import { when } from "./lib/format";
  import { grouped } from "./lib/notes/groups";
  import { programLabel } from "./lib/dictation";
  import Card from "./lib/Card.svelte";
  import Icon from "./lib/Icon.svelte";
  import RoundButton from "./lib/RoundButton.svelte";

  type Row = Entry & { Modified: number };

  let list = $state<Row[]>([]);
  let query = $state("");
  let loaded = $state(false);
  let problem = $state("");
  let cursor = $state(0);
  let copied = $state(-1);
  let clearing = $state(false);
  let search = $state<HTMLInputElement | undefined>();
  let listing = $state<HTMLElement | undefined>();

  const runs = $derived(grouped(list));

  let asked = 0; // answers can arrive out of order; only the newest question's answer is shown
  async function load() {
    const mine = ++asked;
    try {
      const found = (await History.Search(query)) ?? [];
      if (mine !== asked) return;
      list = found.map((e) => ({ ...e, Modified: Date.parse(e.At) }));
      problem = "";
      loaded = true;
      cursor = Math.min(cursor, Math.max(0, list.length - 1));
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
  }

  async function copy(index: number) {
    await Clipboard.SetText(list[index].Text);
    copied = list[index].ID;
    setTimeout(() => (copied = -1), 1200);
  }

  async function remove(index: number) {
    try {
      await History.Delete(list[index].ID);
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
    await load();
  }

  async function clearAll() {
    clearing = false;
    try {
      await History.Clear();
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
    await load();
  }

  async function move(to: number) {
    cursor = to;
    await tick();
    listing?.querySelector(".on")?.scrollIntoView({ block: "nearest" });
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      if (clearing) clearing = false;
      else if (query) {
        query = "";
        cursor = 0;
        load();
      } else Window.Close();
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      if (list.length > 0) move((cursor + (event.key === "ArrowDown" ? 1 : list.length - 1)) % list.length);
    } else if (event.key === "Enter" && list[cursor]) {
      event.preventDefault();
      copy(cursor);
    } else if (event.key === "Delete" && list[cursor] && document.activeElement !== search) {
      remove(cursor);
    }
  }

  onMount(() => {
    document.documentElement.dataset.surface = "card";
    load();
    search?.focus();
    window.addEventListener("focus", load); // something was dictated while this window was behind another
    return () => window.removeEventListener("focus", load);
  });
</script>

<svelte:window onkeydown={onKeydown} />

<Card>
<main>
  <header>
    <label class="search">
      <Icon name="search" size={16} />
      <input bind:this={search} bind:value={query} oninput={() => ((cursor = 0), load())} type="text" placeholder="Search what you dictated, or where" aria-label="Search dictations" spellcheck="false" autocomplete="off" />
    </label>
    <RoundButton icon="close" label="Close" onclick={() => Window.Close()} />
  </header>
  {#if problem}<p class="error pad">{problem}</p>{/if}
  <div class="scroll" bind:this={listing}>
    {#each runs as run (run.heading)}
      <h2>{run.heading}</h2>
      <ul>
        {#each run.notes as entry (entry.ID)}
          {@const index = list.indexOf(entry)}
          <li class:on={cursor === index}>
            <button type="button" class="row" onmousemove={() => (cursor = index)} onclick={() => copy(index)} title="Copy">
              <span class="text">{entry.Text}</span>
              <span class="meta">
                <span class="where">{programLabel(entry.App)}{entry.Site ? ` · ${entry.Site}` : ""}</span>
                <span class="when">{copied === entry.ID ? "Copied" : when(entry.Modified)}</span>
              </span>
            </button>
            <button type="button" class="drop" aria-label="Delete this dictation" title="Delete" onclick={() => remove(index)}>
              <Icon name="close" size={14} />
            </button>
          </li>
        {/each}
      </ul>
    {/each}
    {#if loaded && list.length === 0}
      <p class="none">{query ? `Nothing you dictated matches “${query}”.` : "Nothing dictated yet. Hold your dictation key and speak."}</p>
    {/if}
  </div>
  <footer>
    {#if clearing}
      <span class="ask">Delete all {list.length} dictations? This cannot be undone.</span>
      <span class="acts">
        <button type="button" class="btn danger" onclick={clearAll}>Delete all</button>
        <button type="button" class="btn quiet" onclick={() => (clearing = false)}>Keep</button>
      </span>
    {:else}
      <span>{loaded ? `${list.length} ${list.length === 1 ? "dictation" : "dictations"}${query ? " found" : ""} · Enter copies` : ""}</span>
      {#if !query && list.length > 0}
        <button type="button" class="btn quiet" onclick={() => (clearing = true)}>Clear…</button>
      {/if}
    {/if}
  </footer>
</main>
</Card>

<style>
  main {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    max-width: none;
    color: var(--text);
  }
  header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 12px 10px 14px;
    border-bottom: 1px solid var(--line);
    --wails-draggable: drag; /* the window is moved by holding the header anywhere but on a control */
  }
  header :global(button),
  header input {
    --wails-draggable: no-drag;
  }
  .search {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 10px;
    min-width: 0;
    padding: 0 12px;
    border: 1px solid var(--line);
    border-radius: 999px;
    background: var(--tile);
    color: var(--text-3);
  }
  .search:focus-within {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
    color: var(--chrome);
  }
  .search input[type="text"] {
    flex: 1;
    min-width: 0;
    height: 34px;
    padding: 0;
    border: 0;
    outline: 0;
    background: transparent;
    font: 450 13.5px/1 var(--sans);
  }
  .scroll {
    flex: 1;
    min-height: 0;
    padding: 4px 8px 10px;
    overflow-y: auto;
  }
  h2 {
    margin: 14px 12px 4px;
    color: var(--text-3);
    font: 600 11px/1 var(--sans);
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    position: relative;
    border-radius: 12px;
    transition: background-color 0.12s;
  }
  li.on {
    background: var(--lift);
    box-shadow: inset 2px 0 0 var(--chrome);
  }
  .row {
    display: flex;
    flex-direction: column;
    gap: 5px;
    width: 100%;
    padding: 10px 40px 10px 12px;
    border: 0;
    border-radius: 12px;
    background: transparent;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }
  .row:active {
    background: var(--lift-keyed);
  }
  .text {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    font: 450 13.5px/1.45 var(--sans);
    user-select: text;
  }
  .meta {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    color: var(--text-3);
    font-size: 11.5px;
  }
  .where {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .when {
    flex: none;
    font-variant-numeric: tabular-nums;
  }
  .drop {
    position: absolute;
    top: 8px;
    right: 8px;
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    padding: 0;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
    opacity: 0;
    transition: opacity 0.12s, background-color 0.12s, color 0.12s;
  }
  li.on .drop,
  .drop:focus-visible {
    opacity: 1;
  }
  .drop:hover {
    background: var(--tile);
    color: var(--danger);
  }
  .none {
    margin: 0;
    padding: 36px 20px;
    color: var(--text-3);
    font-size: 13px;
    text-align: center;
  }
  .pad {
    padding: 8px 14px 0;
  }
  footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 40px;
    box-sizing: border-box;
    padding: 5px 12px 5px 14px;
    border-top: 1px solid var(--line);
    color: var(--text-3);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
  }
  .ask {
    color: var(--text);
  }
  .acts {
    display: flex;
    gap: 4px;
  }
</style>
