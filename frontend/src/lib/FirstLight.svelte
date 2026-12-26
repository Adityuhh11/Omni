<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { Glow, toward } from "./ease";

  interface Props {
    /** How loud the voice is now, 0 to 1; asked for at every frame. */
    voice: () => number;
    /** The words are being written down: the light goes from side to side. */
    writing: boolean;
  }
  let { voice, writing }: Props = $props();

  const W = 148;
  const H = 44;
  const TICK = 8; // ms between two remembered loudnesses
  const PER_PX = 2.6; // ms a sound takes to travel one px outward: it reaches the ends in about 0.2 s
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let canvas: HTMLCanvasElement;

  /** One column of the light, from the foot up: it falls away like (1 - r²)³, so it has no edge. */
  function column(color: string): HTMLCanvasElement {
    const strip = document.createElement("canvas");
    strip.width = 1;
    strip.height = 64;
    const pen = strip.getContext("2d")!;
    pen.fillStyle = color;
    for (let y = 0; y < 64; y++) {
      const r = 1 - (y + 0.5) / 64;
      pen.globalAlpha = (1 - r * r) ** 3;
      pen.fillRect(0, y, 1, 1);
    }
    return strip;
  }

  onMount(() => {
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    const ratio = window.devicePixelRatio || 1;
    canvas.width = Math.round(W * ratio);
    canvas.height = Math.round(H * ratio);
    const color = getComputedStyle(document.documentElement).getPropertyValue("--chrome").trim();
    const strip = column(color);

    const glow = new Glow();
    const said: number[] = new Array(Math.ceil((W / 2) * PER_PX / TICK) + 2).fill(0); // the loudness now, a tick ago, two ticks ago…
    let moved = untrack(() => writing) ? 1 : 0; // how much of its way to the sides the light takes
    let swing = 0;
    let flow = 0;
    let owed = 0;
    let last = 0;
    let frame = requestAnimationFrame(function step(now) {
      const ms = last ? Math.min(now - last, 100) : 16;
      last = now;
      const before = glow.value;
      const loud = glow.step(writing ? 0 : voice(), ms);
      for (owed += ms; owed >= TICK; owed -= TICK) {
        said.pop();
        said.unshift(loud + (before - loud) * Math.min((owed - TICK) / ms, 1)); // what it was then: a late frame leaves no step in the wave
      }
      moved = toward(moved, writing ? 1 : 0, ms, 220);
      if (writing) swing += ms / 1000;
      if (!still) flow += (ms / 1000) * (1.1 + 2.6 * loud); // a voice stirs it, a silence lets it drift

      ctx.clearRect(0, 0, canvas.width, canvas.height);
      const middle = canvas.width / 2 + (still ? 0 : moved * Math.sin(swing * 2.1) * 46 * ratio);
      for (let i = 0; i < canvas.width; i++) {
        const x = (i - middle) / ratio;
        // Round at the middle, where the two halves of the wave part: a plain |x| makes a peak there.
        const ago = (Math.min(Math.hypot(x, 16) - 16, W / 2) * PER_PX + owed) / TICK;
        const k = Math.min(Math.floor(ago), said.length - 2);
        const heard = still ? loud : said[k] + (said[k + 1] - said[k]) * Math.min(ago - k, 1);
        const u = Math.min(Math.abs(x) / (46 + 34 * loud), 1);
        const over = (1 - u * u) ** 2;
        // Two slow swells that run against each other, so the crest never repeats itself.
        const swell = 0.6 * Math.sin(x * 0.062 - flow * 2.3) + 0.4 * Math.sin(x * 0.105 + flow * 1.6 + 2);
        const tall = (8 + 33 * heard) * (1 + (0.18 + 0.12 * heard) * swell) * over * ratio;
        ctx.globalAlpha = (0.34 + 0.36 * heard) * over;
        ctx.drawImage(strip, i, canvas.height - tall, 1, tall);
        ctx.globalAlpha = (0.5 + 0.4 * heard) * over;
        ctx.fillStyle = color;
        ctx.fillRect(i, canvas.height - 1.4 * ratio, 1, 1.4 * ratio);
      }
      frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  });
</script>

<!-- The voice in the Eclipse style: a low light at the foot of the pill that rises as you speak, as before dawn. Each sound starts in the middle and
     travels out to both ends. It stays inside the pill, so it is as quiet on a white desktop as on a dark one. -->
<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
  canvas {
    position: absolute;
    bottom: 0;
    left: calc(50% - 74px);
    width: 148px;
    height: 44px;
  }
</style>
