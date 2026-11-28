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
  const downloaded = $derived(page?.Models?.filter((m) => m.Installed) ?? []);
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
  <div class="group">
    <div class="item">
      <span class="text">
        <label class="name" for="dictation-model">Use</label>
        {#if chosen}<span class="sub">{chosen.About} {wordsWrong(chosen.WordsPerError)} on clear speech.</span>{/if}
      </span>
      <select id="dictation-model" value={page.Model} disabled={downloaded.length === 0} onchange={(e) => run(() => Dictation.Choose(e.currentTarget.value))}>
        {#if !chosen?.Installed}<option value={page.Model}>{chosen?.Name ?? page.Model} (not downloaded)</option>{/if}
        {#each downloaded as model (model.ID)}<option value={model.ID}>{model.Name}</option>{/each}
      </select>
    </div>
  </div>
  {#if chosen}
    <p class="group-note"><button type="button" class="link" onclick={() => Browser.OpenURL(chosen!.License)}>{chosen.Name}'s licence</button></p>
  {/if}

  <h3 class="group-title">Models</h3>
  <div class="group">
    {#each page.Models ?? [] as model (model.ID)}
      {@const downloading = page.Installing && page.InstallModel === model.ID}
      <div class="item">
        <span class="text">
          <span class="name">{model.Name}{#if model.GPUOnly}<span class="tag">Graphics card</span>{/if}</span>
          <span class="sub">
            {#if downloading}{page.Step}{#if page.Total > 0}, {percent}%{/if}{:else}{model.SizeMB} MB · {wordsWrong(model.WordsPerError)}{/if}
          </span>
        </span>
        <span class="end">
          {#if downloading}
            <button type="button" class="btn" onclick={() => run(() => Dictation.CancelInstall())}>Cancel</button>
          {:else if deleting === model.ID}
            <button type="button" class="btn danger" onclick={() => { deleting = ""; run(() => Dictation.Remove(model.ID)); }}>Delete {model.SizeMB} MB</button>
            <button type="button" class="btn quiet" onclick={() => (deleting = "")}>Keep</button>
          {:else if model.Installed}
            {#if model.ID === page.Model}
              <span class="in-use">In use</span>
            {:else}
              <button type="button" class="btn" onclick={() => run(() => Dictation.Choose(model.ID))}>Use</button>
            {/if}
            {#if model.ID !== page.Model || !page.Enabled}
              <button type="button" class="btn quiet" onclick={() => (deleting = model.ID)}>Delete…</button>
            {/if}
          {:else}
            <button type="button" class="btn" disabled={page.Installing} onclick={() => run(() => Dictation.Download(model.ID))}>Download</button>
          {/if}
        </span>
      </div>
    {/each}
  </div>
  <p class="group-note">Keep several and switch between them; each is downloaded once. Accuracy is the model's published figure on clear read speech.</p>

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
  .tag {
    margin-left: 8px;
    padding: 2px 7px;
    border-radius: 999px;
    background: var(--tile);
    color: var(--text-3);
    font: 550 10.5px/1 var(--sans);
    vertical-align: 1px;
  }
  .in-use {
    padding: 0 6px;
    color: var(--chrome);
    font: 600 12px/1 var(--sans);
  }
</style>
