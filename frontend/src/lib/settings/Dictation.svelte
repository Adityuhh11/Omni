<script lang="ts">
  import { onMount } from "svelte";
  import { Browser } from "@wailsio/runtime";
  import { Dictation } from "../../../bindings/omni/internal/settingsui";
  import type { DictationView } from "../../../bindings/omni/internal/settingsui";
  import { wordsWrong } from "../dictation";

  let page = $state<DictationView | null>(null);
  let error = $state("");
  let clearing = $state(false);
  let customKey = $state("");
  let deleting = $state(""); // the model whose Delete is waiting for a second press
  let menu = $state(""); // the model whose menu is open

  function toggleMenu(id: string) {
    menu = menu === id ? "" : id;
    deleting = "";
  }

  /** A click outside the open menu, or Esc, closes it. */
  function closeMenu(event: Event) {
    if (!menu) return;
    if (event instanceof KeyboardEvent ? event.key === "Escape" : !(event.target as Element).closest?.(".side")) {
      menu = "";
      deleting = "";
    }
  }

  const refresh = async () => {
    page = await Dictation.View();
  };

  // While a download runs the page asks every second for its progress; otherwise for where the model is.
  onMount(() => {
    refresh();
    const timer = setInterval(refresh, 1000);
    return () => clearInterval(timer);
  });

  /** Runs a change, shows why it was refused, and shows the page as it is now. */
  async function run(action: () => Promise<string | void>) {
    error = (await action()) ?? "";
    await refresh();
  }

  // Keys that are easy to hold and rarely used for anything else; a chord of one's own goes in the field below them.
  const KEYS = ["Ctrl+Win", "RightCtrl", "RightAlt", "Ctrl+Shift", "F8", "F9"];
  const keyLabels: Record<string, string> = { "Ctrl+Win": "Ctrl + Win", RightCtrl: "Right Ctrl", RightAlt: "Right Alt", "Ctrl+Shift": "Ctrl + Shift" };

  const percent = $derived(page && page.Total > 0 ? Math.min(100, Math.round((page.Done / page.Total) * 100)) : 0);
  const chosen = $derived(page?.Models?.find((m) => m.ID === page?.Model));
  // Downloading the model dictation is set to use (turning it on); another model's download shows in its own row.
  const fetchingChosen = $derived(!!page?.Installing && page.InstallModel === page.Model);
  const megabytes = (bytes: number) => (bytes / (1024 * 1024)).toFixed(0);
  const minutesLabel = (m: number) => (m === 0 ? "Never" : m === 1 ? "1 minute" : m < 60 ? `${m} minutes` : "1 hour");
  const daysLabel = (d: number) => (d === 0 ? "For good" : d === 365 ? "A year" : `${d} days`);
  const deviceText = (loaded: string) => (loaded.toLowerCase().startsWith("cpu") ? "the processor" : "the graphics card");

  const headline = $derived.by(() => {
    if (!page) return "";
    if (!page.Supported) return "Not on the Mac yet";
    if (fetchingChosen) return "Downloading";
    if (!chosen?.Installed) return "Not installed";
    return page.Enabled ? "On" : "Off";
  });
  const status = $derived.by(() => {
    if (!page || !page.Enabled) return "";
    if (page.Problem) return page.Problem;
    if (page.Loaded) return `Ready, on ${deviceText(page.Loaded)}.`;
    return "The model loads when you start speaking.";
  });
</script>

<svelte:window onclick={closeMenu} onkeydown={closeMenu} />

<h2>Dictation</h2>

{#if page}
  <h3 class="group-title">Speak into any program: nothing you say leaves this computer</h3>
  <div class="group">
    <div class="item">
      <span class="who">
        <span class="dot" class:on={page.Enabled && !page.Problem} class:bad={!!page.Problem || !!page.Error} aria-hidden="true"></span>
        <span class="text">
          <span class="name">{headline}</span>
          {#if status}<span class="sub">{status}</span>{:else if page.Supported && chosen?.Installed}<span class="sub">Installed and off</span>{/if}
        </span>
      </span>
      <span class="end">
        {#if page.Enabled && page.Loaded}
          <button type="button" class="btn quiet" onclick={() => run(() => Dictation.Unload())}>Unload</button>
        {/if}
        {#if fetchingChosen}
          <button type="button" class="btn" onclick={() => run(() => Dictation.CancelInstall())}>Cancel</button>
        {:else if page.Enabled}
          <button type="button" class="btn" onclick={() => run(() => Dictation.TurnOff())}>Turn off</button>
        {:else}
          <button type="button" class="btn primary" disabled={!page.Supported || (page.Installing && !chosen?.Installed)} onclick={() => run(() => Dictation.TurnOn())}>
            {chosen?.Installed ? "Turn on" : "Download and turn on"}
          </button>
        {/if}
      </span>
    </div>
    {#if fetchingChosen}
      <div class="item stack">
        <div class="bar" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={percent} aria-label={page.Step}>
          <div class="fill" style:transform="scaleX({(page.Total > 0 ? percent : 4) / 100})"></div>
        </div>
        <span class="sub">{page.Step}{#if page.Total > 0}, {megabytes(page.Done)} of {megabytes(page.Total)} MB{/if}. It goes on if you close this window.</span>
      </div>
    {:else if page.Supported && !chosen?.Installed}
      <p class="item sub">Downloaded once from {(page.Hosts ?? []).join(" and ")}: the speech model you choose below and the program that runs it.</p>
    {/if}
    {#if page.Error}<p class="item error">The last download failed: {page.Error}</p>{/if}
    {#if error}<p class="item error">{error}</p>{/if}
  </div>
  <p class="group-note">Hold the key and speak, let go to paste. Tap it to speak hands-free until you press it again. Esc cancels.</p>

  <h3 class="group-title">Speech model</h3>
  <div class="models" role="radiogroup" aria-label="Speech model">
    {#each page.Models ?? [] as model (model.ID)}
      {@const inUse = model.ID === page.Model}
      {@const downloading = page.Installing && page.InstallModel === model.ID}
      <div class="model" class:in-use={inUse} class:ready={model.Installed}>
        <button type="button" class="pick" role="radio" aria-checked={inUse} disabled={!model.Installed || inUse} onclick={() => run(() => Dictation.Choose(model.ID))}>
          <span class="ring" aria-hidden="true"></span>
          <span class="about">
            <span class="title">
              {model.Name}
              {#if inUse}<span class="tag">In use</span>{/if}
              {#if model.GPUOnly}<span class="tag">Graphics card</span>{/if}
            </span>
            <span class="line">{model.About}</span>
            <span class="facts">
              {#if downloading}{page.Step}{#if page.Total > 0} · {percent}%{/if}{:else}{model.SizeMB} MB · {wordsWrong(model.WordsPerError)}{model.Installed ? "" : " · not downloaded"}{/if}
            </span>
          </span>
        </button>
        <div class="side">
          {#if downloading}
            <button type="button" class="btn quiet" onclick={() => run(() => Dictation.CancelInstall())}>Cancel</button>
          {:else if !model.Installed}
            <button type="button" class="btn" disabled={page.Installing} onclick={() => run(() => Dictation.Download(model.ID))}>Download</button>
          {/if}
          <button type="button" class="more" aria-label="More for {model.Name}" aria-haspopup="menu" aria-expanded={menu === model.ID} onclick={() => toggleMenu(model.ID)}>
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor" aria-hidden="true"><circle cx="5.5" cy="12" r="1.6" /><circle cx="12" cy="12" r="1.6" /><circle cx="18.5" cy="12" r="1.6" /></svg>
          </button>
          {#if menu === model.ID}
            <div class="menu" role="menu">
              {#if model.Installed && !inUse}
                <button type="button" role="menuitem" onclick={() => { menu = ""; run(() => Dictation.Choose(model.ID)); }}>Use this model</button>
              {/if}
              {#if !model.Installed && !downloading}
                <button type="button" role="menuitem" disabled={page.Installing} onclick={() => { menu = ""; run(() => Dictation.Download(model.ID)); }}>Download {model.SizeMB} MB</button>
              {/if}
              <button type="button" role="menuitem" onclick={() => { menu = ""; Browser.OpenURL(model.License); }}>Licence</button>
              {#if model.Installed}
                <hr />
                {#if inUse && page.Enabled}
                  <span class="note">Choose another model, or turn dictation off, to delete this one.</span>
                {:else if deleting === model.ID}
                  <button type="button" role="menuitem" class="danger" onclick={() => { menu = ""; deleting = ""; run(() => Dictation.Remove(model.ID)); }}>Delete {model.SizeMB} MB for good</button>
                {:else}
                  <button type="button" role="menuitem" class="danger" onclick={() => (deleting = model.ID)}>Delete…</button>
                {/if}
              {/if}
            </div>
          {/if}
        </div>
        {#if downloading}
          <div class="progress" aria-hidden="true"><div style:transform="scaleX({(page.Total > 0 ? percent : 3) / 100})"></div></div>
        {/if}
      </div>
    {/each}
  </div>
  <p class="group-note">Click a downloaded model to use it. Keep as many as you like; accuracy is each model's published figure on clear read speech.</p>

  <h3 class="group-title">Behaviour</h3>
  <div class="group">
    <div class="item">
      <span class="text">
        <label class="name" for="dictation-key">Key</label>
        <span class="sub">Held to speak, tapped to speak hands-free</span>
      </span>
      <select id="dictation-key" value={KEYS.includes(page.Key) ? page.Key : "other"} onchange={(e) => {
        const v = e.currentTarget.value;
        if (v !== "other") run(() => Dictation.SetKey(v));
        else customKey = page!.Key;
      }}>
        {#each KEYS as key}<option value={key}>{keyLabels[key] ?? key}{key === page.DefaultKey ? " (usual)" : ""}</option>{/each}
        <option value="other">Another…</option>
      </select>
    </div>
    {#if !KEYS.includes(page.Key) || customKey}
      <div class="item">
        <span class="text">
          <label class="name" for="dictation-chord">Your own key</label>
          <span class="sub">Ctrl, Shift, Alt, Win, their Left and Right forms, F1 to F24, joined with +</span>
        </span>
        <input id="dictation-chord" type="text" class="mono" placeholder="RightShift+F9" value={customKey || page.Key} oninput={(e) => (customKey = e.currentTarget.value)} onchange={() => run(() => Dictation.SetKey(customKey.trim()))} spellcheck="false" />
      </div>
    {/if}
    <div class="item">
      <label class="name" for="dictation-device">Run the model on</label>
      <select id="dictation-device" value={page.Device} onchange={(e) => run(() => Dictation.SetDevice(e.currentTarget.value))}>
        <option value="auto">The graphics card if there is one</option>
        <option value="cpu">The processor</option>
      </select>
    </div>
    {#if page.Device === "cpu" && chosen?.GPUOnly}
      <p class="item warn">{chosen.Name} is slow on the processor: a sentence can take several seconds. Parakeet Light is quick there.</p>
    {/if}
    <div class="item">
      <span class="text">
        <label class="name" for="dictation-unload">Unload it after</label>
        <span class="sub">Frees its memory; the next dictation loads it again in about a second</span>
      </span>
      <select id="dictation-unload" value={String(page.UnloadAfterMinutes)} onchange={(e) => run(() => Dictation.SetUnload(Number(e.currentTarget.value)))}>
        {#each page.UnloadChoices ?? [] as minutes}<option value={String(minutes)}>{minutesLabel(minutes)}</option>{/each}
      </select>
    </div>
  </div>

  <h3 class="group-title">History</h3>
  <div class="group">
    <label class="item">
      <span class="text">
        <span class="name">Keep what I dictate</span>
        <span class="sub">The text, when, and the program and site it went to, on this computer only</span>
      </span>
      <input type="checkbox" class="switch" checked={page.KeepHistory} onchange={(e) => run(() => Dictation.SetHistory(e.currentTarget.checked, page!.HistoryDays))} />
    </label>
    <div class="item">
      <label class="name" for="dictation-days">Keep it for</label>
      <select id="dictation-days" value={String(page.HistoryDays)} disabled={!page.KeepHistory} onchange={(e) => run(() => Dictation.SetHistory(page!.KeepHistory, Number(e.currentTarget.value)))}>
        {#each page.HistoryChoices ?? [] as days}<option value={String(days)}>{daysLabel(days)}</option>{/each}
      </select>
    </div>
    <div class="item">
      <span class="name">{page.Count === 0 ? "Nothing kept" : page.Count === 1 ? "1 dictation kept" : `${page.Count} dictations kept`}</span>
      <span class="end">
        <button type="button" class="btn" onclick={() => Dictation.OpenHistory()}>Open history</button>
        {#if clearing}
          <button type="button" class="btn danger" onclick={() => { clearing = false; run(() => Dictation.ClearHistory()); }}>Clear history</button>
          <button type="button" class="btn quiet" onclick={() => (clearing = false)}>Keep</button>
        {:else}
          <button type="button" class="btn" disabled={page.Count === 0} onclick={() => (clearing = true)}>Clear…</button>
        {/if}
      </span>
    </div>
  </div>
{/if}

<style>
  label.item {
    cursor: pointer;
  }
  /* The models are cards: a downloaded one is chosen by clicking it, and the rest of what can be done with it is in its menu. */
  .models {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .model {
    position: relative;
    display: flex;
    align-items: center;
    gap: 8px;
    padding-right: 10px;
    border: 1px solid var(--line);
    border-radius: 14px;
    background: color-mix(in srgb, var(--ink) 2.5%, transparent);
    transition: border-color 0.15s, background-color 0.15s;
  }
  .model.ready:not(.in-use):hover {
    border-color: color-mix(in srgb, var(--ink) 16%, transparent);
    background: color-mix(in srgb, var(--ink) 4.5%, transparent);
  }
  .model.in-use {
    border-color: color-mix(in srgb, var(--chrome) 45%, transparent);
    background: color-mix(in srgb, var(--chrome) 6%, transparent);
  }
  .pick {
    display: flex;
    flex: 1;
    align-items: flex-start;
    gap: 14px;
    min-width: 0;
    padding: 14px 6px 14px 16px;
    border: 0;
    border-radius: 14px;
    background: transparent;
    color: inherit;
    text-align: left;
    font: inherit;
  }
  .model.ready:not(.in-use) .pick {
    cursor: pointer;
  }
  .pick:disabled {
    cursor: default;
  }
  .pick:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: -1px;
  }
  /* A radio's ring: hollow for a downloaded model, dashed for one that is not here yet, filled with the accent for the one in use. */
  .ring {
    flex: none;
    width: 16px;
    height: 16px;
    margin-top: 1px;
    box-sizing: border-box;
    border: 1.5px dashed var(--text-3);
    border-radius: 50%;
    transition: border-color 0.15s, box-shadow 0.15s;
  }
  .model.ready .ring {
    border-style: solid;
  }
  .model.in-use .ring {
    border-color: var(--chrome);
    box-shadow: inset 0 0 0 3px var(--plate), inset 0 0 0 8px var(--chrome);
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
    color: var(--text);
    font: 580 14px/1.25 var(--sans);
  }
  .tag {
    padding: 3px 7px;
    border-radius: 999px;
    background: var(--tile);
    color: var(--text-2);
    font: 550 10.5px/1 var(--sans);
  }
  .line {
    color: var(--text-2);
    font-size: 12.5px;
    line-height: 1.4;
  }
  .facts {
    color: var(--text-3);
    font-size: 11.5px;
    font-variant-numeric: tabular-nums;
  }
  .side {
    position: relative;
    display: flex;
    flex: none;
    align-items: center;
    gap: 4px;
  }
  .more {
    display: grid;
    place-items: center;
    width: 30px;
    height: 30px;
    padding: 0;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
    transition: background-color 0.12s, color 0.12s;
  }
  .more:hover,
  .more[aria-expanded="true"] {
    background: var(--tile);
    color: var(--text);
  }
  .more:focus-visible {
    outline: 1px solid var(--chrome);
    outline-offset: 1px;
  }
  .menu {
    position: absolute;
    top: calc(100% + 6px);
    right: 0;
    z-index: 10;
    display: flex;
    flex-direction: column;
    min-width: 200px;
    max-width: 260px;
    padding: 5px;
    border: 1px solid var(--line);
    border-radius: 12px;
    background: var(--glass-raised);
    backdrop-filter: var(--glass-blur);
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45);
    animation: open 120ms var(--ease) backwards;
  }
  @keyframes open {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
  }
  .menu button {
    padding: 8px 10px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--text);
    font: 500 13px/1.2 var(--sans);
    text-align: left;
    cursor: pointer;
  }
  .menu button:hover:not(:disabled),
  .menu button:focus-visible {
    outline: none;
    background: var(--lift);
  }
  .menu button:disabled {
    color: var(--text-3);
    cursor: default;
  }
  .menu .danger {
    color: var(--danger);
  }
  .menu .danger:hover {
    background: color-mix(in srgb, var(--danger) 14%, transparent);
  }
  .menu hr {
    width: 100%;
    margin: 4px 0;
    border: 0;
    border-top: 1px solid var(--line);
  }
  .menu .note {
    padding: 6px 10px;
    color: var(--text-3);
    font-size: 11.5px;
    line-height: 1.4;
  }
  .progress {
    position: absolute;
    right: 14px;
    bottom: 0;
    left: 14px;
    height: 2px;
    overflow: hidden;
    border-radius: 1px;
    background: var(--tile);
  }
  .progress div {
    height: 100%;
    background: var(--chrome);
    transform-origin: left;
    transition: transform 0.4s linear;
  }
  @media (prefers-reduced-motion: reduce) {
    .menu {
      animation: none;
    }
  }
</style>
