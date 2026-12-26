<script lang="ts">
  import DotText from "../DotText.svelte";
  import Fades from "../Fades.svelte";
  import { Service as Settings } from "../../../bindings/omni/internal/settingsui";
  import type { View } from "../../../bindings/omni/internal/settingsui";

  let { view }: { view: View } = $props();

  type Row = { name: string; keyword: string; text: string };
  const complete = (r: Row) => r.name.trim() !== "" && r.text !== "";
  const body = (list: Row[]) => list.filter(complete).map((r) => ({ Name: r.name.trim(), Keyword: r.keyword.trim(), Text: r.text }));

  // The list starts from the snippets as they were when the page opened and then owns its rows.
  // svelte-ignore state_referenced_locally
  let rows = $state<Row[]>((view.Snippets ?? []).map((s) => ({ name: s.Name, keyword: s.Keyword, text: s.Text })));
  let lastSaved = JSON.stringify(body(rows));
  let error = $state("");
  let saved = $state(false);
  let savedTimer: ReturnType<typeof setTimeout> | undefined;
  const incomplete = $derived(rows.some((r) => !complete(r) && (r.name || r.keyword || r.text)));

  // A snippet is saved once it has a name and a text; until then it stays on this page only.
  async function commit() {
    const snippets = body(rows);
    const text = JSON.stringify(snippets);
    if (text === lastSaved) return;
    error = await Settings.SaveSnippets(snippets);
    if (error !== "") return;
    lastSaved = text;
    saved = true;
    clearTimeout(savedTimer);
    savedTimer = setTimeout(() => (saved = false), 1800);
  }

  function remove(index: number) {
    rows.splice(index, 1);
    commit();
  }
</script>

<div class="head-row">
  <h2><DotText text="Snippets" /></h2>
  <p class="ok" aria-live="polite">{saved ? "Saved" : ""}</p>
</div>

<h3 class="group-title">Type <span class="mono">snip:</span> or a keyword in the bar</h3>
<div class="group">
  {#each rows as row, i (i)}
    <div class="item stack">
      <div class="top">
        <input type="text" aria-label="Name" placeholder="Home address" bind:value={row.name} onchange={commit} />
        <input type="text" class="mono" aria-label="Keyword" placeholder="keyword (optional)" bind:value={row.keyword} onchange={commit} spellcheck="false" />
        <button type="button" class="btn quiet" aria-label="Remove this snippet" onclick={() => remove(i)}>✕</button>
      </div>
      <textarea aria-label="Text" rows="3" placeholder="The text to paste" bind:value={row.text} onchange={commit} spellcheck="false"></textarea>
    </div>
  {:else}
    <p class="item sub">No snippets yet.</p>
  {/each}
  <div class="item">
    <button type="button" class="btn" onclick={() => rows.push({ name: "", keyword: "", text: "" })}>Add snippet</button>
    {#if incomplete}<span class="sub">Saved once it has a name and a text.</span>{/if}
  </div>
</div>
<p class="group-note">
  <span class="mono">{"{date}"}</span>, <span class="mono">{"{time}"}</span> and <span class="mono">{"{clipboard}"}</span> are filled in when pasted;
  <span class="mono">{"{{"}</span> writes a brace.
</p>
{#if error}<p class="error">{error}</p>{/if}
<Fades bind:text={error} />

<style>
  .top {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 180px 34px;
    gap: 8px;
    align-items: center;
  }
  .top :global(input) {
    min-width: 0;
  }
  textarea {
    box-sizing: border-box;
    width: 100%;
    padding: 9px 12px;
    border: 1px solid var(--line);
    border-radius: var(--r-m);
    background: var(--tile);
    color: var(--text);
    font: 450 var(--t-m)/1.5 var(--mono);
    resize: vertical;
  }
  textarea:focus {
    outline: none;
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
  }
  textarea::placeholder {
    color: var(--text-3);
  }
</style>
