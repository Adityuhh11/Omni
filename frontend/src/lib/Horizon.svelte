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
  i {
    position: absolute;
    bottom: 0;
    left: -190px;
    width: 380px;
    height: 34px;
    background:
      linear-gradient(90deg, transparent, var(--chrome) 42% 58%, transparent) 0 100% / 100% 1.5px no-repeat,
      radial-gradient(
        22% 40% at 50% 100%,
        color-mix(in srgb, var(--chrome) 80.0%, transparent) 0%,
        color-mix(in srgb, var(--chrome) 74.7%, transparent) 15%,
        color-mix(in srgb, var(--chrome) 60.3%, transparent) 30%,
        color-mix(in srgb, var(--chrome) 40.6%, transparent) 45%,
        color-mix(in srgb, var(--chrome) 21.0%, transparent) 60%,
        color-mix(in srgb, var(--chrome) 6.7%, transparent) 75%,
        color-mix(in srgb, var(--chrome) 0.9%, transparent) 88%,
        color-mix(in srgb, var(--chrome) 0%, transparent) 100%
      ),
      radial-gradient(
        50% 100% at 50% 100%,
        color-mix(in srgb, var(--chrome) 44.0%, transparent) 0%,
        color-mix(in srgb, var(--chrome) 41.1%, transparent) 15%,
        color-mix(in srgb, var(--chrome) 33.2%, transparent) 30%,
        color-mix(in srgb, var(--chrome) 22.3%, transparent) 45%,
        color-mix(in srgb, var(--chrome) 11.5%, transparent) 60%,
        color-mix(in srgb, var(--chrome) 3.7%, transparent) 75%,
        color-mix(in srgb, var(--chrome) 0.5%, transparent) 88%,
        color-mix(in srgb, var(--chrome) 0%, transparent) 100%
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
