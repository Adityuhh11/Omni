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

  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let dome: HTMLElement;
  let line: HTMLElement;

  onMount(() => {
    const glow = new Glow();
    let moved = untrack(() => writing) ? 1 : 0; // how much of its way to the sides the light takes
    let swing = 0;
    let breath = 0;
    let last = 0;
    let frame = requestAnimationFrame(function step(now) {
      const ms = last ? Math.min(now - last, 100) : 16;
      last = now;
      const loud = glow.step(writing ? 0 : voice(), ms);
      moved = toward(moved, writing ? 1 : 0, ms, 220);
      if (writing) swing += ms / 1000;
      breath += ms / 1000;
      const x = still ? 0 : moved * Math.sin(swing * 2.1) * 46;
      const rest = still ? 0 : 0.03 * Math.sin(breath * 1.5);
      dome.style.transform = `translateX(${x}px) scale(${0.56 + rest + 0.44 * loud}, ${0.3 + rest + 0.7 * loud})`;
      dome.style.opacity = String(0.55 + 0.45 * loud);
      line.style.transform = `translateX(${x}px) scaleX(${0.56 + rest + 0.44 * loud})`;
      line.style.opacity = String(0.55 + 0.4 * loud);
      frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  });
</script>

<!-- The voice in the Eclipse style: a low light at the foot of the pill that rises as you speak, as before dawn. It stays inside the pill, so
     it is as quiet on a white desktop as on a dark one. Moved by the compositor alone. -->
<span class="light" aria-hidden="true"><i class="dome" bind:this={dome}></i><i class="line" bind:this={line}></i></span>

<style>
  .light {
    position: absolute;
    inset: 0;
    overflow: hidden;
    border-radius: inherit;
  }
  i {
    position: absolute;
    bottom: 0;
    left: calc(50% - 80px);
    width: 160px;
    transform-origin: 50% 100%;
    will-change: transform, opacity;
  }
  .dome {
    height: 32px;
    background: radial-gradient(
      50% 100% at 50% 100%,
      color-mix(in srgb, var(--chrome) 62.0%, transparent) 0%,
      color-mix(in srgb, var(--chrome) 54.9%, transparent) 20%,
      color-mix(in srgb, var(--chrome) 36.7%, transparent) 40%,
      color-mix(in srgb, var(--chrome) 16.3%, transparent) 60%,
      color-mix(in srgb, var(--chrome) 2.9%, transparent) 80%,
      color-mix(in srgb, var(--chrome) 0.0%, transparent) 100%
    );
  }
  .line {
    height: 1.5px;
    background: linear-gradient(90deg, transparent, var(--chrome), transparent);
  }
</style>
