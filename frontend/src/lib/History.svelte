<script lang="ts" generics="T extends { Modified: number }">
  import { type ComponentProps, type Snippet, tick } from "svelte";
  import DotText from "./DotText.svelte";
  import Empty from "./Empty.svelte";
  import Fades from "./Fades.svelte";
  import Icon from "./Icon.svelte";
  import RoundButton from "./RoundButton.svelte";
  import { grouped } from "./notes/groups";

  interface Props {
    /** The window's name and close button; left out where the history opens inside a window that has them (the chat). */
    title?: string;
    onclose?: () => void;
    icon: ComponentProps<typeof Icon>["name"];
    /** What there is to show, newest first. */
    items: T[];
    key: (item: T) => string | number;
    loaded: boolean;
    query: string;
    placeholder: string;
    /** Asks for the list again: something was typed, or the window came back to the front. */
    onsearch: () => void;
    /** The row the arrow keys and the pointer are on. */
    cursor: number;
    /** A click on a row, or Enter. */
    onpick: (index: number, event?: MouseEvent) => void;
    /** Set while rows are ticked instead of opened: whether this one is. */
    ticked?: (item: T) => boolean;
    problem?: string;
    /** The words of the empty picture: nothing yet, and nothing found. */
    none: { title: string; hint: string };
    nothing: string;
    /** Buttons beside the title (or the search field, without one). */
    tools?: Snippet;
    row: Snippet<[T, number]>;
    /** What a row offers while the cursor is on it. */
    acts?: Snippet<[T, number]>;
    foot: Snippet;
  }
  let {
    title, onclose, icon, items, key, loaded, query = $bindable(), placeholder, onsearch, cursor = $bindable(), onpick, ticked,
    problem = $bindable(""), none, nothing, tools, row, acts, foot,
  }: Props = $props();

  const runs = $derived(grouped(items));
  let search: HTMLInputElement;
  let listing: HTMLElement;

  $effect(() => search.focus());

  function find() {
    cursor = 0;
    onsearch();
  }

  /** Empties the search field, if there was anything in it: what Escape does before it closes. */
  export function clear(): boolean {
    if (!query) return false;
    query = "";
    find();
    return true;
  }

  /** Whether the keyboard is in the search field, where Delete and Ctrl+A belong to the text. */
  export const typing = () => document.activeElement === search;

  async function onkeydown(event: KeyboardEvent) {
    if (items.length === 0) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      cursor = (cursor + (event.key === "ArrowDown" ? 1 : items.length - 1)) % items.length;
      await tick();
      listing.querySelector('[data-pick="true"]')?.scrollIntoView({ block: "nearest" });
    } else if (event.key === "Enter" && items[cursor] && !(event.target as Element).closest("button")) {
      event.preventDefault();
      onpick(cursor);
    }
  }

  // Not a click on the row's own buttons, and not the end of selecting some words to copy by hand.
  function onclick(event: MouseEvent, index: number) {
    if ((event.target as Element).closest(".acts") || getSelection()?.toString()) return;
    cursor = index;
    onpick(index, event);
  }
</script>

<svelte:window {onkeydown} onfocus={onsearch} />

<!-- The one design for a list of what was: dictations, notes, past chats. A search field, days as headings, rows, and a line that counts them. -->
<section class="past" aria-label={title ?? placeholder}>
  <header class:bare={!title}>
    {#if title}
      <div class="title">
        <span class="badge" aria-hidden="true"><Icon name={icon} size={16} /></span>
        <h1><DotText text={title} field /></h1>
        {@render tools?.()}
        <RoundButton icon="close" label="Close" onclick={onclose} />
      </div>
    {/if}
    <label class="search">
      <Icon name="search" size={15} />
      <input
        bind:this={search}
        bind:value={query}
        oninput={find}
        type="text"
        {placeholder}
        aria-label={placeholder}
        role="combobox"
        aria-expanded="true"
        aria-controls="past-list"
        aria-activedescendant={items.length > 0 ? `past-${cursor}` : undefined}
        spellcheck="false"
        autocomplete="off"
      />
    </label>
  </header>
  {#if problem}<p class="error problem">{problem}</p>{/if}
  <Fades bind:text={problem} />
  <div class="scroll" id="past-list" role="listbox" aria-label={title ?? placeholder} aria-multiselectable={!!ticked} bind:this={listing}>
    {#each runs as run (run.heading)}
      <h2>{run.heading}</h2>
      {#each run.notes as item (key(item))}
        {@const index = items.indexOf(item)}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          class="row"
          id="past-{index}"
          role="option"
          tabindex="-1"
          aria-selected={ticked ? ticked(item) : cursor === index}
          data-pick={cursor === index}
          onmousemove={(event) => (event.movementX || event.movementY) && (cursor = index) /* Chromium also sends one when rows move under a parked pointer */}
          onclick={(event) => onclick(event, index)}
        >
          {#if ticked}<span class="box" class:on={ticked(item)} aria-hidden="true">{#if ticked(item)}<Icon name="check" size={12} />{/if}</span>{/if}
          <div class="body">{@render row(item, index)}</div>
          {#if acts && !ticked}<div class="acts">{@render acts(item, index)}</div>{/if}
        </div>
      {/each}
    {/each}
    {#if loaded && items.length === 0}
      <Empty {icon} title={query ? nothing : none.title} hint={query ? "" : none.hint} />
    {/if}
  </div>
  <footer>{@render foot()}</footer>
</section>

<style>
  .past {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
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
  header.bare {
    padding-top: 4px;
    --wails-draggable: no-drag;
  }
  header :global(button),
  .search {
    --wails-draggable: no-drag;
  }
  .title {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  h1 {
    flex: 1;
    margin: 0;
    font: 620 var(--t-xl)/1 var(--sans);
    letter-spacing: -0.01em;
  }
  .badge {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    margin-right: 2px;
    border-radius: var(--r-round);
    background: color-mix(in srgb, var(--chrome) 16%, transparent);
    color: var(--chrome);
  }
  .search {
    display: flex;
    align-items: center;
    gap: 9px;
    height: 36px;
    padding: 0 14px;
    border: 1px solid var(--line);
    border-radius: var(--r-pill);
    background: var(--tile);
    color: var(--text-3);
    transition: border-color var(--fast);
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
    font: 450 var(--t-l)/1 var(--sans);
  }
  .problem {
    padding: 8px 18px 0;
  }
  .scroll {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 4px;
    min-height: 0;
    padding: 2px 12px 14px;
    overflow-y: auto;
  }
  h2 {
    margin: 14px 6px 4px;
    color: var(--text-3);
    font: 620 var(--t-s)/1.2 var(--sans);
  }
  .row {
    position: relative;
    display: flex;
    flex: none;
    gap: 12px;
    padding: 10px 14px;
    border-radius: var(--r-l);
    background: var(--tile);
    cursor: pointer;
    transition: background-color var(--fast);
  }
  .row[data-pick="true"] {
    background: var(--lift);
  }
  .body {
    flex: 1;
    min-width: 0;
  }
  /* The tick box while selecting: it fills with the accent. */
  .box {
    display: grid;
    flex: none;
    place-items: center;
    width: 18px;
    height: 18px;
    margin-top: 1px;
    box-sizing: border-box;
    border: 1.5px solid var(--text-3);
    border-radius: var(--r-round);
    color: var(--on-chrome);
  }
  .box.on {
    border-color: var(--chrome);
    background: var(--chrome);
  }
  .acts {
    position: absolute;
    top: 6px;
    right: 6px;
    display: flex;
    gap: 2px;
    opacity: 0;
    transition: opacity var(--fast);
  }
  .row[data-pick="true"] .acts,
  .acts:focus-within {
    opacity: 1;
  }
  .acts :global(button) {
    display: grid;
    place-items: center;
    min-width: 28px;
    height: 28px;
    padding: 0 8px;
    border: 0;
    border-radius: var(--r-pill);
    background: transparent;
    color: var(--text-2);
    font: 620 var(--t-s)/1 var(--sans);
    cursor: pointer;
    transition: background-color var(--fast), color var(--fast);
  }
  .acts :global(button:hover) {
    background: var(--tile);
    color: var(--text);
  }
  .acts :global(button.drop:hover),
  .acts :global(button.sure) {
    color: var(--danger);
  }
  footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 44px;
    box-sizing: border-box;
    padding: 5px 12px 5px 18px;
    border-top: 1px solid var(--line);
    color: var(--text-3);
    font-size: var(--t-s);
    font-variant-numeric: tabular-nums;
  }
  footer :global(.asking) {
    color: var(--text);
  }
  footer :global(.choices) {
    display: flex;
    gap: 4px;
  }
</style>
