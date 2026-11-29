<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { wordCount } from "./lib/dictation";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it. The window is cloaked by Go
  // when there is nothing to show (cmd/omni/dictation.go), so this page only draws what the phase is.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Text: string; Message: string };

  // Half the waveform: the newest loudness is in the middle and older ones move out to both ends, mirrored.
  const HALF = 13;
  const quiet = () => Array<number>(HALF).fill(0);
  // A bell over the bars: a voice rises sharply in the middle and dies out toward both ends, like a sound wave.
  const bell = Array.from({ length: 2 * HALF - 1 }, (_, i) => Math.exp(-(((i - (HALF - 1)) / 6) ** 2)));

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let levels = $state<number[]>(quiet()); // newest first
  let words = $state(0);

  function show(st: Status) {
    if (st.Phase === "listening" && st.Level > 0) {
      // Loudness is the packet's RMS scaled up; a square root spreads quiet speech over more of the wave's height.
      levels = [Math.min(1, Math.sqrt(st.Level)), ...levels.slice(0, HALF - 1)];
      return;
    }
    if (st.Phase === "listening" && phase !== "listening") levels = quiet();
    if (st.Phase === "done") words = wordCount(st.Text);
    phase = st.Phase;
    message = st.Message;
  }

  onMount(() => Events.On("dictation:status", (e) => show(e.data as Status)));

  const shape = $derived(phase === "done" ? "done" : message ? "wide" : phase === "idle" ? "gone" : "wave");
  // A bar's height: a steady row of small bumps (the wave at rest), which the voice lifts under the bell.
  const bars = $derived([...levels.slice(1).reverse(), ...levels].map((level, i) => 0.14 + 0.4 * bell[i] + 0.46 * level * bell[i]));
</script>

<!-- The wave has no capsule and no shadow: bars that melt into one blobby line, black with a hairline of white so it also shows on a dark screen. -->
<svg class="defs" width="0" height="0" aria-hidden="true">
  <filter id="melt" x="-5%" y="-50%" width="110%" height="200%" color-interpolation-filters="sRGB">
    <feGaussianBlur in="SourceGraphic" stdDeviation="2" />
    <feColorMatrix values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 24 -10" />
  </filter>
</svg>

<div class="stage">
  <div class="pill {shape}" class:failed={phase === "failed"} class:writing={phase === "transcribing"} role="status" aria-live="polite">
    {#if shape === "wave"}
      <span class="trace" aria-label={phase === "listening" ? "Listening" : "Writing it down"}>
        <span class="line"></span>
        {#each bars as level, i (i)}
          <span
            class="bar"
            style:transform={phase === "listening" ? `scaleY(${level})` : undefined}
            style:animation-delay="{Math.abs(i - (HALF - 1)) * 45}ms"
          ></span>
        {/each}
      </span>
    {:else if shape === "done"}
      <svg class="check" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
      <span class="count">{words} {words === 1 ? "word" : "words"}</span>
    {:else if shape === "wide"}
      <span class="sign" aria-hidden="true"></span>
      <span class="message">{message}</span>
    {/if}
  </div>
</div>

<style>
  .defs {
    position: absolute;
  }
  .stage {
    position: fixed;
    inset: 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 14px;
    pointer-events: none;
  }
  /* A result is words, so it keeps a flat plate to be read on; the wave is bare. */
  .pill {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    height: 38px;
    box-sizing: border-box;
    padding: 0 14px 0 16px;
    overflow: hidden;
    border-radius: 19px;
    background: color-mix(in srgb, var(--plate) 92%, transparent);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 9%, transparent);
    color: var(--text);
    transition:
      width 260ms var(--ease),
      padding 260ms var(--ease),
      opacity 160ms ease;
  }
  .pill.wave {
    width: 240px;
    padding: 0;
    overflow: visible;
    background: none;
    box-shadow: none;
    animation: rise 200ms var(--ease) backwards;
  }
  .pill.done {
    width: auto;
    gap: 7px;
    padding: 0 15px 0 12px;
  }
  .pill.wide {
    width: auto;
    max-width: calc(100vw - 28px);
    padding: 0 16px 0 14px;
  }
  .pill.gone {
    width: 38px;
    opacity: 0;
  }
  .pill.failed {
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--danger) 50%, transparent);
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: scale(0.94);
    }
  }
  /* The bars and the thin line under them are blurred together and cut hard again (#melt), which is what joins them into one wave. */
  .trace {
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: space-between;
    height: 34px;
    filter: url(#melt) drop-shadow(0 0 0.7px #fff) drop-shadow(0 0 0.7px #fff);
  }
  .line {
    position: absolute;
    left: 2%;
    right: 2%;
    height: 4px;
    border-radius: 2px;
    background: #0b0b10;
  }
  .bar {
    width: 5px;
    height: 34px;
    border-radius: 2px;
    background: #0b0b10;
    transform-origin: center;
    transition: transform 110ms ease-out;
  }
  /* Writing it down: the wave sinks low and a soft ripple passes along it, from the middle out. */
  .writing .bar {
    transform: scaleY(0.2);
    animation: ripple 1.1s ease-in-out infinite;
  }
  @keyframes ripple {
    0%,
    100% {
      transform: scaleY(0.2);
    }
    30% {
      transform: scaleY(0.5);
    }
  }
  .count {
    color: var(--text-2);
    font: 550 12px/1 var(--sans);
    font-variant-numeric: tabular-nums;
  }
  .check {
    color: var(--chrome);
    animation: pop 240ms var(--spring) backwards;
  }
  @keyframes pop {
    from {
      transform: scale(0.4);
      opacity: 0;
    }
  }
  .sign {
    flex: none;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--text-3);
  }
  .failed .sign {
    background: var(--danger);
  }
  .message {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 500 12.5px/1 var(--sans);
  }
  @media (prefers-reduced-motion: reduce) {
    .pill,
    .bar,
    .check {
      animation: none;
      transition: none;
    }
    .writing .bar {
      animation: none;
    }
  }
</style>
