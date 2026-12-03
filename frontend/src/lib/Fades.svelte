<script lang="ts">
  // Draws nothing: it empties the message of an action that failed a few seconds after it appears (docs/ERRORS.md), so an error is
  // told once instead of sitting there. Put it beside the markup that shows the text: <Fades bind:text={error} />.
  import { NOTICE_MS } from "./notice";

  let { text = $bindable("") }: { text: string } = $props();

  $effect(() => {
    if (!text) return;
    const timer = setTimeout(() => (text = ""), NOTICE_MS);
    return () => clearTimeout(timer);
  });
</script>
