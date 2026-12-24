<script lang="ts">
  import type { Item as Entry } from "../../bindings/omni/internal/palette";
  import Fit from "./Fit.svelte";
  import Icon from "./Icon.svelte";
  import { look } from "./look.svelte";

  interface Props {
    entry: Entry;
    id: string;
    selected: boolean;
    onhover: () => void;
    onactivate: () => void;
    /** The tags this thing carries. */
    tags?: string[];
    /** Whether it is pinned. */
    pinned?: boolean;
  }
  let { entry, id, selected, onhover, onactivate, tags = [], pinned = false }: Props = $props();

  const glyph = $derived(
    entry.Kind === "app" ? "app" : entry.Kind === "script" ? "code" : entry.Kind === "offer" ? "audio" : entry.Kind === "calc" ? "calc" : entry.Kind === "system" ? "system" : entry.Kind === "note" || entry.ID === "cmd:notes" ? "note" : entry.Kind === "ask" || entry.ID === "cmd:ask" || entry.ID === "cmd:settings:omni-ai" ? "chat" : entry.Kind === "timer" ? "timer" : entry.Kind === "calendar" || entry.ID === "cmd:settings:calendar" ? "calendar" : entry.Kind === "tag" ? "tag" : entry.Kind === "file" ? "file" : entry.ID.startsWith("cmd:settings:") ? "settings" : entry.Kind === "clip" || entry.ID === "cmd:clipboard" ? "clip" : entry.Kind === "snippet" || entry.Kind === "cmd" ? "snippet" : "web",
  );

  // An icon the launcher could not make (the handler answers 404) keeps the plain glyph.
  let iconFailed = $state(false);

  // Chromium sends a synthetic mousemove after every layout change while the pointer rests on an
  // element (results appearing under a parked pointer); only real movement should select.
  function onpointer(event: MouseEvent) {
    if (event.movementX !== 0 || event.movementY !== 0) onhover();
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<div {id} class="item" class:selected data-pick={selected} role="option" aria-selected={selected} tabindex="-1" onmousemove={onpointer} onclick={onactivate}>
  <span class="tile" class:plain={!entry.Icon || iconFailed}>
    {#if entry.Icon && !iconFailed}
      <img src={entry.Icon} alt="" onerror={() => (iconFailed = true)} />
    {:else}
      <Icon name={glyph} />
    {/if}
  </span>
  <div class="body">
    <span class="name">{#if selected && look.style === "loud"}<Fit text={entry.Title} max={74} />{:else}{entry.Title}{/if}</span>
  </div>
  {#if pinned}<span class="pin" title="Pinned"><Icon name="pin" size={14} /></span>{/if}
  {#if tags.length > 0}
    <span class="tags">{#each tags as tag}<span class="tag">#{tag}</span>{/each}</span>
  {/if}
  <span class="kind">{entry.Subtitle}</span>
</div>

<style>
  .item {
    display: flex;
    align-items: center;
    gap: 14px;
    margin: 0 8px;
    padding: 10px 12px;
    border-radius: var(--r-l);
    outline: none;
  }
  .item.selected {
    background: var(--lift);
    box-shadow: inset 0 1px 0 color-mix(in srgb, var(--ink) 5%, transparent);
  }
  .tile {
    flex: none;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    border-radius: var(--r-l);
    color: var(--text-2);
    overflow: hidden;
  }
  /* A row without an icon of its own (the web) gets the same tile files have. */
  .tile.plain {
    background: var(--tile);
  }
  .selected .tile.plain {
    color: var(--chrome);
    background: color-mix(in srgb, var(--ink) 8%, transparent);
  }
  /* An app's own icon sits on the plate with no tile behind it, a little smaller than the tile. */
  .tile img {
    width: 36px;
    height: 36px;
    object-fit: contain;
  }
  .body {
    flex: 1;
    min-width: 0;
  }
  .name {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text);
    font-size: var(--t-l);
    font-weight: 540;
    letter-spacing: -0.005em;
  }
  .pin {
    flex: none;
    align-self: center;
    display: grid;
    color: var(--text-3);
  }
  .tags {
    flex: none;
    display: flex;
    gap: 5px;
    align-self: center;
  }
  .tag {
    padding: 1px 8px;
    border-radius: var(--r-pill);
    background: var(--tile);
    color: var(--text-2);
    font: 540 var(--t-xs) var(--mono);
  }
  .kind {
    flex: none;
    color: var(--text-3);
    font: 450 var(--t-s) var(--mono);
  }
</style>
