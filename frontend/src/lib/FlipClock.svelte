<script lang="ts">
  import Leaf from "./Leaf.svelte";

  /** A clock ("24:31", "1:05:00") or a word it ends on ("DONE"); its height is the --h it is given. */
  let { text }: { text: string } = $props();
  // Counted from the right, so the seconds stay the same leaves when an hour runs out.
  const parts = $derived([...text].map((char, i) => ({ char, key: text.length - i })));
</script>

<span class="clock">
  {#each parts as { char, key } (key)}
    {#if char === ":"}<span class="colon" aria-hidden="true"><i></i><i></i></span>{:else}<Leaf {char} />{/if}
  {/each}
</span>

<style>
  .clock {
    display: flex;
    gap: calc(var(--h) * 0.06);
  }
  .colon {
    display: grid;
    align-content: center;
    justify-items: center;
    gap: calc(var(--h) * 0.18);
    width: calc(var(--h) * 0.14);
  }
  .colon i {
    width: max(3px, calc(var(--h) * 0.075));
    aspect-ratio: 1;
    border-radius: 50%;
    background: var(--leaf-ink);
  }
</style>
