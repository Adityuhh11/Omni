<script lang="ts">
  import { onMount } from "svelte";
  import { getShaderColorFromString, ShaderMount } from "@paper-design/shaders";
  import { coronaShader } from "./coronaShader";
  import { onLook } from "./theme";

  interface Props {
    /** The dark body the light comes from behind, in CSS pixels; the page draws it, centred where this stands. */
    width: number;
    height: number;
    radius: number;
    /** How far the light may go. */
    reach: number;
    /** 0 a thin ring, 1 a flare. */
    level?: number;
    /** The share of the outline that is lit, from the top; all of it if left out. */
    arc?: number;
    /** The body is the sun, and a moon has crossed this much of it. */
    moon?: number;
    /** The light runs round: something is being worked out. */
    sweep?: boolean;
    /** Whether it moves; still, it is one picture that costs nothing until it changes. */
    running?: boolean;
  }
  let { width, height, radius, reach, level = 0, arc = -1, moon = -1, sweep = false, running = false }: Props = $props();

  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let host: HTMLDivElement;
  let mount = $state.raw<ShaderMount>();
  let lost = $state(false);

  const light = () => {
    const style = getComputedStyle(document.documentElement);
    return { u_color: getShaderColorFromString(style.getPropertyValue("--chrome").trim()), u_core: style.colorScheme === "light" ? 0 : 0.6 };
  };
  const shape = $derived({
    u_half: [width / 2, height / 2],
    u_radius: radius,
    u_reach: reach,
    u_level: level,
    u_arc: arc,
    u_moon: moon,
    u_sweep: sweep ? 1 : 0,
  });

  onMount(() => {
    try {
      mount = new ShaderMount(host, coronaShader, { ...light(), ...shape }, undefined, 0, 4000, 1.5, 900_000);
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
  $effect(() => mount?.setUniforms(shape));
  $effect(() => mount?.setSpeed(running && !still ? 1 : 0));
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
