<script lang="ts">
  import Fades from "../Fades.svelte";
  import { Service as Settings } from "../../../bindings/omni/internal/settingsui";
  import { ACCENTS, applyLook, STYLES, THEMES } from "../theme";
  import { dotsOf } from "../dots";
  import ColorPicker from "./ColorPicker.svelte";

  interface Props {
    /** The style, theme and accent in use; a change is applied to every window, saved, and reported here. */
    style: string;
    theme: string;
    accent: string;
    /** Called after a change was saved. */
    onsaved?: () => void;
  }
  let { style = $bindable(), theme = $bindable(), accent = $bindable(), onsaved = () => {} }: Props = $props();

  let error = $state("");

  async function saveStyle(id: string) {
    const before = style;
    style = id;
    applyLook({ Style: id });
    error = await Settings.SetStyle(id);
    if (error !== "") {
      style = before;
      applyLook({ Style: before });
    } else onsaved();
  }

  async function saveTheme(id: string) {
    const before = theme;
    theme = id;
    applyLook({ Theme: id });
    error = await Settings.SetTheme(id);
    if (error !== "") {
      theme = before;
      applyLook({ Theme: before });
    } else onsaved();
  }

  async function saveAccent(id: string) {
    const before = accent;
    accent = id;
    applyLook({ Accent: id });
    error = await Settings.SetAccent(id);
    if (error !== "") {
      accent = before;
      applyLook({ Accent: before });
    } else onsaved();
  }

  // A colour of their own is shown on the page while the picker is still open, and saved when it lets go.
  const previewAccent = (hex: string) => applyLook({ Accent: hex });
  const isCustom = $derived(!ACCENTS.some((a) => a.id === accent));
  let picking = $state(false);
  const accentName = $derived(ACCENTS.find((a) => a.id === accent)?.label ?? accent);
  // The picker opens on the colour in use: a custom one, or the preset's own.
  const pickerStart = $derived(isCustom ? accent : (ACCENTS.find((a) => a.id === accent)?.swatch ?? "#f2601d"));
</script>

<div class="item stack">
  <span class="name" id="style-label">Style</span>
  <div class="tiles wide" role="radiogroup" aria-labelledby="style-label">
    {#each STYLES as s (s.id)}
      <button type="button" role="radio" aria-checked={style === s.id} class:on={style === s.id} onclick={() => saveStyle(s.id)}>
        <!-- Each is drawn in its own shapes, whichever the page wears: a clock on a plate, with a row picked under it. -->
        <span class="preview style {s.id}">
          {#if s.id === "matrix"}
            {#each "25" as digit}
              <svg viewBox="-0.6 -0.6 5.2 7.2">{#each dotsOf(digit) as d}{#if d.lit}<circle cx={d.x} cy={d.y} r="0.44" />{/if}{/each}</svg>
            {/each}
          {:else if s.id === "eclipse"}<i class="sun"></i>
          {:else if s.id === "loud"}<em>25</em>
          {:else}25{/if}
          <b></b>
        </span>
        <span class="label">{s.label}</span>
      </button>
    {/each}
  </div>
</div>
<div class="item stack">
  <span class="name" id="theme-label">Theme</span>
  <div class="tiles" role="radiogroup" aria-labelledby="theme-label">
    {#each THEMES as t (t.id)}
      <button type="button" role="radio" aria-checked={theme === t.id} class:on={theme === t.id} onclick={() => saveTheme(t.id)}>
        <span class="preview" style:background={t.plate} style:color={t.text}>
          Aa
          <i></i>
        </span>
        <span class="label">{t.label}</span>
      </button>
    {/each}
  </div>
</div>
<div class="item stack">
  <div class="head">
    <span class="name" id="accent-label">Accent</span>
    <span class="sub" aria-live="polite">{accentName}</span>
  </div>
  <div class="swatches" role="radiogroup" aria-labelledby="accent-label">
    {#each ACCENTS as a (a.id)}
      <button type="button" role="radio" aria-checked={accent === a.id} aria-label={a.label} title={a.label} class:on={accent === a.id} style:--dot={a.swatch} onclick={() => saveAccent(a.id)}></button>
    {/each}
    <span class="anchor">
      <!-- the picker closes on a press anywhere outside it; this button's own press is not one, or its click would only reopen it -->
      <button
        type="button"
        class="custom"
        class:on={isCustom}
        aria-label="Choose any colour"
        title={picking ? undefined : "Any colour"}
        aria-haspopup="dialog"
        aria-expanded={picking}
        style:--dot={isCustom ? accent : null}
        onpointerdown={(event) => event.stopPropagation()}
        onclick={() => (picking = !picking)}
      ></button>
      {#if picking}
        <ColorPicker value={pickerStart} onpreview={previewAccent} oncommit={saveAccent} onclose={() => (picking = false)} />
      {/if}
    </span>
  </div>
</div>
{#if error}<p class="error">{error}</p>{/if}
<Fades bind:text={error} />

<style>
  /* The themes as small previews of their plate and type: what a theme looks like is the whole choice. */
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(88px, 1fr));
    gap: 16px 10px;
  }
  .tiles.wide {
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  }
  .tiles button {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--text-2);
    font: 540 var(--t-m)/1 var(--sans);
    text-align: left;
    cursor: pointer;
  }
  .preview {
    position: relative;
    display: flex;
    align-items: flex-end;
    height: 52px;
    padding: 0 0 8px 11px;
    border-radius: var(--r-m);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ink) 16%, transparent);
    font: 620 var(--t-xl)/1 var(--sans);
    transition: transform var(--fast) var(--ease), box-shadow var(--fast) var(--ease);
  }
  .preview.style {
    align-items: center;
    gap: 3px;
    height: 64px;
    padding: 0 12px;
    background: var(--menu);
    color: var(--text);
    font-size: 26px;
  }
  .preview.style b {
    flex: 1;
    height: 22px;
    margin-left: 12px;
    border-radius: 11px;
    background: color-mix(in srgb, var(--accent) 24%, transparent);
  }
  .preview.style.classic {
    border-radius: 14px;
  }
  .preview.style.matrix {
    border-radius: 6px;
    color: var(--accent);
  }
  .preview.style.matrix b {
    border-radius: 3px;
    background: var(--accent);
  }
  .preview.style.eclipse {
    border-radius: 14px;
    background: #000;
  }
  .preview.style.eclipse b {
    height: 26px;
    border-radius: 9px;
    background:
      linear-gradient(90deg, transparent, var(--accent) 35% 65%, transparent) 0 100% / 100% 1.5px no-repeat,
      radial-gradient(60% 90% at 50% 115%, color-mix(in srgb, var(--accent) 70%, transparent), transparent);
  }
  .preview.style.loud {
    border-radius: 0;
  }
  .preview.style.loud b {
    display: none;
  }
  .preview em {
    width: 100%;
    font: 900 40px/1 "Anybody", var(--sans-system);
    font-stretch: 150%;
    text-align: center;
  }
  .preview .sun {
    position: static;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: radial-gradient(circle at 66% 38%, #000 0 58%, transparent 61%), var(--accent);
    box-shadow: 0 0 14px color-mix(in srgb, var(--accent) 65%, transparent);
  }
  .preview svg {
    width: 20px;
    fill: currentColor;
  }
  /* a stroke of the accent on each plate, as the bar's caret and edge wear it */
  .preview i {
    position: absolute;
    top: 10px;
    right: 11px;
    width: 18px;
    height: 4px;
    border-radius: 2px;
    background: var(--chrome);
  }
  .tiles button:hover .preview {
    transform: translateY(-1px);
  }
  .tiles button.on {
    color: var(--text);
    font-weight: 620;
  }
  .tiles button.on .preview {
    box-shadow:
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 16%, transparent),
      0 0 0 2px var(--chrome);
  }
  .tiles button:focus-visible {
    outline: none;
  }
  .tiles button:focus-visible .preview {
    box-shadow:
      inset 0 0 0 1px color-mix(in srgb, var(--ink) 16%, transparent),
      0 0 0 2px var(--text-2);
  }
  .head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
  }
  /* The accents as round swatches, the chosen one ringed in its own colour, and any colour at the end. */
  .swatches {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
  }
  .swatches button {
    flex: none;
    width: 26px;
    height: 26px;
    padding: 0;
    border: 0;
    border-radius: var(--r-round);
    background: var(--dot);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ink) 20%, transparent);
    cursor: pointer;
    transition: transform var(--fast) var(--ease), box-shadow var(--fast) var(--ease);
  }
  .swatches button:hover {
    transform: scale(1.1);
  }
  .swatches button.on {
    box-shadow:
      0 0 0 2px var(--plate),
      0 0 0 4px var(--dot);
  }
  .swatches button:focus-visible {
    outline: 2px solid var(--text-2);
    outline-offset: 3px;
  }
  /* Any colour: a ring of hues, filled with the colour once one is chosen. */
  .swatches .custom {
    background:
      radial-gradient(circle, var(--dot, transparent) 0 46%, transparent 48%),
      conic-gradient(#e5484d, #f5d90a, #46a758, #5bb8d0, #3e63dd, #8e4ec6, #d6409f, #e5484d);
  }
  .swatches .custom.on {
    box-shadow:
      0 0 0 2px var(--plate),
      0 0 0 4px color-mix(in srgb, var(--dot) 80%, var(--text));
  }
  .anchor {
    position: relative;
  }
  @media (prefers-reduced-motion: reduce) {
    .preview,
    .swatches button {
      transition: none;
    }
    .tiles button:hover .preview,
    .swatches button:hover {
      transform: none;
    }
  }
</style>
