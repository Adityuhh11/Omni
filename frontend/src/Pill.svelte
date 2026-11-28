<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";

  // What internal/dictation's Service reports, as the "dictation:status" event carries it.
  type Status = { Phase: "idle" | "listening" | "transcribing" | "done" | "failed"; Level: number; Text: string; Message: string };

  const BARS = 7;
  const SHOW_DONE_MS = 700;
  const SHOW_MESSAGE_MS = 1800;
  const SHOW_FAILURE_MS = 5000;

  let phase = $state<Status["Phase"]>("idle");
  let message = $state("");
  let levels = $state<number[]>(Array(BARS).fill(0));
  let hideTimer: ReturnType<typeof setTimeout> | undefined;

  /** Shows the phase now, and for a phase that ends by itself, goes back to nothing after a while. */
  function show(st: Status) {
    clearTimeout(hideTimer);
    if (st.Phase === "listening" && st.Level > 0) {
      levels = [...levels.slice(1), st.Level];
      return;
    }
    phase = st.Phase;
    message = st.Message;
    if (st.Phase === "listening") levels = Array(BARS).fill(0);
    const after = st.Phase === "done" ? SHOW_DONE_MS : st.Phase === "failed" ? SHOW_FAILURE_MS : st.Phase === "idle" && st.Message ? SHOW_MESSAGE_MS : 0;
    if (st.Phase === "idle" && !st.Message) return;
    if (after > 0) hideTimer = setTimeout(() => ((phase = "idle"), (message = "")), after);
  }

  onMount(() => Events.On("dictation:status", (e) => show(e.data as Status)));

  const visible = $derived(phase !== "idle" || message !== "");
</script>

{#if visible}
  <div class="stage">
    <div class="pill" class:wide={message !== ""} class:failed={phase === "failed"} role="status" aria-live="polite">
      {#if phase === "listening"}
        <span class="dot" aria-hidden="true"></span>
        <span class="meter" aria-label="Listening">
          {#each levels as level, i (i)}<span class="bar" style:transform="scaleY({0.18 + level * 0.82})"></span>{/each}
        </span>
      {:else if phase === "transcribing"}
        <span class="dots" aria-label="Writing it down"><span></span><span></span><span></span></span>
      {:else if phase === "done"}
        <svg class="check" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-label="Pasted"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
      {:else}
        <span class="message">{message}</span>
      {/if}
    </div>
  </div>
{/if}

<style>
  .stage {
    position: fixed;
    inset: 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    padding-bottom: 12px;
    pointer-events: none;
  }
  .pill {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    height: 40px;
    min-width: 96px;
    max-width: calc(100vw - 24px);
    box-sizing: border-box;
    padding: 0 16px;
    border-radius: 20px;
    background: var(--plate);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) var(--card-rim), transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--chrome) 35%, transparent),
      0 6px 16px rgba(0, 0, 0, 0.35);
    color: var(--text);
    animation: rise 160ms var(--ease) backwards;
  }
  .pill.failed {
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, var(--ink) var(--card-rim), transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--danger) 55%, transparent),
      0 6px 16px rgba(0, 0, 0, 0.35);
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: translateY(8px) scale(0.96);
    }
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--chrome);
    animation: breathe 1.2s ease-in-out infinite;
  }
  @keyframes breathe {
    50% {
      opacity: 0.35;
    }
  }
  .meter {
    display: flex;
    align-items: center;
    gap: 3px;
    height: 20px;
  }
  .bar {
    width: 3px;
    height: 20px;
    border-radius: 2px;
    background: var(--text);
    transform-origin: center;
    transition: transform 90ms linear;
  }
  .dots {
    display: flex;
    gap: 5px;
  }
  .dots span {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--text-2);
    animation: wave 0.9s ease-in-out infinite;
  }
  .dots span:nth-child(2) {
    animation-delay: 0.15s;
  }
  .dots span:nth-child(3) {
    animation-delay: 0.3s;
  }
  @keyframes wave {
    50% {
      opacity: 0.3;
      transform: translateY(-3px);
    }
  }
  .check {
    color: var(--chrome);
  }
  .message {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 500 12.5px/1 var(--sans);
  }
  .failed .message {
    color: var(--text);
  }
  @media (prefers-reduced-motion: reduce) {
    .pill,
    .dot,
    .dots span {
      animation: none;
    }
    .bar {
      transition: none;
    }
  }
</style>
