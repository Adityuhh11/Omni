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
      <span class="orb" aria-hidden="true"></span>
      <span class="wave" aria-label={phase === "listening" ? "Listening" : "Writing it down"}>
        {#each levels as level, i (i)}
          <span class="bar" style:transform="scaleY({phase === "listening" ? 0.12 + level * 0.88 : 0.12})"></span>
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
    padding: 0 14px 0 13px;
    overflow: hidden;
    border-radius: 19px;
    background: color-mix(in srgb, var(--plate) 92%, transparent);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 9%, transparent),
      0 8px 24px rgba(0, 0, 0, 0.45),
      0 0 0 1px rgba(0, 0, 0, 0.5);
    color: var(--text);
    transition:
      width 260ms var(--ease),
      padding 260ms var(--ease),
      opacity 160ms ease;
  }
  .pill.wave {
    width: 196px;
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
  /* The accent orb breathes while listening and holds still while the words are written down. */
  .orb {
    position: relative;
    flex: none;
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: var(--chrome);
    box-shadow: 0 0 10px color-mix(in srgb, var(--chrome) 70%, transparent);
  }
  .orb::after {
    content: "";
    position: absolute;
    inset: -5px;
    border-radius: 50%;
    border: 1.5px solid color-mix(in srgb, var(--chrome) 55%, transparent);
    animation: halo 1.4s ease-out infinite;
  }
  .writing .orb::after {
    animation: none;
    opacity: 0;
  }
  @keyframes halo {
    from {
      transform: scale(0.6);
      opacity: 1;
    }
    to {
      transform: scale(1.5);
      opacity: 0;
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
    background: linear-gradient(to bottom, var(--text), color-mix(in srgb, var(--text) 55%, transparent));
    transform-origin: center;
    transition: transform 110ms ease-out;
  }
  /* Writing: the bars lie down into a line and a light runs along it. */
  .writing .bar {
    transition: transform 220ms var(--ease);
    background: color-mix(in srgb, var(--text) 45%, transparent);
  }
  .writing .wave::after {
    content: "";
    position: absolute;
    inset: 0 auto 0 0;
    width: 40%;
    background: linear-gradient(90deg, transparent, color-mix(in srgb, var(--chrome) 85%, transparent), transparent);
    mix-blend-mode: screen;
    animation: sweep 0.9s ease-in-out infinite;
  }
  @keyframes sweep {
    from {
      transform: translateX(-100%);
    }
    to {
      transform: translateX(250%);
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
    .orb::after,
    .writing .wave::after {
      animation: none;
    }
  }
</style>
