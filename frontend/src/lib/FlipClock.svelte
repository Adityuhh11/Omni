<script lang="ts">
  import Leaf from "./Leaf.svelte";
  import { look } from "./look.svelte";

  /** A clock ("24:31", "1:05:00") or a word it ends on ("DONE"); its height is the --h it is given. */
  let { text }: { text: string } = $props();
  // Counted from the right, so the seconds stay the same leaves when an hour runs out.
  const parts = $derived([...text].map((char, i) => ({ char, key: text.length - i })));
</script>

{#if look.style === "eclipse" && !/\d/.test(text)}
<span class="word">{text}</span>
{:else}
<span class="clock">
  {#each parts as { char, key } (key)}
    {#if char === ":"}<span class="colon" aria-hidden="true"><i></i><i></i></span>{:else}<Leaf {char} />{/if}
  {/each}
</span>
{/if}

<style>
  .clock {
    display: flex;
    gap: calc(var(--h) * 0.06);
  }
  .word {
    display: block;
    color: var(--leaf-ink);
    font: 300 calc(var(--h) * 0.68) / var(--h) var(--display);
    letter-spacing: 0.14em;
  }
  .colon {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: calc(var(--h) * 0.18);
    width: calc(var(--h) * var(--colon, 0.14));
  }
  .colon i {
    width: max(3px, calc(var(--h) * 0.075));
    aspect-ratio: 1;
    border-radius: 50%;
    background: var(--leaf-ink);
  }
</style>
