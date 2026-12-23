<script lang="ts">
  import DotText from "../DotText.svelte";
  import Fades from "../Fades.svelte";
  import { Service as Settings } from "../../../bindings/omni/internal/settingsui";
  import type { View } from "../../../bindings/omni/internal/settingsui";
  import { applyLook } from "../theme";
  import LookPicker from "./LookPicker.svelte";

  let { view }: { view: View } = $props();

  // The form starts from the settings as they were when the page opened and then owns its own values.
  // svelte-ignore state_referenced_locally
  let lift = $state(view.SelectionEffect);
  // svelte-ignore state_referenced_locally
  let theme = $state(view.Theme);
  // svelte-ignore state_referenced_locally
  let ring = $state(view.Ring);
  // svelte-ignore state_referenced_locally
  let style = $state(view.Style);
  // svelte-ignore state_referenced_locally
  let accent = $state(view.Accent);
  // Settings reads the view again whenever its window is shown (a window made ahead of time was loaded before the last change), so the
  // look follows it; without this the picker keeps showing what was saved when the page first loaded.
  $effect(() => {
    theme = view.Theme;
    style = view.Style;
    accent = view.Accent;
    ring = view.Ring;
    lift = view.SelectionEffect;
    Settings.Look().then((look) => ((barBorder = look.BarBorder), (liquid = look.Liquid)));
  });
  let barBorder = $state(true);
  let liquid = $state(true);
  let error = $state("");
  let saved = $state(false);
  let savedTimer: ReturnType<typeof setTimeout> | undefined;

  function flashSaved() {
    saved = true;
    clearTimeout(savedTimer);
    savedTimer = setTimeout(() => (saved = false), 1800);
  }

  async function saveLift() {
    error = await Settings.SetSelectionEffect(lift);
    if (error !== "") lift = !lift;
    else flashSaved();
  }

  async function saveRing() {
    applyLook({ Ring: ring });
    error = await Settings.SetRing(ring);
    if (error !== "") applyLook({ Ring: (ring = !ring) });
    else flashSaved();
  }

  async function saveLiquid() {
    applyLook({ Liquid: liquid });
    error = await Settings.SetLiquid(liquid);
    if (error !== "") applyLook({ Liquid: (liquid = !liquid) });
    else flashSaved();
  }

  async function saveBarBorder() {
    applyLook({ BarBorder: barBorder });
    error = await Settings.SetBarBorder(barBorder);
    if (error !== "") applyLook({ BarBorder: (barBorder = !barBorder) });
    else flashSaved();
  }
</script>

<div class="head-row">
  <h2><DotText text="Look" /></h2>
  <p class="ok" aria-live="polite">{saved ? "Saved" : ""}</p>
</div>

<div class="group first">
  <LookPicker bind:style bind:theme bind:accent onsaved={flashSaved} />
</div>

<h3 class="group-title">Details</h3>
<div class="group">
  {#if theme !== "glass" && style === "classic"}
    <label class="item">
      <span class="text">
        <span class="name">Metal ring</span>
        <span class="sub">The flowing ring around the search bar and the Omni AI box</span>
      </span>
      <input type="checkbox" class="switch" bind:checked={ring} onchange={saveRing} />
    </label>
  {/if}
  {#if theme === "glass"}
    <label class="item">
      <span class="text">
        <span class="name">Bar edge</span>
        <span class="sub">A thin line in the accent colour round the search bar; off, the bar only glows while you type</span>
      </span>
      <input type="checkbox" class="switch" bind:checked={barBorder} onchange={saveBarBorder} />
    </label>
    <label class="item">
      <span class="text">
        <span class="name">Liquid light</span>
        <span class="sub">A faint glow in the accent colour that drifts slowly through the search bar, the results and the quick-open tiles</span>
      </span>
      <input type="checkbox" class="switch" bind:checked={liquid} onchange={saveLiquid} />
    </label>
  {/if}
  <label class="item">
    <span class="text">
      <span class="name">Lift the selected result</span>
      <span class="sub">While moving through results with the arrow keys</span>
    </span>
    <input type="checkbox" class="switch" bind:checked={lift} onchange={saveLift} />
  </label>
</div>

{#if error}<p class="error">{error}</p>{/if}
<Fades bind:text={error} />

<style>
  .first {
    margin-top: 20px;
  }
  label.item {
    cursor: pointer;
  }
</style>
