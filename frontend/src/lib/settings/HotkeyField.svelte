<script lang="ts">
  import { Events } from "@wailsio/runtime";
  import { capture } from "../accelerator";
  import { keycaps } from "../keycaps";

  interface Props {
    /** The hotkey as it is now; "" means there is none. */
    value: string;
    /** The id of the element that names this field. */
    labelId: string;
    /** What a Reset button puts back; no button when it is empty. */
    defaultValue?: string;
    /** Whether the hotkey may be turned off (a "Turn off" button). */
    clearable?: boolean;
    /** Saves a new hotkey and returns why it was refused, or "" when it worked. */
    onsave: (accelerator: string) => Promise<string>;
    /**
     * Listens for the keys in Go instead of the page (dictation's key: a modifier alone, Win, left and right apart): the chord,
     * "" for none, or why it cannot be one. `cancel` ends it when the field loses the focus.
     */
    record?: () => Promise<{ Chord: string; Error: string }>;
    cancel?: () => void;
  }
  let { value, labelId, defaultValue = "", clearable = false, onsave, record, cancel }: Props = $props();

  // The field starts from the hotkey as it was when the page opened and then owns what it shows.
  // svelte-ignore state_referenced_locally
  let shown = $state(value);
  let capturing = $state(false);
  let hint = $state("");
  let error = $state("");

  async function commit(accelerator: string) {
    error = await onsave(accelerator);
    if (error === "") shown = accelerator;
  }

  // The page gets no keydown for Alt+Space (Windows takes it as the system-menu key); Go reports it.
  $effect(() =>
    Events.On("hotkey:alt-space", (e) => {
      if (!capturing) return;
      capturing = false;
      hint = "";
      commit(e.data as string);
    }),
  );

  let button: HTMLButtonElement;

  // Safari's engine (a Mac's web view) does not focus a button when it is clicked, so the key presses would go to the page
  // body and neither the combination nor Esc would ever reach the field: take the focus by hand.
  async function startCapture() {
    if (capturing) return;
    capturing = true;
    hint = "";
    error = "";
    button.focus();
    if (!record) return;
    const got = await record();
    capturing = false;
    if (got.Error) error = got.Error;
    else if (got.Chord) commit(got.Chord);
  }

  function onBlur() {
    if (capturing && record) cancel?.();
    else capturing = false;
  }

  function onKeydown(e: KeyboardEvent) {
    if (capturing && record) return; // Go has the keyboard
    if (!capturing) {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        startCapture();
      }
      return;
    }
    e.preventDefault();
    e.stopPropagation();
    if (e.code === "Escape" && !e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey) {
      capturing = false;
      hint = "";
      return;
    }
    const got = capture(e);
    if (got === null) return; // only modifiers so far
    if ("hint" in got) {
      hint = got.hint;
      return;
    }
    capturing = false;
    hint = "";
    commit(got.accelerator);
  }
</script>

<div class="keyrow">
  <button type="button" class="keys" bind:this={button} aria-labelledby={labelId} onclick={startCapture} onkeydown={onKeydown} onblur={onBlur}>
    {#if capturing}
      <span class="prompt">{record ? "Hold the keys, then let go. Esc cancels." : "Press the new combination. Esc cancels."}</span>
    {:else if shown === ""}
      <span class="none">Not set</span>
      <span class="change">Set</span>
    {:else}
      {#each keycaps(shown) as part (part)}<kbd>{part}</kbd>{/each}
      <span class="change">Change</span>
    {/if}
  </button>
  {#if defaultValue && shown !== defaultValue}
    <button type="button" class="btn quiet" onclick={() => commit(defaultValue)}>Reset to {defaultValue}</button>
  {/if}
  {#if clearable && shown !== ""}
    <button type="button" class="btn quiet" onclick={() => commit("")}>Turn off</button>
  {/if}
</div>
{#if hint}<p class="help">{hint}</p>{/if}
{#if error}<p class="error">{error}</p>{/if}

<style>
  .keyrow {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .keys {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-height: 40px;
    padding: 6px 12px;
    border: 1px solid var(--line);
    border-radius: var(--r-m);
    background: var(--tile);
    color: var(--text-2);
    font: 450 var(--t-m)/1 var(--sans);
    cursor: pointer;
  }
  .keys {
    transition: background-color var(--fast), border-color var(--fast);
  }
  .keys:hover {
    background: var(--lift);
  }
  .keys:active {
    background: var(--tile);
  }
  .keys:has(.prompt) {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
  }
  .change {
    margin-left: 8px;
    color: var(--text-3);
    font-size: var(--t-s);
  }
  .prompt {
    color: var(--text);
  }
  .none {
    color: var(--text-3);
  }
</style>
