<script lang="ts">
  import Fades from "../Fades.svelte";
  import { Dictation, OmniAI } from "../../../bindings/omni/internal/settingsui";
  import type { DictationView, OmniAIView } from "../../../bindings/omni/internal/settingsui";
  import { wordsWrong } from "../dictation";
  import Offer from "./Offer.svelte";
  import ProgressBar from "../ProgressBar.svelte";

  interface Props {
    ai: OmniAIView | null;
    dictation: DictationView | null;
    /** Asks the guide to read Omni AI's state again after a change. */
    refreshAI: () => Promise<void>;
    /** Asks the guide to read dictation's state again after a change. */
    refreshDictation: () => Promise<void>;
  }
  let { ai, dictation, refreshAI, refreshDictation }: Props = $props();

  // Dictation: the model is picked here and nothing is downloaded until its button is pressed.
  let chosen = $state("");
  let dictError = $state("");
  const picked = $derived(dictation?.Models?.find((m) => m.ID === (chosen || dictation.Model)));
  const isOn = $derived(!!dictation?.Enabled && !!picked?.Installed && picked.ID === dictation.Model);
  async function runDictation(action: () => Promise<string | void>) {
    dictError = (await action()) ?? "";
    await refreshDictation();
  }

  // Omni AI: one download the person starts, then a switch.
  let aiError = $state("");
  const needsDownload = $derived(!!ai && !ai.Custom.On && (!ai.Installed || ai.NeedsUpdate));
  async function runAI(action: () => Promise<string | void>) {
    aiError = (await action()) ?? "";
    await refreshAI();
  }

  const percent = (done: number, total: number) => (total > 0 ? Math.min(100, Math.round((done / total) * 100)) : null);
  const gb = (mb: number) => (mb / 1024).toFixed(1);
</script>

<h2>Dictation and AI chat</h2>
<p class="lede">Both run on this computer with a model you download once. Not now? Skip it: Settings downloads, switches on or off, and deletes them whenever you like.</p>

{#if dictation?.Supported}
  <h3 class="group-title">Dictation</h3>
  <p class="help intro">Hold {dictation.Key.replaceAll("+", " + ")} and speak; let go and the words are pasted into any program. Nothing you say leaves this computer. Pick a speech model:</p>
  <div class="models" role="radiogroup" aria-label="Speech model">
    {#each dictation.Models ?? [] as model (model.ID)}
      {@const on = model.ID === picked?.ID}
      <button type="button" class="model" class:on role="radio" aria-checked={on} onclick={() => (chosen = model.ID)}>
        <span class="ring" class:ready={model.Installed} aria-hidden="true"></span>
        <span class="about">
          <span class="title">
            {model.Name}
            {#if model.GPUOnly}<span class="tag">Graphics card</span>{/if}
            {#if model.Installed}<span class="tag">Downloaded</span>{/if}
          </span>
          <span class="line">{model.About}</span>
          <span class="facts">{model.SizeMB} MB · {wordsWrong(model.WordsPerError)}</span>
        </span>
      </button>
    {/each}
  </div>

  <div class="act">
    {#if dictation.Installing}
      <ProgressBar percent={percent(dictation.Done, dictation.Total)} label={dictation.Step} />
      <div class="row">
        <p class="help">It switches on by itself when done; carry on meanwhile.</p>
        <button type="button" class="btn quiet" onclick={() => runDictation(() => Dictation.CancelInstall())}>Cancel</button>
      </div>
    {:else if isOn}
      <p class="help on">On. Hold {dictation.Key.replaceAll("+", " + ")} and speak. Settings has the other models, and Delete.</p>
    {:else if picked}
      <div class="row">
        <p class="help">{picked.Installed ? "Already on this computer." : `Downloads ${picked.SizeMB} MB, once.`}</p>
        <button type="button" class="btn" onclick={() => runDictation(() => Dictation.TurnOnWith(picked.ID))}>
          {picked.Installed ? "Turn on" : `Download ${picked.SizeMB} MB and turn on`}
        </button>
      </div>
    {/if}
    {#if dictation.Error}<p class="error">The download failed: {dictation.Error}</p>{/if}
    {#if dictError}<p class="error">{dictError}</p>{/if}
    <Fades bind:text={dictError} />
  </div>
  <p class="help build">
    Build on it: a script with an <span class="mono">@omni.dictation</span> line gets what you say before it is pasted, so “todo, buy milk” can
    become a to-do. Other programs and AI apps can use the speech model too. Settings, Dictation, Build on it.
  </p>
{/if}

{#if ai}
  <h3 class="group-title">AI chat</h3>
  <div class="group">
    <Offer icon="chat" title="Omni AI" blurb="Chat with a model that runs on this computer (ask:)." on={ai.Enabled || ai.Installing} showDetail={ai.Installing || !!ai.Error || aiError !== ""}>
      {#snippet control()}
        {#if ai.Installing}
          <button type="button" class="btn quiet" onclick={() => runAI(() => OmniAI.CancelInstall())}>Cancel</button>
        {:else if needsDownload}
          <button type="button" class="btn" onclick={() => runAI(() => OmniAI.TurnOn())}>Download {gb(ai.DownloadMB)} GB</button>
        {:else}
          <input
            type="checkbox"
            class="switch"
            aria-label="Omni AI"
            checked={ai.Enabled}
            onchange={(e) => runAI(e.currentTarget.checked ? () => OmniAI.TurnOn() : () => OmniAI.TurnOff())}
          />
        {/if}
      {/snippet}
      {#snippet detail()}
        {#if ai.Installing}
          <ProgressBar percent={percent(ai.Done, ai.Total)} label="Downloading Omni AI" />
          <p class="help">Step {ai.Step} of {ai.Steps}. It switches on by itself when done; carry on meanwhile.</p>
        {/if}
        {#if ai.Error}<p class="error">The download failed: {ai.Error}</p>{/if}
        {#if aiError}<p class="error">{aiError}</p>{/if}
        <Fades bind:text={aiError} />
      {/snippet}
    </Offer>
  </div>
{/if}

<p class="help more">Settings (<kbd>Ctrl+,</kbd>) has Dictation and Omni AI pages to download, switch off or delete a model later, and free its space.</p>

<style>
  .intro {
    margin: 0 0 10px;
  }
  .models {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .model {
    display: flex;
    align-items: flex-start;
    gap: 14px;
    padding: 13px 16px;
    border: 1px solid var(--line);
    border-radius: var(--r-l);
    background: color-mix(in srgb, var(--ink) 2.5%, transparent);
    color: inherit;
    text-align: left;
    font: inherit;
    cursor: pointer;
    transition:
      border-color var(--fast),
      background-color var(--fast);
  }
  .model:hover:not(.on) {
    border-color: color-mix(in srgb, var(--ink) 16%, transparent);
  }
  .model.on {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
    background: color-mix(in srgb, var(--chrome) 6%, transparent);
  }
  .model:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: -1px;
  }
  /* A radio's ring: dashed for a model that is not here yet, solid for one that is, filled with the accent for the pick. */
  .ring {
    flex: none;
    width: 16px;
    height: 16px;
    margin-top: 1px;
    box-sizing: border-box;
    border: 1.5px dashed var(--text-3);
    border-radius: var(--r-round);
    transition:
      border-color var(--fast),
      box-shadow 0.15s;
  }
  .ring.ready {
    border-style: solid;
  }
  .model.on .ring {
    border-color: var(--chrome);
    box-shadow:
      inset 0 0 0 3px var(--plate),
      inset 0 0 0 8px var(--chrome);
  }
  .about {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }
  .title {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    font: 620 var(--t-l)/1.25 var(--sans);
  }
  .tag {
    padding: 3px 7px;
    border-radius: var(--r-pill);
    background: var(--tile);
    color: var(--text-2);
    font: 540 var(--t-xs)/1 var(--sans);
  }
  .line {
    color: var(--text-2);
    font-size: var(--t-m);
    line-height: 1.4;
  }
  .facts {
    color: var(--text-3);
    font-size: var(--t-s);
    font-variant-numeric: tabular-nums;
  }
  .act {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-top: 12px;
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .help.on {
    color: var(--chrome);
  }
  .more {
    margin-top: 16px;
  }
  .build {
    margin-top: 8px;
  }
  .mono {
    font-family: var(--mono);
    font-size: 0.95em;
  }
</style>
