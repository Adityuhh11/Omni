<script lang="ts">
  /** The timer's clock in the Loud style: the digits are a tank, and what fills them drains as the time does. */
  let { text, left, still = false }: { text: string; left: number; still?: boolean } = $props();
  // Every digit is as wide as the others, so the clock stands still while it runs; a word ("DONE") needs wider letters.
  const word = $derived(!/\d/.test(text));
  const widths = $derived([...text].map((c) => (word ? 0.94 : c === ":" ? 0.36 : 0.75)));
</script>

{#snippet face()}{#each [...text] as c, i}<i style:width="{widths[i]}em">{c}</i>{/each}{/snippet}

<!-- Two copies of the digits: one faint, one full inside a box whose top edge sinks. The box moves down and what is in it moves up as much, so
     only the edge is seen to move, and the compositor does it alone. -->
<span class="tank" class:still style:--n={widths.reduce((sum, w) => sum + w, 0)} style:--down="{(1 - left) * 100}%">
  <span class="empty" aria-hidden="true">{@render face()}</span>
  <span class="level" aria-hidden="true"><span class="slosh"><span class="full">{@render face()}</span></span></span>
</span>

<style>
  .tank {
    position: relative;
    display: block;
    height: 0.8em;
    overflow: hidden;
    font: 900 calc(var(--wide) / var(--n)) / 0.8 var(--display);
    font-stretch: 100%;
    white-space: nowrap;
  }
  i {
    display: inline-block;
    font-style: normal;
    text-align: center;
  }
  .empty {
    display: block;
    color: color-mix(in srgb, var(--ink) 17%, transparent);
  }
  .level,
  .slosh,
  .full {
    position: absolute;
    inset: 0;
  }
  .level {
    overflow: hidden;
    transform: translateY(var(--down));
    transition: transform 300ms linear;
  }
  .full {
    color: var(--leaf-ink);
    transform: translateY(calc(-1 * var(--down)));
    transition: transform 300ms linear;
  }
  .still .level,
  .still .full {
    transition: none;
  }
</style>
