<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { clock } from "./lib/format";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it. The window is cloaked by Go
  // when there is nothing to show (cmd/omni/dictation.go), so this page only draws what the phase is.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Text: string; Message: string };

  const BARS = 18;
  const quiet = () => Array<number>(BARS).fill(0);

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let levels = $state<number[]>(quiet());
  let started = 0;
  let elapsed = $state(0);
  let tick: ReturnType<typeof setInterval> | undefined;

  function show(st: Status) {
    if (st.Phase === "listening" && st.Level > 0) {
      // Loudness is the packet's RMS scaled up; a square root spreads quiet speech over more of the bar's height.
      levels = [...levels.slice(1), Math.min(1, Math.sqrt(st.Level))];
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

  const shape = $derived(phase === "done" ? "dot" : message ? "wide" : phase === "idle" ? "gone" : "wave");
</script>

<div class="stage">
  <div class="pill {shape}" class:failed={phase === "failed"} class:writing={phase === "transcribing"} role="status" aria-live="polite">
    {#if shape === "wave"}
      <span class="wave" aria-label={phase === "listening" ? "Listening" : "Writing it down"}>
        {#each levels as level, i (i)}
          <span class="bar" style:transform={phase === "listening" ? `scaleY(${0.12 + level * 0.88})` : undefined} style:animation-delay="{i * 45}ms"></span>
        {/each}
      </span>
      <span class="time" aria-hidden="true">{clock(elapsed)}</span>
    {:else if shape === "dot"}
      <svg class="check" viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-label="Pasted"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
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
    padding-bottom: 14px;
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
      0 6px 18px rgba(0, 0, 0, 0.4);
    color: var(--text);
    transition:
      width 260ms var(--ease),
      padding 260ms var(--ease),
      opacity 160ms ease;
  }
  .pill.wave {
    width: 178px;
    animation: rise 200ms var(--ease) backwards;
  }
  .pill.dot {
    width: 38px;
    padding: 0;
    justify-content: center;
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
    background: var(--text);
    transform-origin: center;
    transition: transform 110ms ease-out;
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
