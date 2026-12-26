<script lang="ts">
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { Service as Notes } from "../bindings/omni/internal/notes";
  import type { Note } from "../bindings/omni/internal/notes";
  import "./lib/settings/forms.css";
  import { when } from "./lib/format";
  import { combo } from "./lib/platform";
  import { announceGone } from "./lib/notes/gone";
  import Card from "./lib/Card.svelte";
  import History from "./lib/History.svelte";
  import RoundButton from "./lib/RoundButton.svelte";

  let list = $state<Note[]>([]);
  let query = $state("");
  let loaded = $state(false);
  let problem = $state("");
  let cursor = $state(0);
  let past: ReturnType<typeof History<Note>>;
  // Selecting: a click ticks a note instead of opening it, and the notes ticked can be deleted together.
  let selecting = $state(false);
  let picked = $state(new Set<string>());
  let confirming = $state(false);
  let anchor = -1; // the last note ticked, where a Shift-click's range starts

  const count = $derived(picked.size);

  let asked = 0; // answers can arrive out of order; only the newest question's answer is shown
  async function load() {
    const mine = ++asked;
    try {
      const found = (await Notes.List(query)) ?? [];
      if (mine !== asked) return;
      list = found;
      problem = "";
      loaded = true;
      cursor = Math.min(cursor, Math.max(0, found.length - 1));
      picked = new Set([...picked].filter((id) => found.some((n) => n.ID === id))); // a note that is gone cannot stay ticked
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
  }

  /** The note window takes the note over, and this window has done its job. */
  async function open(id: string) {
    await Notes.OpenNote(id);
    Window.Close();
  }

  function toggle(index: number, range: boolean) {
    const next = new Set(picked);
    if (range && anchor >= 0) {
      const [from, to] = [Math.min(anchor, index), Math.max(anchor, index)];
      for (let i = from; i <= to; i++) next.add(list[i].ID);
    } else if (next.has(list[index].ID)) next.delete(list[index].ID);
    else next.add(list[index].ID);
    anchor = index;
    picked = next;
    confirming = false;
  }

  function choose(index: number, event?: MouseEvent) {
    if (selecting) toggle(index, event?.shiftKey ?? false);
    else open(list[index].ID);
  }

  function startSelecting() {
    selecting = true;
    anchor = -1;
  }

  function stopSelecting() {
    selecting = false;
    confirming = false;
    picked = new Set();
  }

  const selectAll = () => {
    picked = picked.size === list.length ? new Set() : new Set(list.map((n) => n.ID));
    confirming = false;
  };

  async function removePicked() {
    const ids = [...picked];
    confirming = false;
    try {
      for (const id of ids) await Notes.Delete(id);
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
    announceGone(ids);
    stopSelecting();
    await load();
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      if (confirming) confirming = false;
      else if (selecting) stopSelecting();
      else if (!past.clear()) Window.Close();
    } else if (event.ctrlKey && event.key.toLowerCase() === "n") {
      event.preventDefault();
      open("new");
    } else if (event.ctrlKey && event.key.toLowerCase() === "a" && selecting && !past.typing()) {
      event.preventDefault();
      selectAll();
    } else if (event.key === "Delete" && selecting && count > 0 && !past.typing()) {
      confirming = true;
    }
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
    title="Notes"
    onclose={() => Window.Close()}
    icon="note"
    items={list}
    key={(note) => note.ID}
    {loaded}
    bind:query
    bind:cursor
    bind:problem
    placeholder="Search your notes"
    onsearch={load}
    onpick={choose}
    ticked={selecting ? (note) => picked.has(note.ID) : undefined}
    none={{ title: "No notes yet", hint: "Press + to write the first." }}
    nothing="No note has “{query}” in it"
  >
    {#snippet tools()}
      {#if list.length > 0 || selecting}
        <button type="button" class="btn quiet" aria-pressed={selecting} onclick={() => (selecting ? stopSelecting() : startSelecting())}>
          {selecting ? "Done" : "Select"}
        </button>
      {/if}
      <RoundButton icon="plus" look="solid" size={30} label="New note" title={`New note (${combo("Ctrl+N")})`} onclick={() => open("new")} />
    {/snippet}
    {#snippet row(note)}
      <div class="line">
        <span class="title">{note.Title}</span>
        <span class="when">{when(note.Modified)}</span>
      </div>
      {#if note.Preview}<p class="preview">{note.Preview}</p>{/if}
    {/snippet}
    {#snippet foot()}
      {#if confirming}
        <span class="asking">Delete {count} {count === 1 ? "note" : "notes"}? This cannot be undone.</span>
        <span class="choices">
          <button type="button" class="btn danger" onclick={removePicked}>Delete</button>
          <button type="button" class="btn quiet" onclick={() => (confirming = false)}>Keep</button>
        </span>
      {:else if selecting}
        <span>{count === 0 ? "Pick the notes to delete" : `${count} selected`}</span>
        <span class="choices">
          <button type="button" class="btn quiet" onclick={selectAll}>{count === list.length && count > 0 ? "None" : "All"}</button>
          <button type="button" class="btn danger" disabled={count === 0} onclick={() => (confirming = true)}>Delete{count > 0 ? ` ${count}` : ""}</button>
        </span>
      {:else}
        <span>{loaded ? `${list.length} ${list.length === 1 ? "note" : "notes"}${query ? " found" : ""}` : ""}</span>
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
  .line {
    display: flex;
    align-items: baseline;
    gap: 12px;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 540 var(--t-l)/1.4 var(--sans);
  }
  .when {
    flex: none;
    color: var(--text-3);
    font-size: var(--t-s);
    font-variant-numeric: tabular-nums;
  }
  .preview {
    display: -webkit-box;
    margin: 3px 0 0;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    color: var(--text-2);
    font-size: var(--t-m);
    line-height: 1.45;
  }
</style>
