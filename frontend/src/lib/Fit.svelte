<script lang="ts">
  import { fit } from "./loud";

  /** A line of type pulled as large and as wide as its place allows (the Loud style): importance is size. */
  let { text, max }: { text: string; max: number } = $props();
  let room = $state(0);
  let probe: HTMLElement;
  let drawn = $state({ size: 0, stretch: 100 });

  $effect(() => {
    void text;
    const measure = () => {
      probe.style.fontStretch = "100%";
      const normal = probe.offsetWidth;
      probe.style.fontStretch = "150%";
      drawn = fit(room, max, normal, probe.offsetWidth);
    };
    measure();
    document.fonts.addEventListener("loadingdone", measure); // the first time, the typeface comes after the page
    return () => document.fonts.removeEventListener("loadingdone", measure);
  });
</script>

<span class="fit" style:height="{max * 1.02}px" bind:clientWidth={room}>
  <span class="probe" bind:this={probe} aria-hidden="true">{text}</span>
  {#key text}<span class="line" style:font-size="{drawn.size}px" style:--stretch="{drawn.stretch}%">{text}</span>{/key}
</span>

<style>
  /* As tall for every line, so a list does not jump while the choice moves through it. */
  .fit {
    position: relative;
    display: flex;
    align-items: flex-end;
    width: 100%;
    overflow: hidden;
    font: 900 100px/1 var(--display);
    letter-spacing: -0.02em;
    white-space: nowrap;
  }
  .probe {
    position: absolute;
    visibility: hidden;
  }
  .line {
    flex: none;
    line-height: 1.02;
    font-stretch: var(--stretch);
    animation: pull 320ms cubic-bezier(0.2, 1.3, 0.3, 1);
  }
  @keyframes pull {
    from {
      font-weight: 300;
      font-stretch: 60%;
    }
  }
</style>
