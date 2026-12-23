<script lang="ts">
  import DotText from "../DotText.svelte";
  import DemoBar from "./DemoBar.svelte";
</script>

<div class="hero">
  <h1><DotText text="Meet Omni" /></h1>
  <p>One key opens anything. Here is what you can type.</p>
</div>

<DemoBar />

<p class="help privacy">Everything stays on this computer: no account, no telemetry. The network is used only for what you start or switch on.</p>

<style>
  .hero {
    margin: 0 0 20px;
    text-align: center;
  }
  h1 {
    margin: 0 0 4px;
    font: 620 var(--t-3xl)/1.1 var(--display);
    letter-spacing: -0.025em;
  }
  .hero p {
    margin: 0;
    color: var(--text-2);
    font-size: var(--t-l);
  }
  .privacy {
    margin-top: 18px;
    text-align: center;
    text-wrap: balance;
  }
</style>
