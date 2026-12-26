<script lang="ts">
  interface Props {
    /** 0 to 100; unknown shows a sliver, as a download does before it knows its size. */
    percent: number | null;
    label: string;
  }
  let { percent, label }: Props = $props();
</script>

<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={percent ?? undefined} aria-label={label}>
  <div class="fill" style:width="{percent ?? 4}%"></div>
</div>

<style>
  .progress {
    flex: 0 1 auto;
    width: 100%;
    height: 6px;
    border-radius: 3px;
    background: var(--track);
    overflow: hidden;
    /* A style can cut the bar into dots (styles/matrix.css). */
    -webkit-mask: var(--progress-mask, none);
    mask: var(--progress-mask, none);
  }
  .fill {
    height: 100%;
    border-radius: 3px;
    background: var(--chrome);
    transition: width var(--slow) linear; /* a real width keeps the rounded end sharp; a stretched (scaleX) element smears it */
  }
</style>
