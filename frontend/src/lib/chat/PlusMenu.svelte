<script lang="ts">
  import { tick } from "svelte";
  import Icon from "../Icon.svelte";
  import RoundButton from "../RoundButton.svelte";
  import type { ToolGroup } from "../../../bindings/omni/internal/chat";
  import { toolGlyph, toolHint } from "./chat";

  interface Props {
    open: boolean;
    thinking: boolean;
    web: boolean;
    /** The groups of tools on this computer the model may be given. */
    tools?: ToolGroup[];
    disabled?: boolean;
    onthinking: () => void;
    onweb: () => void;
    ontool: (group: ToolGroup) => void;
  }
  let { open = $bindable(), thinking, web, tools = [], disabled = false, onthinking, onweb, ontool }: Props = $props();

  let root = $state<HTMLDivElement | undefined>();
  let first = $state<HTMLButtonElement | undefined>();

  // Opening moves the keyboard into the menu, so Tab and Enter work in it.
  $effect(() => {
    if (open) tick().then(() => first?.focus());
  });

  function outside(event: PointerEvent) {
    if (open && root && !root.contains(event.target as Node)) open = false;
  }

  // Tab out of the menu closes it, as a click outside does.
  function leaving(event: FocusEvent) {
    if (open && root && !root.contains(event.relatedTarget as Node | null)) open = false;
  }
</script>

<svelte:window onpointerdown={outside} />

<div class="wrap" bind:this={root} onfocusout={leaving}>
  <RoundButton
    icon="plus"
    look="tile"
    label="Tools"
    title="Think, search the web, use your files and scripts"
    pressed={open}
    {disabled}
    onclick={() => (open = !open)}
  />
  {#if open}
    <div class="menu" role="group" aria-label="Tools">
      <button bind:this={first} type="button" aria-pressed={thinking} class="item" onclick={onthinking}>
        <span class="glyph"><Icon name="brain" size={18} /></span>
        <span class="words"><span class="name">Think</span><span class="hint">Reason before answering. Slower, sometimes better.</span></span>
        <span class="switch" class:on={thinking} aria-hidden="true"></span>
      </button>
      <button type="button" aria-pressed={web} class="item" onclick={onweb}>
        <span class="glyph"><Icon name="web" size={18} /></span>
        <span class="words"><span class="name">Search the web</span><span class="hint">Looks things up online. The words it searches for go to DuckDuckGo or Wikipedia.</span></span>
        <span class="switch" class:on={web} aria-hidden="true"></span>
      </button>
      {#each tools as tool (tool.group)}
        <button type="button" aria-pressed={tool.on} class="item" onclick={() => ontool(tool)}>
          <span class="glyph"><Icon name={toolGlyph(tool.group)} size={18} /></span>
          <span class="words"><span class="name">{tool.title}</span><span class="hint">{toolHint(tool)}</span></span>
          <span class="switch" class:on={tool.on} aria-hidden="true"></span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .wrap {
    position: relative;
    flex: none;
  }
  .menu {
    position: absolute;
    bottom: calc(100% + 12px);
    left: -2px;
    z-index: 6;
    width: 292px;
    max-height: min(420px, calc(100vh - 140px));
    overflow-y: auto;
    padding: 5px;
    border: 1px solid var(--line);
    border-radius: var(--r-xl);
    background: var(--menu);
    box-shadow: 0 12px 34px rgba(0, 0, 0, 0.6);
  }
  .item {
    display: flex;
    align-items: center;
    gap: 11px;
    width: 100%;
    padding: 9px 10px;
    border: 0;
    border-radius: var(--r-l);
    background: none;
    color: var(--text);
    text-align: left;
    cursor: pointer;
    --wails-draggable: no-drag;
  }
  .item:hover,
  .item:focus-visible {
    background: var(--lift);
    outline: 0;
  }
  .glyph {
    flex: none;
    display: grid;
    place-items: center;
    width: 30px;
    height: 30px;
    border-radius: var(--r-round);
    background: var(--tile);
    color: var(--text-2);
  }
  .words {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .name {
    font: 540 var(--t-l)/1.2 var(--sans);
  }
  .hint {
    color: var(--text-3);
    font: 450 var(--t-s)/1.35 var(--read);
  }
  .switch {
    flex: none;
    position: relative;
    width: 30px;
    height: 18px;
    border-radius: var(--r-pill);
    background: var(--lift);
    transition: background-color var(--fast);
  }
  .switch::after {
    content: "";
    position: absolute;
    top: 3px;
    left: 3px;
    width: 12px;
    height: 12px;
    border-radius: var(--r-round);
    background: var(--text-2);
    transition: transform var(--fast), background-color var(--fast);
  }
  .switch.on {
    background: var(--chrome);
  }
  .switch.on::after {
    background: var(--on-chrome);
    transform: translateX(12px);
  }
  @media (prefers-reduced-motion: reduce) {
    .switch,
    .switch::after {
      transition: none;
    }
  }
</style>
