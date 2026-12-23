<script lang="ts">
  import type { ComponentProps } from "svelte";
  import Icon from "./Icon.svelte";
  import { look } from "./look.svelte";

  interface Props {
    icon: ComponentProps<typeof Icon>["name"];
    title: string;
    /** What to do about it, or what will be here. */
    hint?: string;
  }
  let { icon, title, hint = "" }: Props = $props();
</script>

<!-- What a window or a list shows while there is nothing in it: the same everywhere. -->
<div class="empty">
  <span class="sign" class:matrix={look.style === "matrix"} aria-hidden="true">
    {#if look.style === "matrix"}
      {#each Array(20) as _, i}<i style:--at="{i * 18}deg" style:animation-delay="{i * 120 - 2400}ms"></i>{/each}
    {/if}
    <Icon name={icon} size={22} />
  </span>
  <p class="title">{title}</p>
  {#if hint}<p class="hint">{hint}</p>{/if}
</div>

<style>
  .empty {
    display: grid;
    justify-items: center;
    gap: 6px;
    margin: auto;
    padding: 40px 24px;
    text-align: center;
  }
  .sign {
    position: relative;
    display: grid;
    place-items: center;
    width: 48px;
    height: 48px;
    margin-bottom: 8px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--chrome) 16%, transparent);
    color: var(--chrome);
  }
  .sign.matrix {
    width: 64px;
    height: 64px;
    background: none;
  }
  .sign i {
    position: absolute;
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: currentColor;
    opacity: 0.25;
    transform: rotate(var(--at)) translateY(-28px);
    animation: round 2.4s linear infinite;
  }
  @keyframes round {
    0% {
      opacity: 1;
    }
    60%,
    100% {
      opacity: 0.25;
    }
  }
  p {
    margin: 0;
  }
  .title {
    color: var(--text);
    font: 540 var(--t-xl)/1.3 var(--display);
  }
  .hint {
    max-width: 36ch;
    color: var(--text-3);
    font-size: var(--t-m);
    line-height: 1.5;
  }
</style>
