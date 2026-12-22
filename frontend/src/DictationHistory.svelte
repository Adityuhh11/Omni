<script lang="ts">
  import Fades from "./lib/Fades.svelte";
  import { onMount, tick } from "svelte";
  import { Clipboard, Window } from "@wailsio/runtime";
  import { HistoryService as History } from "../bindings/omni/internal/dictation";
  import type { Entry } from "../bindings/omni/internal/dictation";
  import "./lib/settings/forms.css";
  import { when } from "./lib/format";
  import { grouped } from "./lib/notes/groups";
  import { programLabel, spokenFor, wordCount } from "./lib/dictation";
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
  const words = $derived(list.reduce((n, e) => n + wordCount(e.Text), 0));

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

  // A click on the row copies it, but not one on its buttons, and not the end of selecting some words to copy by hand.
  function pick(event: MouseEvent, index: number) {
    if ((event.target as Element).closest(".acts") || window.getSelection()?.toString()) return;
    copy(index);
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
    <div class="title">
      <span class="badge" aria-hidden="true"><Icon name="mic" size={16} /></span>
      <h1>Dictation history</h1>
      <RoundButton icon="close" label="Close" onclick={() => Window.Close()} />
    </div>
    <label class="search">
      <Icon name="search" size={15} />
      <input bind:this={search} bind:value={query} oninput={() => ((cursor = 0), load())} type="text" placeholder="Search words, apps or sites" aria-label="Search dictations" spellcheck="false" autocomplete="off" />
    </label>
  </header>
  {#if problem}<p class="error pad">{problem}</p>{/if}
  <Fades bind:text={problem} />
  <div class="scroll" bind:this={listing}>
    {#each runs as run (run.heading)}
      <h2>{run.heading}</h2>
      <ul>
        {#each run.notes as entry (entry.ID)}
          {@const index = list.indexOf(entry)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
          <li class:on={cursor === index} onmousemove={() => (cursor = index)} onclick={(e) => pick(e, index)}>
            <p class="text">{entry.Text}</p>
            <div class="meta">
              <span class="app">{programLabel(entry.App)}</span>
              {#if entry.Site}<span class="site">{entry.Site}</span>{/if}
              <span class="spacer"></span>
              <span class="when">{spokenFor(entry.Spoken)} · {when(entry.Modified)}</span>
            </div>
            <div class="acts">
              <button type="button" class="act" class:done={copied === entry.ID} aria-label="Copy" title="Copy (Enter)" onclick={() => copy(index)}>
                {#if copied === entry.ID}Copied{:else}<Icon name="clip" size={14} />{/if}
              </button>
              <button type="button" class="act drop" aria-label="Delete" title="Delete (Del)" onclick={() => remove(index)}>
                <Icon name="close" size={14} />
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {/each}
    {#if loaded && list.length === 0}
      <div class="none">
        {#if query}
          <p>Nothing you dictated matches “{query}”.</p>
        {:else}
          <span class="badge big" aria-hidden="true"><Icon name="mic" size={22} /></span>
          <p>Nothing dictated yet.</p>
          <p class="hint">Hold your dictation key, speak, and let go. What you say lands here too.</p>
        {/if}
      </div>
    {/if}
  </div>
  <footer>
    {#if clearing}
      <span class="ask">Delete all {list.length} dictations? This cannot be undone.</span>
      <span class="row-acts">
        <button type="button" class="btn danger" onclick={clearAll}>Delete all</button>
        <button type="button" class="btn quiet" onclick={() => (clearing = false)}>Keep</button>
      </span>
    {:else}
      <span>{loaded ? `${list.length} ${list.length === 1 ? "dictation" : "dictations"}${query ? " found" : ""} · ${words.toLocaleString("en-US")} words` : ""}</span>
      {#if !query && list.length > 0}
        <button type="button" class="btn quiet" onclick={() => (clearing = true)}>Clear all…</button>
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
    flex-direction: column;
    gap: 12px;
    padding: 14px 14px 12px 18px;
    border-bottom: 1px solid var(--line);
    --wails-draggable: drag; /* the window is moved by holding the header anywhere but on a control */
  }
  header :global(button),
  header input {
    --wails-draggable: no-drag;
  }
  .title {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  h1 {
    flex: 1;
    margin: 0;
    font: 620 15px/1 var(--sans);
    letter-spacing: -0.01em;
  }
  .badge {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--chrome) 16%, transparent);
    color: var(--chrome);
  }
  .badge.big {
    width: 48px;
    height: 48px;
    margin-bottom: 6px;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 9px;
    height: 36px;
    padding: 0 14px;
    border: 1px solid var(--line);
    border-radius: 999px;
    background: var(--tile);
    color: var(--text-3);
    transition: border-color 0.12s;
  }
  .search:focus-within {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
    color: var(--chrome);
  }
  /* forms.css gives every text input its own border, hover edge and focus halo; inside this field they drew a second box. */
  .search input[type="text"],
  .search input[type="text"]:hover:not(:focus),
  .search input[type="text"]:focus {
    flex: 1;
    min-width: 0;
    height: 100%;
    padding: 0;
    border: 0;
    border-radius: 0;
    outline: 0;
    box-shadow: none;
    background: transparent;
    color: var(--text);
    font: 450 13.5px/1 var(--sans);
  }
  .scroll {
    flex: 1;
    min-height: 0;
    padding: 2px 12px 14px;
    overflow-y: auto;
  }
  h2 {
    margin: 16px 6px 8px;
    color: var(--text-3);
    font: 600 11px/1 var(--sans);
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    position: relative;
    padding: 12px 14px 10px;
    border: 1px solid transparent;
    border-radius: 14px;
    background: var(--tile);
    cursor: pointer;
    transition: background-color 0.12s, border-color 0.12s;
  }
  li.on {
    border-color: color-mix(in srgb, var(--chrome) 30%, transparent);
    background: var(--lift);
  }
  .text {
    margin: 0 0 8px;
    padding-right: 64px;
    font: 450 14px/1.5 var(--sans);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    user-select: text;
  }
  .meta {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    color: var(--text-3);
    font-size: 11.5px;
  }
  .app {
    flex: none;
    padding: 3px 8px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--ink) 7%, transparent);
    color: var(--text-2);
    font: 550 11px/1 var(--sans);
  }
  .site {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--mono);
    font-size: 11px;
  }
  .spacer {
    flex: 1;
  }
  .when {
    flex: none;
    font-variant-numeric: tabular-nums;
  }
  .acts {
    position: absolute;
    top: 8px;
    right: 8px;
    display: flex;
    gap: 2px;
    opacity: 0;
    transition: opacity 0.12s;
  }
  li.on .acts,
  .acts:focus-within {
    opacity: 1;
  }
  .act {
    display: grid;
    place-items: center;
    min-width: 28px;
    height: 28px;
    padding: 0 8px;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--text-3);
    font: 600 11px/1 var(--sans);
    cursor: pointer;
    transition: background-color 0.12s, color 0.12s;
  }
  .act:hover {
    background: var(--tile);
    color: var(--text);
  }
  .act.done {
    color: var(--chrome);
  }
  .drop:hover {
    color: var(--danger);
  }
  .none {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 56px 24px;
    color: var(--text-2);
    font-size: 13.5px;
    text-align: center;
  }
  .none p {
    margin: 0 0 4px;
  }
  .none .hint {
    max-width: 280px;
    color: var(--text-3);
    font-size: 12.5px;
    line-height: 1.5;
  }
  .pad {
    padding: 8px 18px 0;
  }
  footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 42px;
    box-sizing: border-box;
    padding: 5px 12px 5px 18px;
    border-top: 1px solid var(--line);
    color: var(--text-3);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
  }
  .ask {
    color: var(--text);
  }
  .row-acts {
    display: flex;
    gap: 4px;
  }
</style>
