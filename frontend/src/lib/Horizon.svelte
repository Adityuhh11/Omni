<script lang="ts">
  interface Props {
    /** How far along the words the light stands, in px from where they start (--words-at, from the bar's edge). */
    end: number;
    /** A search is in flight: the light runs along the horizon. */
    busy?: boolean;
    /** The results are open under the bar, so its lower corners are not round. */
    open: boolean;
  }
  let { end, busy = false, open }: Props = $props();
</script>

<!-- The search bar's living part in the Eclipse style: a low sun on the line under the words, always where the last letter is. It is moved by
     the compositor alone, so typing pays for one measured text and no frames. -->
<span class="horizon" class:open aria-hidden="true">
  <span class="at" style:transform="translateX({end}px)"><i class:busy></i></span>
</span>

<style>
  .horizon {
    position: absolute;
    inset: 0; /* the whole bar: light that is cut off anywhere before its edge looks broken */
    z-index: -1;
    overflow: hidden;
    border-radius: 0 0 calc(var(--radius) - var(--ring)) calc(var(--radius) - var(--ring));
    pointer-events: none;
  }
  .open {
    border-radius: 0;
  }
  .at {
    position: absolute;
    bottom: 0;
    left: var(--words-at, 60px);
    transition: transform 420ms var(--ease);
  }
  /* A thread and a breath of light: it is beside the words all the time one types, so it is seen last. */
  i {
    position: absolute;
    bottom: 0;
    left: -130px;
    width: 260px;
    height: 20px;
    background:
      linear-gradient(90deg, transparent, color-mix(in srgb, var(--chrome) 60%, transparent) 50%, transparent) 0 100% / 100% 1px no-repeat,
      radial-gradient(
        50% 100% at 50% 100%,
        color-mix(in srgb, var(--chrome) 30.0%, transparent) 0%,
        color-mix(in srgb, var(--chrome) 26.5%, transparent) 20%,
        color-mix(in srgb, var(--chrome) 17.8%, transparent) 40%,
        color-mix(in srgb, var(--chrome) 7.9%, transparent) 60%,
        color-mix(in srgb, var(--chrome) 1.4%, transparent) 80%,
        color-mix(in srgb, var(--chrome) 0.0%, transparent) 100%
      );
  }
  .busy {
    animation: seek 1.3s ease-in-out infinite alternate;
  }
  @keyframes seek {
    from {
      transform: translateX(-30px);
    }
    to {
      transform: translateX(240px);
    }
  }
</style>
