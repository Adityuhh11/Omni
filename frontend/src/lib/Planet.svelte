<!-- The edge of a world far larger than the window, with the sun just behind it (the Eclipse style's empty chat). A still picture: the
     body is the plate's own colour, so whatever stands on it reads as it does anywhere else. -->
<div class="planet" aria-hidden="true"><i class="air"></i><i class="body"></i></div>

<style>
  .planet {
    position: absolute;
    inset: 0;
    z-index: -1;
    overflow: hidden;
    border-radius: var(--r-card);
    pointer-events: none;
    animation: rise-sun 1.4s var(--ease) backwards;
  }
  .planet i {
    position: absolute;
    left: 50%;
    transform: translateX(-50%);
  }
  .air {
    top: calc(66% - 190px);
    width: 150%;
    height: 380px;
    /* Light that falls away like (1 - r²)³: no core and no edge. */
    background:
      radial-gradient(
        13% 13% at 50% 50%,
        color-mix(in srgb, var(--chrome) 95.0%, transparent) 0%,
        color-mix(in srgb, var(--chrome) 88.7%, transparent) 15%,
        color-mix(in srgb, var(--chrome) 71.6%, transparent) 30%,
        color-mix(in srgb, var(--chrome) 48.2%, transparent) 45%,
        color-mix(in srgb, var(--chrome) 24.9%, transparent) 60%,
        color-mix(in srgb, var(--chrome) 8.0%, transparent) 75%,
        color-mix(in srgb, var(--chrome) 1.1%, transparent) 88%,
        color-mix(in srgb, var(--chrome) 0%, transparent) 100%
      ),
      radial-gradient(
        50% 50% at 50% 50%,
        color-mix(in srgb, var(--chrome) 58.0%, transparent) 0%,
        color-mix(in srgb, var(--chrome) 54.2%, transparent) 15%,
        color-mix(in srgb, var(--chrome) 43.7%, transparent) 30%,
        color-mix(in srgb, var(--chrome) 29.4%, transparent) 45%,
        color-mix(in srgb, var(--chrome) 15.2%, transparent) 60%,
        color-mix(in srgb, var(--chrome) 4.9%, transparent) 75%,
        color-mix(in srgb, var(--chrome) 0.7%, transparent) 88%,
        color-mix(in srgb, var(--chrome) 0%, transparent) 100%
      );
  }
  .body {
    top: 66%;
    width: max(260%, 1700px);
    aspect-ratio: 1;
    border-radius: 50%;
    background: linear-gradient(color-mix(in srgb, var(--chrome) 14%, var(--body)), var(--body) 260px);
  }
  /* The lit limb, brightest over the sun and gone towards the sides. */
  .body::before {
    content: "";
    position: absolute;
    inset: 0;
    border: 2px solid var(--chrome);
    border-radius: 50%;
    -webkit-mask: linear-gradient(90deg, transparent 33%, #000 48% 52%, transparent 67%);
    mask: linear-gradient(90deg, transparent 33%, #000 48% 52%, transparent 67%);
  }
  @keyframes rise-sun {
    from {
      opacity: 0;
    }
  }
</style>
