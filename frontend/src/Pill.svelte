<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { clock } from "./lib/format";
  import { wordCount } from "./lib/dictation";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it. The window is cloaked by Go
  // when there is nothing to show (cmd/omni/dictation.go), so this page only draws what the phase is.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Text: string; Message: string };

  // Half the waveform: the newest loudness is in the middle and older ones move out to both ends, mirrored.
  const HALF = 9;
  const quiet = () => Array<number>(HALF).fill(0);
  // A bell over the bars: a voice rises sharply in the middle and dies out toward both ends, like a sound wave.
  const bell = Array.from({ length: 2 * HALF - 1 }, (_, i) => Math.exp(-(((i - (HALF - 1)) / 5) ** 2)));

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let levels = $state<number[]>(quiet()); // newest first
  let words = $state(0);
  let started = 0;
  let elapsed = $state(0);
  let tick: ReturnType<typeof setInterval> | undefined;

  function show(st: Status) {
    if (st.Phase === "listening" && st.Level > 0) {
      // Loudness is the packet's RMS scaled up; a square root spreads quiet speech over more of the bar's height.
      levels = [Math.min(1, Math.sqrt(st.Level)), ...levels.slice(0, HALF - 1)];
      return;
    }
    if (st.Phase === "listening" && phase !== "listening") {
      levels = quiet();
      started = Date.now();
      elapsed = 0;
      clearInterval(tick);
      tick = setInterval(() => (elapsed = (Date.now() - started) / 1000), 250);
    }
    if (st.Phase !== "listening") clearInterval(tick);
    if (st.Phase === "done") words = wordCount(st.Text);
    phase = st.Phase;
    message = st.Message;
  }

  onMount(() => {
    const off = Events.On("dictation:status", (e) => show(e.data as Status));
    return () => {
      off();
      clearInterval(tick);
    };
  });

  const shape = $derived(phase === "done" ? "done" : message ? "wide" : phase === "idle" ? "gone" : "wave");
  const bars = $derived([...levels.slice(1).reverse(), ...levels].map((level, i) => level * bell[i]));
  // How loud the voice is now, from the last few packets: the edge glows with it and is still in silence.
  const voice = $derived(phase === "listening" ? (levels[0] + levels[1] + levels[2]) / 3 : 0);
</script>

<div class="stage">
  <div class="pill {shape}" class:failed={phase === "failed"} class:writing={phase === "transcribing"} style:--voice={voice} role="status" aria-live="polite">
    {#if shape === "wave"}
      <span class="wave" aria-label={phase === "listening" ? "Listening" : "Writing it down"}>
        {#each bars as level, i (i)}
          <span
            class="bar"
            style:transform={phase === "listening" ? `scaleY(${0.1 + level * 0.9})` : undefined}
            style:--tint="{Math.round(level * 75)}%"
            style:animation-delay="{Math.abs(i - (HALF - 1)) * 60}ms"
          ></span>
        {/each}
      </span>
      <span class="time" aria-hidden="true">{clock(elapsed)}</span>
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
  .stage {
    position: fixed;
    inset: 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 38px; /* the shadow's room: the window is cut off 38 px below the capsule (settingsui/window.go) */
    pointer-events: none;
  }
  .pill {
    position: relative;
    display: flex;
    align-items: center;
    gap: 10px;
    height: 38px;
    box-sizing: border-box;
    padding: 0 14px 0 16px;
    overflow: hidden;
    border-radius: 19px;
    background: color-mix(in srgb, var(--plate) 92%, transparent);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 9%, transparent),
      0 6px 18px rgba(0, 0, 0, 0.4),
      0 0 calc(4px + var(--voice, 0) * 22px) color-mix(in srgb, var(--chrome) calc(var(--voice, 0) * 55%), transparent);
    color: var(--text);
    transition:
      width 260ms var(--ease),
      padding 260ms var(--ease),
      opacity 160ms ease,
      box-shadow 160ms linear;
  }
  .pill.wave {
    width: 178px;
    animation: rise 200ms var(--ease) backwards;
  }
  .pill.done {
    width: auto;
    gap: 7px;
    padding: 0 15px 0 12px;
  }
  .pill.wide {
    width: auto;
    max-width: calc(100vw - 40px); /* the shadow's room at the sides */
    padding: 0 16px 0 14px;
  }
  .pill.gone {
    width: 38px;
    opacity: 0;
  }
  .pill.failed {
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--danger) 50%, transparent),
      0 8px 24px rgba(0, 0, 0, 0.45);
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: translateY(10px) scale(0.94);
    }
  }
  .wave {
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: space-between;
    height: 22px;
  }
  .bar {
    width: 3px;
    height: 22px;
    border-radius: 2px;
    background: color-mix(in srgb, var(--chrome) var(--tint, 0%), var(--text));
    transform-origin: center;
    transition:
      transform 110ms ease-out,
      background-color 160ms linear;
  }
  /* Writing it down: the bars sink low and a soft ripple passes along them, left to right. */
  .writing .bar {
    transform: scaleY(0.14);
    animation: ripple 1.1s ease-in-out infinite;
  }
  @keyframes ripple {
    0%,
    100% {
      transform: scaleY(0.14);
      opacity: 0.45;
    }
    30% {
      transform: scaleY(0.38);
      opacity: 1;
    }
  }
  .time {
    flex: none;
    min-width: 30px;
    color: var(--text-3);
    font: 500 11px/1 var(--mono);
    font-variant-numeric: tabular-nums;
    text-align: right;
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
