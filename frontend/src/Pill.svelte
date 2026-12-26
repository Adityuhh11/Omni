<script lang="ts">
  import { onMount } from "svelte";
  import { fade } from "svelte/transition";
  import { Events } from "@wailsio/runtime";
  import FirstLight from "./lib/FirstLight.svelte";
  import { wordCount } from "./lib/dictation";
  import { look } from "./lib/look.svelte";
  import { heft } from "./lib/loud";
  import Shout from "./lib/Shout.svelte";
  import { edgeFade, lift, ROWS, sweepDot, voiceDot } from "./lib/matrix";
  import { HALF, Wave } from "./lib/wave";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it. The window is cloaked by Go
  // when there is nothing to show (cmd/omni/dictation.go), so this page only draws what the phase is.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Words: { Text: string; Loud: number }[] | null; Heard: number; Text: string; Message: string };

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let words = $state(0);

  const wave = new Wave();
  let heard = 0; // when the microphone was last heard from, so a silence that sends nothing still lets the wave settle

  // Loud: the words so far, each as heavy as it was said when it came. Go tells the last of them; the rest are kept here, so the lines above
  // do not move.
  let said = $state<{ text: string; heft: number; loud: number; after: number }[]>([]);
  function hear(words: { Text: string; Loud: number }[], heard: number) {
    const first = heard - words.length;
    if (first > said.length) return; // some were missed: they come with none
    const fresh = said.length;
    words.forEach((w, i) => {
      const at = first + i;
      const before = said.slice(0, at).map((x) => x.loud);
      if (at >= said.length - 1) said[at] = { text: w.Text, loud: w.Loud, heft: heft(w.Loud, before), after: said[at]?.after ?? (at - fresh) * 110 }; // the last one may still be growing
    });
  }

  function show(st: Status) {
    if (st.Words?.length) return hear(st.Words, st.Heard);
    if (st.Phase === "listening" && phase !== "listening") said = [];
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

  const shape = $derived(phase === "done" ? "done" : message ? "wide" : phase === "idle" ? "gone" : look.style === "eclipse" || look.style === "loud" ? look.style : "matrix");

  // How loud the voice is now; a silence sends nothing.
  let loud = 0;
  const voice = () => (performance.now() - heard > 250 ? 0 : loud);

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
  <div class="pill {shape}" class:body={look.style === "eclipse"} class:shout={look.style === "loud"} class:failed={phase === "failed"} role="status" aria-live="polite">
    {#if shape === "eclipse"}
      <span class="dawn" out:fade={{ duration: reduced ? 0 : 260 }}><FirstLight {voice} writing={phase === "transcribing"} /></span>
      <span class="live">{phase === "listening" ? "Listening" : "Writing it down"}</span>
    {:else if shape === "loud"}
      <Shout {voice} words={said} writing={phase === "transcribing"} />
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
  .dawn {
    position: absolute;
    inset: 0;
    border-radius: inherit;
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
  /* Eclipse: one body from the first word to the check, with the light inside it. */
  .pill.body {
    min-width: 148px;
    border-radius: 22px;
    background: var(--body);
    transition: opacity var(--base) ease;
  }
  /* Loud: no plate, only the words, lying on whatever is behind them. So that they read on any of it they are always light with a dark
     outline, as subtitles are, and not in the theme's colours, which are made for its own plate. */
  .pill.shout {
    height: auto;
    min-height: 44px;
    max-width: calc(100vw - 28px);
    padding: 9px 18px 5px;
    background: none;
    box-shadow: none;
    overflow: visible;
    --text: #fff;
    --accent: var(--shout);
    color: #fff;
    filter: drop-shadow(0 2px 5px rgba(0, 0, 0, 0.45));
    font-family: var(--display);
    transition: opacity var(--base) ease;
  }
  .pill.shout :global(:is(.words span, .letters span)),
  .pill.shout :is(.count, .message) {
    -webkit-text-stroke: 0.14em #0c0c0c; /* of its own size, or it fills in the small thin words */
    paint-order: stroke fill;
  }
  .pill.shout .check {
    display: none;
  }
  .pill.shout :is(.count, .message) {
    color: var(--text);
    font: 900 24px/1.25 var(--display);
    font-stretch: 125%;
    animation: louder 300ms cubic-bezier(0.2, 1.3, 0.3, 1);
  }
  .pill.shout .message {
    padding: 0 4px;
    font-size: 17px;
    white-space: normal;
  }
  @keyframes louder {
    from {
      font-weight: 200;
      font-stretch: 50%;
    }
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
    font: 540 var(--t-m)/1.4 var(--sans); /* room for the tails of letters: the box cuts off what runs past it */
  }
  @media (prefers-reduced-motion: reduce) {
    .pill,
    .check {
      animation: none;
      transition: none;
    }
  }
</style>
