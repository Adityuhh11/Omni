/** The dictation pill's wave as one shape: fat rounded bars standing on a joined core, with smooth valleys between them. */
import { HALF } from "./wave";

export const W = 264;
export const H = 44;
const PITCH = 15; // from one bar's middle to the next
const R = 3.5; // half a bar's width: fat, with a full round top
const LINE = 1.6; // half the flat line's thickness: what the wave rests at
const FILLET = 3.6; // how smoothly a valley joins the bars beside it
const STEP = 0.7;

/** Smooth maximum: the larger of a and b, rounded off where they are within k of each other. */
const join = (a: number, b: number, k: number) => {
  if (k <= 0) return Math.max(a, b);
  const h = Math.max(k - Math.abs(a - b), 0) / k;
  return Math.max(a, b) + (h * h * k) / 4;
};

/** Draws the wave. `lifts` is how high each bar stands (0 to 1) from the left end to the right, 2 * HALF - 1 of them. */
export function drawWave(ctx: CanvasRenderingContext2D, lifts: number[], accent: string) {
  const mid = HALF - 1;
  const top = H / 2 - 1;
  const bar = (j: number) => LINE + (top - LINE) * (lifts[j] ?? 0);
  // The core under the bars grows with them, so a loud wave is a fat joined body and a quiet one a thin line.
  const core = (u: number) => {
    const j = Math.max(0, Math.min(lifts.length - 1, u));
    const a = lifts[Math.floor(j)] ?? 0;
    const b = lifts[Math.ceil(j)] ?? 0;
    return LINE + (top * 0.26 - LINE) * (a + (b - a) * (j - Math.floor(j)));
  };
  const half = (x: number) => {
    const u = (x - W / 2) / PITCH + mid;
    let h = core(u);
    for (let j = Math.floor(u) - 1; j <= Math.ceil(u) + 1; j++) {
      if (j < 0 || j >= lifts.length) continue;
      const dx = Math.abs(x - (W / 2 + (j - mid) * PITCH));
      // a rounded top, and beyond it a steep slope for the valley to be blended into
      const p = bar(j) - R + (dx < R ? Math.sqrt(R * R - dx * dx) : -(dx - R) * 3);
      // no rounding at rest, or every bar would leave a lump on the flat line
      h = join(h, p, FILLET * Math.min(1, (lifts[j] ?? 0) / 0.12));
    }
    return h;
  };
  const xs: number[] = [];
  for (let x = 0; x <= W; x += STEP) xs.push(x);
  ctx.beginPath();
  xs.forEach((x, i) => (i ? ctx.lineTo(x, H / 2 - half(x)) : ctx.moveTo(x, H / 2 - half(x))));
  for (let i = xs.length - 1; i >= 0; i--) ctx.lineTo(xs[i], H / 2 + half(xs[i]));
  ctx.closePath();
  ctx.fillStyle = accent;
  ctx.fill();
  // Both ends fade out: the shape is kept only where a gradient of alpha says so.
  const fade = ctx.createLinearGradient(0, 0, W, 0);
  for (let s = 0; s <= 10; s++) {
    const d = Math.abs(s / 5 - 1);
    fade.addColorStop(s / 10, `rgba(0,0,0,${0.12 + 0.88 * (1 - d * d) ** 0.7})`);
  }
  ctx.globalCompositeOperation = "destination-in";
  ctx.fillStyle = fade;
  ctx.fillRect(0, 0, W, H);
  ctx.globalCompositeOperation = "source-over";
}
