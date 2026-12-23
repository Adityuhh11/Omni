<script lang="ts">
  import { onMount } from "svelte";
  import { Clipboard, Window } from "@wailsio/runtime";
  import { HistoryService as Dictations } from "../bindings/omni/internal/dictation";
  import type { Entry } from "../bindings/omni/internal/dictation";
  import "./lib/settings/forms.css";
  import { when } from "./lib/format";
  import { programLabel, spokenFor, wordCount } from "./lib/dictation";
  import Card from "./lib/Card.svelte";
  import History from "./lib/History.svelte";
  import Icon from "./lib/Icon.svelte";

  type Row = Entry & { Modified: number };

  let list = $state<Row[]>([]);
  let query = $state("");
  let loaded = $state(false);
  let problem = $state("");
  let cursor = $state(0);
  let copied = $state(-1);
  let clearing = $state(false);
  let past: ReturnType<typeof History<Row>>;

  const words = $derived(list.reduce((n, e) => n + wordCount(e.Text), 0));

  let asked = 0; // answers can arrive out of order; only the newest question's answer is shown
  async function load() {
    const mine = ++asked;
    try {
      const found = (await Dictations.Search(query)) ?? [];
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
      await Dictations.Delete(list[index].ID);
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
    await load();
  }

  async function clearAll() {
    clearing = false;
    try {
      await Dictations.Clear();
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
    await load();
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      if (clearing) clearing = false;
      else if (!past.clear()) Window.Close();
    } else if (event.key === "Delete" && list[cursor] && !past.typing()) remove(cursor);
  }

  onMount(() => {
    document.documentElement.dataset.surface = "card";
    load();
  });
</script>

<svelte:window onkeydown={onKeydown} />

<Card>
<main>
  <History
    bind:this={past}
    title="Dictation history"
    onclose={() => Window.Close()}
    icon="mic"
    items={list}
    key={(entry) => entry.ID}
    {loaded}
    bind:query
    bind:cursor
    bind:problem
    placeholder="Search words, apps or sites"
    onsearch={load}
    onpick={copy}
    none={{ title: "Nothing dictated yet", hint: "Hold your dictation key, speak, and let go. What you say lands here too." }}
    nothing="Nothing you dictated matches “{query}”"
  >
    {#snippet row(entry)}
      <p class="text">{entry.Text}</p>
      <div class="meta">
        <span class="app">{programLabel(entry.App)}</span>
        {#if entry.Site}<span class="site">{entry.Site}</span>{/if}
        <span class="when">{spokenFor(entry.Spoken)} · {when(entry.Modified)}</span>
      </div>
    {/snippet}
    {#snippet acts(entry, index)}
      <button type="button" aria-label="Copy" title="Copy (Enter)" onclick={() => copy(index)}>
        {#if copied === entry.ID}Copied{:else}<Icon name="clip" size={14} />{/if}
      </button>
      <button type="button" class="drop" aria-label="Delete" title="Delete (Del)" onclick={() => remove(index)}>
        <Icon name="close" size={14} />
      </button>
    {/snippet}
    {#snippet foot()}
      {#if clearing}
        <span class="asking">Delete all {list.length} dictations? This cannot be undone.</span>
        <span class="choices">
          <button type="button" class="btn danger" onclick={clearAll}>Delete all</button>
          <button type="button" class="btn quiet" onclick={() => (clearing = false)}>Keep</button>
        </span>
      {:else}
        <span>{loaded ? `${list.length} ${list.length === 1 ? "dictation" : "dictations"}${query ? " found" : ""} · ${words.toLocaleString("en-US")} words` : ""}</span>
        {#if !query && list.length > 0}
          <button type="button" class="btn quiet" onclick={() => (clearing = true)}>Clear all…</button>
        {/if}
      {/if}
    {/snippet}
  </History>
</main>
</Card>

<style>
  main {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    max-width: none;
  }
  .text {
    margin: 0 0 8px;
    padding-right: 64px;
    font: 450 var(--t-l)/1.5 var(--sans);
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
    font-size: var(--t-s);
  }
  .app {
    flex: none;
    padding: 3px 8px;
    border-radius: var(--r-pill);
    background: color-mix(in srgb, var(--ink) 7%, transparent);
    color: var(--text-2);
    font: 540 var(--t-xs)/1 var(--sans);
  }
  .site {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: var(--mono);
    font-size: var(--t-xs);
  }
  .when {
    flex: none;
    margin-left: auto;
    font-variant-numeric: tabular-nums;
  }
</style>
