<script lang="ts">
  import Fades from "../Fades.svelte";
  import { onMount, type ComponentProps } from "svelte";
  import { Service as Settings } from "../../../bindings/omni/internal/settingsui";
  import type { ClipboardView, SearchView } from "../../../bindings/omni/internal/settingsui";
  import Icon from "../Icon.svelte";
  import FileDetails from "./FileDetails.svelte";
  import Offer from "./Offer.svelte";
  import ProgressBar from "../ProgressBar.svelte";

  interface Props {
    search: SearchView;
    /** Why the last attempt to start the file-search download was refused, or "". */
    fileError: string;
    onenable: () => void;
    onchoose: () => void;
    onreset: () => void;
  }
  let { search, fileError, onenable, onchoose, onreset }: Props = $props();

  // What works the moment Omni runs: named so nobody has to find it later.
  const READY: { icon: ComponentProps<typeof Icon>["name"]; name: string }[] = [
    { icon: "app", name: "Apps" },
    { icon: "web", name: "Web" },
    { icon: "note", name: "Notes" },
    { icon: "timer", name: "Timer" },
    { icon: "calendar", name: "Calendar" },
    { icon: "calc", name: "Calculator" },
    { icon: "snippet", name: "Snippets" },
  ];

  // Clipboard history: a switch that saves as it is flipped, like everywhere in Settings.
  let clip = $state<ClipboardView | null>(null);
  let clipOn = $state(false);
  let clipError = $state("");
  onMount(async () => {
    clip = await Settings.Clipboard();
    clipOn = clip.Enabled;
  });
  async function saveClip() {
    if (!clip) return;
    clipError = await Settings.SaveClipboard(clipOn, clip.Ignore ?? [], clip.Hotkey);
    if (clipError !== "") clipOn = !clipOn;
  }

  // File search: the details and the cost come first, and nothing starts until the button in them is pressed.
  let details = $state(false);
  const filesStarted = $derived(search.Installing || (search.Installed && search.Enabled));
  const percent = (done: number, total: number) => (total > 0 ? Math.min(100, Math.round((done / total) * 100)) : null);
  const gb = (mb: number) => (mb / 1024).toFixed(1);
</script>

<h2>What should Omni do for you?</h2>
<p class="lede">Most of it works already. Switch on the extras you want; Settings changes any of it later.</p>

<h3 class="group-title">Ready to use</h3>
<ul class="ready">
  {#each READY as r (r.name)}
    <li><Icon name={r.icon} size={15} />{r.name}</li>
  {/each}
</ul>

<h3 class="group-title">Extras</h3>
<div class="group">
  <Offer icon="clip" title="Clipboard history" blurb="Search what you copied (clip:). Kept on this computer." on={clipOn} showDetail={clipError !== ""}>
    {#snippet control()}
      <input type="checkbox" class="switch" aria-label="Clipboard history" bind:checked={clipOn} onchange={saveClip} disabled={!clip} />
    {/snippet}
    {#snippet detail()}
      {#if clipError}<p class="error">{clipError}</p>{/if}
      <Fades bind:text={clipError} />
    {/snippet}
  </Offer>

  <Offer icon="search" title="File search" blurb="Find files by what is in them, and see them all on a map. About {gb(search.DownloadMB)} GB, once." on={filesStarted} showDetail={filesStarted || details}>
    {#snippet control()}
      {#if search.Installing}
        <span class="state">Downloading</span>
      {:else if filesStarted}
        <span class="state on"><Icon name="check" size={15} />On</span>
      {:else}
        <button type="button" class="btn" aria-expanded={details} onclick={() => (details = !details)}>{details ? "Hide" : "Set up"}</button>
      {/if}
    {/snippet}
    {#snippet detail()}
      {#if search.Installing}
        <ProgressBar percent={percent(search.Done, search.Total)} label={search.StepName} />
        <p class="help">Step {search.Step} of {search.Steps}. Carry on; the next screen picks the folders.</p>
      {:else if filesStarted}
        <p class="help">Installed. The next screen picks the folders; nothing is read until you start it.</p>
      {:else if details}
        <FileDetails {search} error={fileError} {onenable} onskip={() => (details = false)} {onchoose} {onreset} />
      {/if}
    {/snippet}
  </Offer>
</div>

<p class="help more">
  Make events in Omni's calendar (<kbd>cal</kbd> in the bar) and export them to Google Calendar. More in Settings (<kbd>Ctrl+,</kbd>): your Google,
  iCloud or Outlook calendars, quicklinks, snippets, a hotkey for any app.
</p>

<style>
  /* What works already, as small chips: it is a list to glance at, not to read. */
  .ready {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .ready li {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 11px 6px 9px;
    border-radius: var(--r-pill);
    background: var(--tile);
    color: var(--text-2);
    font: 540 var(--t-s)/1 var(--sans);
  }
  .ready li :global(svg) {
    color: var(--chrome);
  }
  .group :global(.offer + .offer) {
    border-top: 1px solid var(--line);
  }
  .state {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--text-3);
    font: 540 var(--t-m)/1 var(--sans);
  }
  .state.on {
    color: var(--chrome);
  }
  .more {
    margin-top: 16px;
  }
</style>
