<script lang="ts">
  import { sweepDot } from "./matrix";
  import { clear, LIFE_MS, ring } from "./ripple";

  interface Props {
    /** The field the text is typed in; the dots start where its words end. */
    input: HTMLInputElement | undefined;
    text: string;
    /** A search is in flight: a band of light sweeps over the dots. */
    busy: boolean;
    /** The bar has the keyboard; without it nothing is drawn. */
    running: boolean;
  }
  let { input, text, busy, running }: Props = $props();

  const PITCH = 7;
  const UNLIT = 0.14;
  const LIT = 0.42; // it is seen from the corner of the eye while reading what was typed
  const still = matchMedia("(prefers-reduced-motion: reduce)");
  let canvas: HTMLCanvasElement;
  let rings: number[] = [];
  let from = 0;
  let frame = 0;

  // The width of the words, in the input's own type.
  function measure() {
    if (!input) return 0;
    const ctx = canvas.getContext("2d")!;
    const style = getComputedStyle(input);
    ctx.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
    return ctx.measureText(text || input.placeholder).width;
  }

  function draw(now: number) {
    frame = 0;
    const { clientWidth: w, clientHeight: h } = canvas;
    const ratio = devicePixelRatio || 1;
    if (canvas.width !== Math.round(w * ratio) || canvas.height !== Math.round(h * ratio)) {
      canvas.width = Math.round(w * ratio);
      canvas.height = Math.round(h * ratio);
    }
    const ctx = canvas.getContext("2d")!;
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    ctx.clearRect(0, 0, w, h);
    ctx.fillStyle = getComputedStyle(canvas).color;
    rings = rings.filter((start) => now - start < LIFE_MS);
    const cols = Math.floor(w / PITCH);
    const rows = Math.floor(h / PITCH);
    const top = (h - (rows - 1) * PITCH) / 2;
    for (let c = Math.max(0, Math.floor(from / PITCH)); c < cols; c++) {
      const x = w - (cols - c - 0.5) * PITCH;
      const there = clear(x - from);
      if (there === 0) continue;
      const sweep = busy && !still.matches ? sweepDot(c, cols, now) : 0;
      for (let r = 0; r < rows; r++) {
        const y = top + r * PITCH;
        const lit = rings.reduce((most, start) => Math.max(most, ring(Math.hypot(x - from, y - h / 2), now - start)), sweep);
        ctx.globalAlpha = (UNLIT + (LIT - UNLIT) * lit) * there;
        ctx.beginPath();
        ctx.arc(x, y, 1 + 0.4 * lit, 0, 2 * Math.PI);
        ctx.fill();
      }
    }
    if (rings.length > 0 || (busy && !still.matches)) frame = requestAnimationFrame(draw); // at rest it asks for no frames
  }

  // One ring as the bar opens and one for each change of the text.
  $effect(() => {
    void text;
    if (!running) return;
    from = measure();
    if (!still.matches) rings = [...rings.slice(-2), performance.now()];
    frame ||= requestAnimationFrame(draw);
  });
  $effect(() => {
    if (running && busy) frame ||= requestAnimationFrame(draw);
  });
  $effect(() => {
    if (running) {
      const resized = new ResizeObserver(() => (frame ||= requestAnimationFrame(draw)));
      resized.observe(canvas);
      return () => {
        resized.disconnect();
        cancelAnimationFrame(frame);
        frame = 0;
      };
    }
  });
</script>

<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
  canvas {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    color: var(--accent);
    pointer-events: none;
  }
</style>
