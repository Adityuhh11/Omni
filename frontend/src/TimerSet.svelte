<script lang="ts">
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { Service as Timer } from "../bindings/omni/internal/timer";
  import type { Choices } from "../bindings/omni/internal/timer";
  import Card from "./lib/Card.svelte";
  import Corona from "./lib/Corona.svelte";
  import DotText from "./lib/DotText.svelte";
  import FlipClock from "./lib/FlipClock.svelte";
  import Icon from "./lib/Icon.svelte";
  import RoundButton from "./lib/RoundButton.svelte";
  import "./lib/settings/forms.css";
  import { look } from "./lib/look.svelte";
  import { shown, turn, type as typeDigit, type Unit } from "./lib/timerset";

  const KINDS = [
    { id: "countdown", label: "Countdown" },
    { id: "focus", label: "Focus" },
    { id: "pomodoro", label: "Pomodoro" },
  ] as const;
  const PLACES: { unit: Unit; name: string; max: number }[] = [
    { unit: 60, name: "Minutes", max: 99 },
    { unit: 1, name: "Seconds", max: 59 },
  ];
  const DRAG = 14; // pixels a pointer moves for one step
  const WHEEL = 60; // a notch of a mouse wheel is 100 or 120; a touchpad sends many small ones

  let kind = $state<(typeof KINDS)[number]["id"]>("countdown");
  let choices = $state<Choices | null>(null);
  let seconds = $state(25 * 60);
  let label = $state("");
  let replaces = $state(false);
  let problem = $state("");

  // A pomodoro's lengths are the settings', so its clock only shows them.
  const fixed = $derived(kind === "pomodoro");
  const length = $derived(fixed ? (choices?.Focus ?? 25) * 60 : seconds);
  // Eclipse: the clock stands in a dark disc, and the light round it reaches as far as the time does round an hour.
  let clockWidth = $state(0);
  let clockHeight = $state(0);
  const eclipse = $derived(look.style === "eclipse");
  const disc = $derived(Math.round(Math.min(clockHeight * 0.8, clockWidth * 0.7)));
  const pad = (n: number) => String(n).padStart(2, "0");
  const about = $derived.by(() => {
    if (kind === "focus") return "The sites and apps you listed in Settings stay away until it ends";
    if (kind === "pomodoro" && choices)
      return `${choices.Rounds} times ${choices.Focus} min of focus with ${choices.ShortBreak} min breaks, then ${choices.LongBreak} min off`;
    return "";
  });

  async function start() {
    if (length === 0) return;
    try {
      if (kind === "pomodoro") await Timer.StartPomodoro();
      else if (kind === "focus") await Timer.StartFocus(seconds);
      else await Timer.Start(seconds, label.trim());
      Window.Close();
    } catch (error) {
      problem = String((error as Error)?.message ?? error);
    }
  }

  const step = (unit: Unit, by: number) => !fixed && (seconds = turn(seconds, unit, by));

  function onkeydown(event: KeyboardEvent, unit: Unit) {
    const by = { ArrowUp: 1, ArrowDown: -1, PageUp: 5, PageDown: -5 }[event.key];
    if (by) step(unit, by);
    else if (/^[0-9]$/.test(event.key) && !fixed) seconds = typeDigit(seconds, unit, Number(event.key));
    else return;
    event.preventDefault();
  }

  let rolled = 0;
  function onwheel(event: WheelEvent, unit: Unit) {
    rolled -= event.deltaY;
    const by = Math.trunc(rolled / WHEEL);
    if (by === 0) return;
    rolled = 0;
    step(unit, Math.sign(by));
  }

  let held: { y: number; from: number } | null = null;
  function ondown(event: PointerEvent) {
    (event.currentTarget as Element).setPointerCapture(event.pointerId);
    held = { y: event.clientY, from: seconds };
  }
  function onmove(event: PointerEvent, unit: Unit) {
    if (held && !fixed) seconds = turn(held.from, unit, Math.round((held.y - event.clientY) / DRAG));
  }

  function onWindowKey(event: KeyboardEvent) {
    if (event.key === "Escape") Window.Close();
    else if (event.key === "Enter" && !(event.target as Element).closest("button")) start();
  }

  onMount(() => {
    document.documentElement.dataset.surface = "card";
    Promise.all([Timer.Choices(), Timer.State()]).then(
      ([c, state]) => ((choices = c), (replaces = state.Active)),
      (error) => (problem = String(error?.message ?? error)),
    );
  });
</script>

<svelte:window onkeydown={onWindowKey} />

<Card>
  <main>
    <header>
      <span class="badge" aria-hidden="true"><Icon name="timer" size={16} /></span>
      <h1><DotText text="Set a timer" field /></h1>
      <RoundButton icon="close" label="Close" onclick={() => Window.Close()} />
    </header>

    <div class="kinds" role="radiogroup" aria-label="Kind of timer">
      {#each KINDS as k (k.id)}
        <button type="button" role="radio" aria-checked={kind === k.id} data-pick={kind === k.id} onclick={() => (kind = k.id)}>{k.label}</button>
      {/each}
    </div>

    <div class="clock" class:fixed bind:clientWidth={clockWidth} bind:clientHeight={clockHeight} style:--h={eclipse ? `${disc * 0.34}px` : null}>
      {#if eclipse && disc > 0}<Corona width={disc} height={disc} radius={disc / 2} reach={36} level={0.3} arc={Math.min(1, length / 3600)} running />{/if}
      {#each PLACES as { unit, name, max }, i (unit)}
        {#if i > 0}<span class="colon" aria-hidden="true"><i></i><i></i></span>{/if}
        <div
          class="place"
          role="spinbutton"
          tabindex={fixed ? -1 : 0}
          aria-label={name}
          aria-valuemin="0"
          aria-valuemax={max}
          aria-valuenow={shown(length, unit)}
          aria-disabled={fixed}
          onkeydown={(event) => onkeydown(event, unit)}
          onwheel={(event) => onwheel(event, unit)}
          onpointerdown={ondown}
          onpointermove={(event) => onmove(event, unit)}
          onpointerup={() => (held = null)}
          onpointercancel={() => (held = null)}
        >
          <FlipClock text={pad(shown(length, unit))} />
        </div>
      {/each}
    </div>

    <div class="under">
      {#if fixed}
        <p>{about}</p>
      {:else}
        <div class="presets">
          {#each choices?.Presets ?? [] as minutes (minutes)}
            <button type="button" class="chip" aria-pressed={seconds === minutes * 60} data-pick={seconds === minutes * 60} onclick={() => (seconds = minutes * 60)}>{minutes} min</button>
          {/each}
        </div>
        {#if about}<p>{about}</p>{/if}
      {/if}
    </div>

    <footer>
      {#if problem}
        <p class="error">{problem}</p>
      {:else if kind === "countdown"}
        <input type="text" bind:value={label} placeholder="Name it (optional)" aria-label="Name" maxlength="60" spellcheck="false" autocomplete="off" />
      {/if}
      {#if replaces}<span class="note">Replaces the one running</span>{/if}
      <button type="button" class="btn primary" disabled={length === 0} onclick={start}>Start</button>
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
    user-select: none;
  }
  header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 14px 14px 12px 18px;
    --wails-draggable: drag;
  }
  header :global(button) {
    --wails-draggable: no-drag;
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
    border-radius: var(--r-round);
    background: color-mix(in srgb, var(--chrome) 16%, transparent);
    color: var(--chrome);
  }
  .kinds {
    display: flex;
    align-self: center;
    gap: 2px;
    padding: 3px;
    border-radius: var(--r-pill);
    background: var(--tile);
  }
  .kinds button,
  .chip {
    height: 30px;
    padding: 0 14px;
    border: 0;
    border-radius: var(--r-pill);
    background: transparent;
    color: var(--text-2);
    font: 540 var(--t-m)/1 var(--sans);
    cursor: pointer;
    transition: background-color var(--fast), color var(--fast);
  }
  .chip {
    background: var(--tile);
  }
  .kinds button:hover,
  .chip:hover {
    color: var(--text);
  }
  .kinds button[data-pick="true"],
  .chip[data-pick="true"] {
    background: var(--lift);
    color: var(--text);
  }
  .clock {
    --h: clamp(104px, 23vw, 168px);
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    gap: calc(var(--h) * 0.06);
    min-height: 0;
  }
  .place {
    border-radius: calc(var(--h) * 0.1);
    cursor: ns-resize;
    touch-action: none;
  }
  .fixed .place {
    cursor: default;
  }
  .place:focus-visible {
    outline: 2px solid var(--chrome);
    outline-offset: 5px;
  }
  .colon {
    display: grid;
    gap: calc(var(--h) * 0.18);
    margin: 0 calc(var(--h) * (var(--colon, 0.14) - 0.1));
  }
  .colon i {
    width: calc(var(--h) * var(--colon-dot, 0.075));
    aspect-ratio: 1;
    border-radius: 50%;
    background: var(--leaf-ink);
  }
  .under {
    display: grid;
    gap: 10px;
    justify-items: center;
    align-content: start;
    min-height: 66px;
    padding: 0 24px 12px;
  }
  .under p {
    margin: 0;
    color: var(--text-2);
    font-size: var(--t-m);
    text-align: center;
  }
  .presets {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 6px;
  }
  footer {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 12px;
    padding: 12px 14px 12px 18px;
    border-top: 1px solid var(--line);
  }
  footer input[type="text"],
  footer .error {
    flex: 1;
    min-width: 0;
    margin: 0;
  }
  .note {
    color: var(--text-3);
    font-size: var(--t-s);
  }
</style>
