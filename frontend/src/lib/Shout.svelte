<script lang="ts">
  import { onMount } from "svelte";
  import { Glow } from "./ease";
  import { type } from "./loud";

  interface Props {
    /** How loud the voice is now, 0 to 1; asked for at every frame. */
    voice: () => number;
    /** The words heard so far, how heavy each is and how many ms it waits: they are heard a few at a time and shown one by one; empty until the first, or when the model does not write live. */
    words: { text: string; heft: number; after: number }[];
    /** The key was let go: the words are being written down. */
    writing: boolean;
  }
  let { voice, words, writing }: Props = $props();
  const letters = $derived([...(writing ? "WRITING" : "LISTENING")]);
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  let line = $state<HTMLElement>();

  // Without words, the letters are the meter: each sound starts in the middle letter and travels outward, as a change of weight.
  onMount(() => {
    const glow = new Glow();
    const said = new Array<number>(40).fill(0); // every 12 ms
    let owed = 0;
    let last = 0;
    let frame = requestAnimationFrame(function step(now) {
      frame = requestAnimationFrame(step);
      if (!line) return;
      const ms = last ? Math.min(now - last, 100) : 16;
      last = now;
      const loud = glow.step(writing ? 0 : voice(), ms);
      for (owed += ms; owed >= 12; owed -= 12) {
        said.pop();
        said.unshift(loud);
      }
      const all = line.children;
      for (let i = 0; i < all.length; i++) {
        const away = Math.abs(i - (all.length - 1) / 2);
        const v = writing && !still ? 0.5 + 0.5 * Math.sin(now / 180 - i * 0.8) : said[Math.round(away * 5)];
        (all[i] as HTMLElement).style.cssText = `font-weight:${Math.round(200 + 700 * v)};font-stretch:${Math.round(70 + 70 * v)}%`;
      }
    });
    return () => cancelAnimationFrame(frame);
  });
</script>

{#if words.length > 0}
  <span class="words" class:writing>
    {#each words as word, i (i)}<span class:shouted={word.heft > 0.8} style="{type(word.heft)};animation-delay:{word.after}ms">{word.text}</span>{/each}
  </span>
{:else}
  <span class="letters" bind:this={line} aria-label={writing ? "Writing it down" : "Listening"}>
    {#each letters as letter, i (i)}<span aria-hidden="true">{letter}</span>{/each}
  </span>
{/if}

<style>
  /* The last two lines of what was said; earlier ones leave at the top. */
  .words {
    display: flex;
    flex-wrap: wrap;
    align-content: flex-end;
    align-items: baseline;
    gap: 0 9px;
    justify-content: center;
    max-height: 74px;
    padding: 0 6px; /* the outline of the first and last letter */
    overflow: hidden;
    line-height: 37px;
    transition: opacity var(--slow);
  }
  .writing {
    opacity: 0.5;
  }
  .words span {
    height: 37px;
    animation: said 260ms cubic-bezier(0.2, 1.3, 0.3, 1) backwards;
  }
  .shouted {
    color: var(--accent);
  }
  @keyframes said {
    from {
      opacity: 0;
      font-weight: 100;
      font-stretch: 50%;
    }
  }
  .letters {
    display: flex;
    justify-content: center;
    width: 270px;
    font-size: 30px;
    line-height: 37px;
  }
</style>
