<script lang="ts" module>
  /** How long a leaf takes to fall and settle; the styles below use the same. */
  const FLIP_MS = 460;
  const still = matchMedia("(prefers-reduced-motion: reduce)");
</script>

<script lang="ts">
  import { untrack } from "svelte";
  import { dotsOf } from "./dots";
  import { look } from "./look.svelte";

  let { char }: { char: string } = $props();

  // The character that shows, and the one it replaces while its leaf is falling.
  // svelte-ignore state_referenced_locally
  let now = $state(char);
  let old = $state("");
  let turn = $state(0);

  $effect(() => {
    const next = char;
    if (next === untrack(() => now)) return;
    old = still.matches || document.hidden ? "" : untrack(() => now);
    now = next;
    untrack(() => turn++); // read here, it would run this again and cancel the settling
    const settled = setTimeout(() => (old = ""), FLIP_MS);
    return () => clearTimeout(settled);
  });
</script>

{#snippet face(c: string)}
  {#if look.style === "matrix"}
    <svg class="face" viewBox="-0.9 -1.1 5.8 8.2">
      {#each dotsOf(c) as d}<circle class:lit={d.lit} cx={d.x} cy={d.y} r={d.lit ? 0.44 : 0.17} />{/each}
    </svg>
  {:else}
    <span class="face">{c}</span>
  {/if}
{/snippet}

<!-- A leaf of a flip clock: the top half falls away with the old character on it and the bottom half lands with the new one. -->
<span class="leaf" class:bare={look.style === "eclipse" || look.style === "loud"} class:loud={look.style === "loud"} aria-hidden="true">
  {#if look.style === "eclipse" || look.style === "loud"}
    <!-- No leaf: the new digit brightens in place, and is never gone: a clock that blinks every second is all one sees. -->
    {#key turn}<span class="face" class:dawn={turn > 0}>{now}</span>{/key}
  {:else}
  <span class="half top">{@render face(now)}</span>
  <span class="half bottom">{@render face(old || now)}</span>
  {#if old}
    {#key turn}
      <span class="half top falling">{@render face(old)}</span>
      <span class="half bottom landing">{@render face(now)}</span>
    {/key}
  {/if}
  {/if}
</span>

<style>
  .leaf {
    --leaf-r: calc(var(--h) * 0.08);
    position: relative;
    flex: none;
    width: calc(var(--h) * 0.68);
    height: var(--h);
    perspective: calc(var(--h) * 3);
    color: var(--leaf-ink);
    font: 620 calc(var(--h) * 0.8) / var(--h) var(--display);
    font-variant-numeric: tabular-nums;
  }
  .half {
    position: absolute;
    right: 0;
    left: 0;
    height: 50%;
    overflow: hidden;
    background: var(--leaf);
    backface-visibility: hidden;
  }
  .top {
    top: 0;
    border-radius: var(--leaf-r) var(--leaf-r) 0 0;
    transform-origin: 50% 100%;
  }
  .bottom {
    bottom: 0;
    border-radius: 0 0 var(--leaf-r) var(--leaf-r);
    transform-origin: 50% 0;
  }
  .face {
    position: absolute;
    right: 0;
    left: 0;
    display: block;
    width: 100%;
    height: var(--h);
    text-align: center;
  }
  .top .face {
    top: 0;
  }
  .bottom .face {
    bottom: 0;
  }
  .bare {
    width: calc(var(--h) * 0.45);
    perspective: none;
    font-weight: 300;
  }
  .bare::after {
    content: none;
  }
  .loud {
    width: calc(var(--h) * 0.58);
    font-weight: 900;
  }
  .loud .dawn {
    animation: pull 300ms cubic-bezier(0.2, 1.3, 0.3, 1);
  }
  @keyframes pull {
    from {
      font-weight: 200;
      font-stretch: 50%;
    }
  }
  .dawn {
    animation: dawn 420ms ease-out;
  }
  @keyframes dawn {
    from {
      opacity: 0.4;
    }
  }
  /* The hinge. */
  .leaf::after {
    content: "";
    position: absolute;
    top: calc(50% - 0.5px);
    right: 0;
    left: 0;
    height: max(1px, calc(var(--h) * 0.012));
    background: var(--hinge);
  }
  circle {
    fill: var(--ink);
    opacity: 0.12;
  }
  circle.lit {
    fill: currentColor;
    opacity: 1;
  }
  .falling {
    animation: fall 160ms cubic-bezier(0.5, 0, 0.9, 0.6) forwards;
  }
  .landing {
    animation: land 300ms ease-out 160ms both;
  }
  @keyframes fall {
    to {
      transform: rotateX(-90deg);
      filter: brightness(0.6);
    }
  }
  @keyframes land {
    from {
      transform: rotateX(90deg);
    }
    62% {
      transform: rotateX(0);
    }
    80% {
      transform: rotateX(9deg);
    }
    to {
      transform: rotateX(0);
    }
  }
</style>
