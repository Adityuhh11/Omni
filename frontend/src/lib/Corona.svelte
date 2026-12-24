<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { getShaderColorFromString, ShaderMount } from "@paper-design/shaders";
  import { coronaShader } from "./coronaShader";
  import { toward } from "./ease";
  import { onLook } from "./theme";

  interface Props {
    /** The dark body the light comes from behind, in CSS pixels; the page draws it, centred where this stands. */
    width: number;
    height: number;
    radius: number;
    /** How far the light may go. */
    reach: number;
    /** How far it spills in over the body's edge, where this is laid over the body. */
    spill?: number;
    /** 0 a thin ring, 1 a flare; asked for at every frame, with the time since the last. */
    level?: (ms: number) => number;
    /** The share of the outline that is lit, from the top; all of it if left out. */
    arc?: number;
    /** The body is the sun, and a moon has crossed this much of it; asked for at every frame. */
    moon?: () => number;
    /** The light runs round: something is being worked out. */
    sweep?: boolean;
    /** Whether time passes; if not, it settles into one picture and costs nothing. */
    running?: boolean;
  }
  let { width, height, radius, reach, spill = 0, level, arc = -1, moon, sweep = false, running = false }: Props = $props();

  // Light that only drifts is drawn this often: nobody sees more of it, and at a screen's full 145 frames a second a timer took a quarter of a
  // laptop's graphics chip. What moves fast (a voice, a lap, a hand turning the clock) gets every frame.
  const DRIFT_MS = 30;

  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let host: HTMLDivElement;
  let mount = $state.raw<ShaderMount>();
  let lost = $state(false);

  const light = () => {
    const style = getComputedStyle(document.documentElement);
    return { u_color: getShaderColorFromString(style.getPropertyValue("--chrome").trim()), u_core: style.colorScheme === "light" ? 0 : 0.6 };
  };
  const body = $derived({ u_half: [width / 2, height / 2], u_radius: radius, u_reach: reach, u_spill: spill });

  // One loop draws it, on the screen's own clock. The library's is left standing (speed 0): it reads another clock each time a value is set,
  // and the two together stutter.
  let clock = 0;
  let flow = 0;
  let at = { arc: untrack(() => arc), moon: untrack(() => moon?.() ?? -1), sweep: 0 };

  onMount(() => {
    try {
      mount = new ShaderMount(host, coronaShader, { ...light(), ...body, u_clock: 0, u_flow: 0, u_level: 0, u_arc: at.arc, u_moon: at.moon, u_sweep: 0 }, undefined, 0, 0, 1, 900_000);
    } catch (error) {
      console.warn("corona unavailable:", error); // no WebGL2: a still glow stands in (below)
      lost = true;
    }
    const unfollow = onLook(() => mount?.setUniforms(light()));
    return () => {
      unfollow();
      mount?.dispose();
    };
  });
  $effect(() => mount?.setUniforms(body));

  $effect(() => {
    const drawn = mount;
    if (!drawn) return;
    const to = { arc, sweep: sweep ? 1 : 0 };
    const moving = running && !still;
    let last = 0;
    let before = 0;
    let quick = true;
    let wait = 0;
    let frame = requestAnimationFrame(function step(now) {
      if (last && !quick && now - last < DRIFT_MS) {
        frame = requestAnimationFrame(step);
        return;
      }
      const ms = last ? Math.min(now - last, 100) : 16;
      last = now;
      const shown = level?.(ms) ?? 0;
      const crossed = moon?.() ?? -1;
      const eased = still ? 1e9 : ms;
      at = { arc: to.arc < 0 ? -1 : toward(at.arc, to.arc, eased, 160), moon: crossed < 0 ? -1 : toward(at.moon, crossed, eased, 260), sweep: toward(at.sweep, to.sweep, eased, 200) };
      if (moving) {
        clock += ms / 1000;
        flow += (ms / 1000) * (0.35 + 1.3 * shown);
      }
      drawn.setUniforms({ u_clock: clock, u_flow: flow, u_level: shown, u_arc: at.arc, u_moon: at.moon, u_sweep: at.sweep });
      quick = Math.abs(shown - before) > 0.0025 || Math.abs(at.arc - to.arc) > 0.001 || (crossed >= 0 && Math.abs(at.moon - crossed) > 0.03) || at.sweep > 0.01;
      before = shown;
      const settled = Math.abs(at.arc - to.arc) < 1e-4 && Math.abs(at.moon - crossed) < 1e-4 && Math.abs(at.sweep - to.sweep) < 1e-3;
      if (moving || !settled) frame = requestAnimationFrame(step);
      else if (running) wait = setTimeout(() => (frame = requestAnimationFrame(step)), 1000); // no motion wanted, but the time still tells
    });
    return () => {
      cancelAnimationFrame(frame);
      clearTimeout(wait);
    };
  });
</script>

<div class="corona" class:lost bind:this={host} aria-hidden="true" style:width="{width + 2 * reach}px" style:height="{height + 2 * reach}px" style:--reach="{reach}px" style:--r="{radius}px"></div>

<style>
  .corona {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    pointer-events: none;
  }
  .corona :global(canvas) {
    position: absolute;
    inset: 0;
    display: block;
    width: 100%;
    height: 100%;
  }
  .lost::before {
    content: "";
    position: absolute;
    inset: var(--reach);
    border-radius: var(--r);
    box-shadow:
      0 0 0 1.5px var(--chrome),
      0 0 22px color-mix(in srgb, var(--chrome) 60%, transparent);
  }
</style>
