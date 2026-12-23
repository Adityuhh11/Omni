<script lang="ts">
  import { lineOf } from "./dots";
  import { look } from "./look.svelte";

  /** A title: ordinary type, or drawn in dots where the style is made of them. `field` lets dots run on to the end of its line. */
  let { text, field = false }: { text: string; field?: boolean } = $props();
  const line = $derived(look.style === "matrix" ? lineOf(text) : null);
</script>

{#if line}
  <svg class="dots" role="img" aria-label={text} viewBox="-0.5 -0.5 {line.width} 7" style:--cols={line.width}><path d={line.path} /></svg>
  {#if field}<i class="dot-field" aria-hidden="true"></i>{/if}
{:else}{text}{/if}

<style>
  .dots {
    display: inline-block;
    flex: none;
    width: calc(var(--cols) / 7 * 1.15em);
    height: 1.15em;
    vertical-align: middle;
  }
  path {
    fill: none;
    stroke: currentColor;
    stroke-width: 0.92;
    stroke-linecap: round;
  }
  :global(:has(> .dot-field)) {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 16px;
  }
  .dot-field {
    flex: 1;
    height: 15px;
    background: radial-gradient(circle, var(--accent) 1px, transparent 1.5px) 0 0 / 5px 5px;
    opacity: 0.28;
    -webkit-mask: linear-gradient(to right, transparent, #000);
    mask: linear-gradient(to right, transparent, #000);
  }
</style>
