<script lang="ts">
  // The notes of lib/notice.ts, at the bottom of the window. Mounted once per window by main.ts.
  import { onDestroy } from "svelte";
  import { Service as Settings } from "../../bindings/omni/internal/settingsui";
  import { dismiss, watch, type Notice } from "./notice";

  let notices = $state<Notice[]>([]);
  const stop = watch((list) => (notices = list));
  onDestroy(stop);

  function openLogs(id: number) {
    Settings.OpenFolder("logs").catch(() => {});
    dismiss(id);
  }
</script>

{#if notices.length > 0}
  <div class="notices" role="alert">
    {#each notices as notice (notice.id)}
      <div class="notice">
        <span>{notice.message}</span>
        {#if notice.log}<button type="button" onclick={() => openLogs(notice.id)}>Open logs</button>{/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  .notices {
    position: fixed;
    left: 12px;
    right: 12px;
    bottom: 12px;
    z-index: 99;
    display: grid;
    gap: 6px;
    pointer-events: none;
  }
  .notice {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    border: 1px solid var(--line);
    border-radius: var(--r-m);
    background: var(--plate);
    color: var(--danger);
    font: 540 var(--t-m)/1.4 var(--sans);
    pointer-events: auto;
  }
  span {
    flex: 1;
  }
  button {
    border: 0;
    background: transparent;
    color: var(--text-2);
    font: inherit;
    cursor: pointer;
  }
  button:hover {
    color: var(--text);
  }
</style>
