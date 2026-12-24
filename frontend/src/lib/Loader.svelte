<script lang="ts">
  import { look } from "./look.svelte";

  interface Props {
    /** What is being waited for, in a word or two ("Warming up"). */
    text: string;
  }
  let { text }: Props = $props();

  // The dot matrix: a ripple from the middle, each dot a beat after the ones nearer in.
  const SIDE = 5;
  const dots = Array.from({ length: SIDE * SIDE }, (_, i) => Math.hypot((i % SIDE) - 2, Math.floor(i / SIDE) - 2));
</script>

<!-- The one sign for waiting, in every window: something that moves, and the words under way. -->
<span class="loader" role="status" aria-live="polite" aria-label={text}>
  {#if look.style === "matrix"}
    <span class="matrix" aria-hidden="true">
      {#each dots as distance}<i style:animation-delay="{Math.round(distance * 170 - 1400)}ms"></i>{/each}
    </span>
    <span aria-hidden="true">{text}</span>
  {:else if look.style === "eclipse"}
    <span class="sun" aria-hidden="true"></span>
    <span aria-hidden="true">{text}</span>
  {:else}
    {#if look.style !== "loud"}<span class="orb" aria-hidden="true"></span>{/if}
    <span class="words" class:loud={look.style === "loud"} aria-hidden="true">
      {#each [...text] as letter, index}
        <span style:animation-delay="{index * 0.09}s">{letter === " " ? " " : letter}</span>
      {/each}
    </span>
  {/if}
</span>

<style>
  .loader {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    color: var(--text-2);
    font-size: var(--t-m);
    font-weight: 540;
    letter-spacing: 0.01em;
    white-space: nowrap;
  }
  .matrix {
    display: grid;
    flex: none;
    grid-template-columns: repeat(5, 3px);
    gap: 1.5px;
  }
  .matrix i {
    width: 3px;
    height: 3px;
    border-radius: 50%;
    background: var(--chrome);
    opacity: 0.2;
    animation: ripple 1.4s ease-in-out infinite;
  }
  /* A moon crossing the sun, over and over. */
  .sun {
    position: relative;
    flex: none;
    width: 13px;
    height: 13px;
    overflow: hidden;
    border-radius: 50%;
    background: var(--chrome);
    box-shadow: 0 0 8px color-mix(in srgb, var(--chrome) 70%, transparent);
  }
  .sun::after {
    content: "";
    position: absolute;
    inset: 0;
    border-radius: 50%;
    background: var(--body);
    animation: cross 2.2s ease-in-out infinite;
  }
  @keyframes cross {
    from {
      transform: translate(105%, -30%);
    }
    to {
      transform: translate(-105%, 30%);
    }
  }
  .words span {
    display: inline-block;
    animation: breathe 1.8s ease-in-out infinite;
  }
  .loud {
    font-family: var(--display);
    font-size: var(--t-xl);
  }
  .loud span {
    animation-name: swell;
    animation-duration: 1.3s;
  }
  @keyframes swell {
    0%,
    100% {
      font-weight: 200;
      font-stretch: 70%;
    }
    50% {
      font-weight: 900;
      font-stretch: 130%;
    }
  }
  .orb {
    --dim: color-mix(in srgb, var(--ink) 25%, var(--menu));
    flex: none;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: conic-gradient(from 0deg, var(--dim), var(--ink) 18%, var(--dim) 38%, var(--text-2) 58%, var(--dim) 78%, var(--ink));
    -webkit-mask: radial-gradient(circle, transparent 3.6px, #000 4.2px);
    mask: radial-gradient(circle, transparent 3.6px, #000 4.2px);
    animation: turn 1.5s linear infinite;
  }
  @keyframes ripple {
    0%,
    60%,
    100% {
      opacity: 0.2;
    }
    25% {
      opacity: 1;
    }
  }
  @keyframes breathe {
    0%,
    100% {
      opacity: 0.38;
    }
    50% {
      opacity: 1;
    }
  }
  @keyframes turn {
    to {
      transform: rotate(360deg);
    }
  }
</style>
