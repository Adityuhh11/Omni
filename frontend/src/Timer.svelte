<script lang="ts">
  import { onMount } from "svelte";
  import { Service as Timer } from "../bindings/omni/internal/timer";
  import type { State } from "../bindings/omni/internal/timer";
  import Corona from "./lib/Corona.svelte";
  import FlipClock from "./lib/FlipClock.svelte";
  import ProgressBar from "./lib/ProgressBar.svelte";
  import { clock } from "./lib/format";
  import { glass } from "./lib/glass";
  import { look } from "./lib/look.svelte";
  import Tank from "./lib/Tank.svelte";

  const POLL_MS = 250;

  let state = $state<State | null>(null);

  const progress = $derived(state && state.Total > 0 ? 1 - state.Remaining / state.Total : 0);
  // Where the moon is now, to the millisecond: the state is read four times a second, and time goes on in between.
  let readAt = 0;
  const moon = () => {
    if (!state || state.Finished || state.Total <= 0) return state?.Finished ? 1 : 0;
    const left = state.LeftMS - (state.Running ? performance.now() - readAt : 0);
    return Math.min(1, Math.max(0, 1 - left / (state.Total * 1000)));
  };
  const eclipse = $derived(look.style === "eclipse");
  const loud = $derived(look.style === "loud");
  const heading = $derived.by(() => {
    if (!state) return "";
    if (state.Finished) return state.Phase === "countdown" ? "Time’s up" : state.Next ? "Done" : "All done";
    return clock(state.Remaining);
  });
  // The clock ends on a word of its own, and gets smaller when it has an hour to show.
  const face = $derived(state?.Finished ? "DONE" : clock(state?.Remaining ?? 0));
  const caption = $derived.by(() => {
    if (!state) return "";
    if (state.Finished) return state.Next ? state.Label : `${heading} · ${state.Label}`; // the clock says DONE already
    const round = state.Rounds > 0 && state.Phase === "focus" ? ` · ${state.Round} of ${state.Rounds}` : "";
    if (state.Paused && eclipse) return "Paused"; // the sun takes the room of the rest
    const where = state.Paused ? "Paused · " : "";
    return `${where}${state.Label}${round}`;
  });

  async function refresh() {
    try {
      const next = await Timer.State();
      readAt = performance.now();
      state = next;
    } catch {
      // the program is closing the window; the next look finds nothing to show
    }
  }

  onMount(() => {
    refresh();
    const id = setInterval(refresh, POLL_MS);
    return () => clearInterval(id);
  });
</script>

{#if state?.Active}
  <div class="timer" use:glass class:eclipse class:loud class:last={state.Running && state.Remaining <= 60} class:finished={state.Finished} class:paused={state.Paused} role="timer" aria-label="{state.Label}, {heading}">
    {#if eclipse}<span class="sun" aria-hidden="true"><Corona width={116} height={116} radius={58} reach={44} {moon} running={!state.Paused} /></span>{/if}
    <div class="top">
      <span class="time" style:--h="{face.length > 5 ? (eclipse ? 34 : 35) : 44}px">{#if loud}<Tank text={face} left={state.Finished ? 1 : 1 - progress} still={!state.Running} />{:else}<FlipClock text={face} />{/if}</span>
      <div class="buttons">
        {#if state.Finished}
          {#if state.Next}
            <button type="button" class="next" title="Start {state.Next.toLowerCase()}" onclick={() => Timer.Skip()}>Next</button>
          {/if}
        {:else}
          <button type="button" onclick={() => (state?.Paused ? Timer.Resume() : Timer.Pause())} aria-label={state.Paused ? "Resume" : "Pause"} title={state.Paused ? "Resume" : "Pause"}>
            {#if state.Paused}
              <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M8 5.5v13l11-6.5z" /></svg>
            {:else}
              <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M7 5h3.5v14H7zM13.5 5H17v14h-3.5z" /></svg>
            {/if}
          </button>
          {#if state.Next}
            <button type="button" onclick={() => Timer.Skip()} aria-label="Skip to {state.Next}" title="Skip to {state.Next.toLowerCase()}">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M6 5.5v13l9-6.5zM16.5 5H19v14h-2.5z" /></svg>
            </button>
          {/if}
        {/if}
        <button type="button" onclick={() => Timer.Stop()} aria-label={state.Finished ? "Dismiss" : "Stop"} title={state.Finished ? "Dismiss" : "Stop"}>
          <svg class="line-icon" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-linecap="round"><path d="M7 7l10 10M17 7L7 17" /></svg>
        </button>
      </div>
    </div>
    <div class="caption">{caption}</div>
    {#if !eclipse && !loud}<div><ProgressBar percent={Math.round((state.Finished ? 1 : progress) * 1000) / 10} label="Progress" /></div>{/if}
  </div>
{/if}

<style>
  .timer {
    box-sizing: border-box;
    width: 100vw;
    height: 100vh;
    padding: 12px 14px 12px 18px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    border-radius: var(--r-card);
    background: var(--glass);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) var(--card-rim), transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--ink) var(--card-edge), transparent);
    color: var(--text);
    --wails-draggable: drag; /* the window is moved by holding it anywhere but on a button */
    user-select: none;
  }
  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  /* Eclipse: a sun half out of sight at the left, the moon crossing it as the time goes; the clock and the buttons beside it. */
  .eclipse {
    display: grid;
    position: relative;
    grid-template-columns: minmax(0, 1fr) auto;
    align-content: center;
    align-items: center;
    gap: 2px 6px;
    padding: 6px 12px 6px 92px;
    overflow: hidden;
  }
  .eclipse .top {
    display: contents;
  }
  .eclipse .time {
    grid-column: 1 / -1;
  }
  .eclipse .caption {
    order: 1;
  }
  .eclipse .buttons {
    order: 2;
  }
  .sun {
    position: absolute;
    top: 50%;
    left: 12px;
  }
  /* Loud: the digits are the window. */
  .loud {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-content: center;
    align-items: center;
    gap: 3px 6px;
    padding: 6px 14px 4px;
  }
  .loud .top {
    display: contents;
  }
  .loud .time {
    --wide: calc(100vw - 28px);
    grid-column: 1 / -1;
  }
  .loud .caption {
    order: 1;
  }
  .loud .buttons {
    order: 2;
  }
  .loud button {
    height: 26px;
  }
  /* The last minute, and the end, are the accent's. */
  .loud:is(.last, .finished) {
    --leaf-ink: var(--accent);
  }
  .paused .time {
    opacity: 0.55;
  }
  .caption {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text-2);
    font: 540 var(--t-s)/1.2 var(--sans);
  }
  .buttons {
    display: flex;
    align-items: center;
    gap: 2px;
    --wails-draggable: no-drag;
  }
  button {
    display: grid;
    place-items: center;
    min-width: 30px;
    height: 30px;
    padding: 0;
    border: 0;
    border-radius: var(--r-pill);
    background: transparent;
    color: var(--text-2);
    cursor: pointer;
    transition: background-color var(--fast), color var(--fast);
    --wails-draggable: no-drag;
  }
  button:hover {
    background: var(--lift);
    color: var(--text);
  }
  button:active {
    background: var(--tile);
  }
  button:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: 1px;
  }
  .next {
    padding: 0 12px;
    white-space: nowrap;
    background: var(--chrome);
    color: var(--on-chrome);
    font: 620 var(--t-s)/1 var(--sans);
  }
  .next:hover {
    background: var(--chrome-hot);
    color: var(--on-chrome);
  }
  /* A finished period pulses its edge until it is dismissed; reduced motion holds it still (theme.css). */
  .finished:not(.eclipse, .loud) {
    animation: pulse 1.4s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      box-shadow:
        inset 0 1px 0 color-mix(in srgb, var(--ink) 30%, transparent),
        inset 0 0 0 2px color-mix(in srgb, var(--chrome) 75%, transparent);
    }
  }
</style>
