<script lang="ts">
  import { onMount } from "svelte";
  import { fade } from "svelte/transition";
  import { Events } from "@wailsio/runtime";
  import Corona from "./lib/Corona.svelte";
  import { wordCount } from "./lib/dictation";
  import { Glow } from "./lib/ease";
  import { look } from "./lib/look.svelte";
  import { edgeFade, lift, ROWS, sweepDot, voiceDot } from "./lib/matrix";
  import { HALF, Wave } from "./lib/wave";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it. The window is cloaked by Go
  // when there is nothing to show (cmd/omni/dictation.go), so this page only draws what the phase is.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Text: string; Message: string };

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let words = $state(0);

  const wave = new Wave();
  let heard = 0; // when the microphone was last heard from, so a silence that sends nothing still lets the wave settle

  function show(st: Status) {
    if (st.Phase === "listening") {
      loud = lift(st.Level);
      if (phase === "listening") wave.hear(loud);
      heard = performance.now();
    }
    if (st.Phase === "done") words = wordCount(st.Text);
    if (st.Phase !== "listening" || phase !== "listening") wave.hear(0);
    phase = st.Phase;
    message = st.Message;
  }

  onMount(() => Events.On("dictation:status", (e) => show(e.data as Status)));

  const shape = $derived(phase === "done" ? "done" : message ? "wide" : phase === "idle" ? "gone" : look.style === "eclipse" ? "eclipse" : "matrix");

  // Eclipse: the pill is a dark body and the voice is the light behind it, which never quite stands still.
  const glow = new Glow();
  let loud = 0;
  let breath = 0;
  function flare(ms: number) {
    if (performance.now() - heard > 250) loud = 0;
    breath += ms / 1000;
    return 0.16 + 0.04 * Math.sin(breath * 1.6) + 0.8 * glow.step(loud, ms);
  }

  // The matrix is drawn by hand, sixty times a second while it shows: every dot is always there, faint, and lights in the accent.
  // Listening, the middle row rests lit and the voice lights the columns from the middle, sent out to both ends as it fades;
  // writing it down, a band of light sweeps from end to end.
  const W = 224;
  const H = 44;
  const COLS = 2 * HALF - 1;
  const PITCH = 5.2;
  const DOT = 1.2; // radius of an unlit dot; a lit one swells to 1.75
  const UNLIT = 0.11;
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  let canvas = $state<HTMLCanvasElement>();

  $effect(() => {
    if (shape !== "matrix" || !canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    const ratio = window.devicePixelRatio || 1;
    canvas.width = W * ratio;
    canvas.height = H * ratio;
    ctx.scale(ratio, ratio);
    const accent = getComputedStyle(document.documentElement).getPropertyValue("--chrome").trim() || "#e6e8ec";
    const x0 = (W - (COLS - 1) * PITCH) / 2;
    const y0 = (H - (ROWS - 1) * PITCH) / 2;
    let frame = 0;
    const draw = (now: number) => {
      if (performance.now() - heard > 250) wave.hear(0);
      wave.step(now);
      ctx.clearRect(0, 0, W, H);
      ctx.fillStyle = accent;
      const writing = phase === "transcribing";
      const t = reduced ? 0 : now;
      for (let c = 0; c < COLS; c++) {
        const k = Math.abs(c - (HALF - 1));
        const fade = edgeFade(k, HALF - 1);
        const sweep = writing ? sweepDot(c, COLS, t) : 0;
        const voice = writing ? 0 : wave.at(k) * (0.72 + 0.28 * Math.sin(k * 1.9 + t / 210));
        for (let r = 0; r < ROWS; r++) {
          const lit = writing ? 0.12 + 0.88 * sweep : voiceDot(reduced ? 0 : voice, r);
          ctx.globalAlpha = UNLIT + (1 - UNLIT) * lit * fade;
          ctx.beginPath();
          ctx.arc(x0 + c * PITCH, y0 + r * PITCH, DOT * (1 + 0.46 * lit * fade), 0, 2 * Math.PI);
          ctx.fill();
        }
      }
      frame = requestAnimationFrame(draw);
    };
    frame = requestAnimationFrame(draw);
    return () => cancelAnimationFrame(frame);
  });
</script>

<div class="stage">
  <div class="pill {shape}" class:body={look.style === "eclipse"} class:failed={phase === "failed"} role="status" aria-live="polite">
    {#if shape === "eclipse"}
      <span class="live">{phase === "listening" ? "Listening" : "Writing it down"}</span>
    {:else if shape === "matrix"}
      <canvas bind:this={canvas} style:width="{W}px" style:height="{H}px" aria-label={phase === "listening" ? "Listening" : "Writing it down"}></canvas>
    {:else if shape === "done"}
      <svg class="check" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
      <span class="count">{message || `${words} ${words === 1 ? "word" : "words"}`}</span>
    {:else if shape === "wide"}
      <span class="sign" aria-hidden="true"></span>
      <span class="message">{message}</span>
    {/if}
  </div>
  <!-- Over the pill: the light spills a little onto its edge, so it is seen on a white desktop as well. -->
  {#if shape === "eclipse"}
    <span class="light" out:fade={{ duration: reduced ? 0 : 260 }}><Corona width={148} height={44} radius={22} reach={33} spill={7} level={flare} sweep={phase === "transcribing"} running /></span>
  {/if}
</div>

<style>
  .stage {
    position: fixed;
    inset: 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 34px; /* room for a light round the pill; internal/settingsui places the window by it (pillMargin) */
    pointer-events: none;
  }
  /* One box for every state: a dot matrix while you speak and while it writes, then the same box narrowed to its words. */
  .pill {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    height: 44px;
    box-sizing: border-box;
    padding: 0 14px 0 16px;
    overflow: hidden;
    border-radius: var(--r-l);
    background: color-mix(in srgb, var(--plate) 94%, transparent);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 16%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 9%, transparent);
    color: var(--text);
    transition:
      width var(--base) var(--ease),
      padding var(--base) var(--ease),
      opacity var(--fast) ease;
  }
  .pill.matrix {
    width: 224px;
    padding: 0;
    animation: rise var(--base) var(--ease) backwards;
  }
  .light {
    position: absolute;
    bottom: 56px; /* the pill's middle */
    left: 50%;
    animation: rise var(--slow) var(--ease) backwards;
  }
  .pill.eclipse {
    animation: rise var(--slow) var(--ease) backwards;
  }
  .live {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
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
    width: 44px;
    opacity: 0;
  }
  .pill.failed {
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) 18%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--danger) 50%, transparent);
  }
  /* Eclipse: one body from the first word to the check, so the light round it never stands off its edge. */
  .pill.body {
    min-width: 148px;
    border-radius: 22px;
    background: var(--body);
    transition: opacity var(--base) ease;
  }
  .pill.body:not(.failed) {
    box-shadow: none;
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: scale(0.94);
    }
  }
  .count {
    color: var(--text-2);
    font: 540 var(--t-s)/1 var(--sans);
    font-variant-numeric: tabular-nums;
  }
  .check {
    color: var(--chrome);
    animation: pop var(--base) var(--spring) backwards;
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
    font: 540 var(--t-m)/1 var(--sans);
  }
  @media (prefers-reduced-motion: reduce) {
    .pill,
    .light,
    .check {
      animation: none;
      transition: none;
    }
  }
</style>
