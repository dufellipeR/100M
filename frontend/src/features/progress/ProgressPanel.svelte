<script lang="ts">
  import type { Summary } from "$bindings/modules/portfolio";
  import { formatBTC, formatBTCShort, formatPct, formatSats } from "$shared/format/format";
  import Celebration from "./Celebration.svelte";
  import LiquidCoin from "./LiquidCoin.svelte";
  import MosaicCoin from "./MosaicCoin.svelte";

  interface Props {
    summary: Summary;
    view: "liquid" | "mosaic";
    onviewchange: (v: "liquid" | "mosaic") => void;
  }
  let { summary, view, onviewchange }: Props = $props();

  const COIN = 320;
  const reducedMotion = typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  const progress = $derived(summary.progressPpm / 1_000_000);
  const over = $derived(summary.progressPpm > 1_000_000);
  const milestones = $derived(summary.milestones ?? []);
  const cellSats = $derived(Math.round(summary.goalSats / 10_000));

  // Ruler positions mirror the liquid level mapping (coin occupies the full height).
  const pos = (frac: number) => `${Math.min(1, Math.max(0, frac)) * 100}%`;

  let celebration: ReturnType<typeof Celebration> | undefined = $state();
  let pulsing = $state(false);

  /** Fire the milestone celebration (called by the dashboard). */
  export function celebrate() {
    if (reducedMotion) return;
    celebration?.burst();
    pulsing = true;
    setTimeout(() => (pulsing = false), 1200);
  }
</script>

<section class="rise flex h-full flex-col rounded-2xl border border-border bg-surface p-5" aria-labelledby="progress-title">
  <header class="flex items-center justify-between">
    <h2 id="progress-title" class="text-base font-semibold">Progresso da meta</h2>
    <div class="flex rounded-lg border border-border bg-bg p-0.5 text-xs" role="radiogroup" aria-label="Visualização">
      {#each [["liquid", "Líquido"], ["mosaic", "Mosaico"]] as [v, label] (v)}
        <button
          type="button"
          role="radio"
          aria-checked={view === v}
          class="rounded-md px-3 py-1.5 font-medium transition-colors duration-150 {view === v ? 'bg-surface-2 text-text shadow-sm' : 'text-muted hover:text-text'}"
          onclick={() => onviewchange(v as "liquid" | "mosaic")}>{label}</button
        >
      {/each}
    </div>
  </header>

  <div class="mt-4 flex flex-1 items-center justify-center gap-5">
    <div class="relative" class:pulse={pulsing}>
      {#if view === "liquid"}
        <LiquidCoin {progress} size={COIN} {reducedMotion} />
      {:else}
        <MosaicCoin {progress} size={COIN} />
      {/if}
      <Celebration bind:this={celebration} />
    </div>

    <!-- milestone ruler -->
    <div class="relative w-28 shrink-0" style="height:{COIN * 0.9}px" aria-label="Marcos">
      <div class="absolute top-0 bottom-0 left-[5px] w-0.5 rounded bg-border"></div>
      <div class="absolute bottom-0 left-[5px] w-0.5 rounded bg-btc transition-[height] duration-[1400ms]" style="height:{pos(progress)}"></div>
      {#each milestones as m (m.percent)}
        <div class="absolute left-0 flex -translate-y-1/2 items-center gap-2" style="bottom:calc({pos(m.percent / 100)} - 6px)">
          <span
            class="size-3 rounded-full border-2 transition-colors duration-300 {m.reached ? 'border-btc bg-btc shadow-[0_0_10px_var(--color-btc)]' : 'border-border bg-bg'}"
          ></span>
          <span class="tabular text-xs whitespace-nowrap {m.reached ? 'text-text' : 'text-muted'}">
            <strong class="font-semibold">{m.percent}%</strong>
            <span class="text-muted">· {formatBTCShort((summary.goalSats * m.percent) / 100)}</span>
          </span>
        </div>
      {/each}
    </div>
  </div>

  <div class="mt-4 text-center">
    <div class="tabular text-[44px] leading-none font-bold tracking-tight" title={formatPct(summary.progressPpm, 4)}>
      {formatPct(summary.progressPpm, 2)}
    </div>
    <div class="tabular mt-2 text-sm text-muted">
      <span class="text-btc">{formatBTC(summary.totalSats)}</span> de {formatBTCShort(summary.goalSats)} BTC
    </div>
    {#if over}
      <div class="mt-2 inline-block rounded-full bg-btc/15 px-3 py-1 text-xs font-medium text-btc">
        Meta superada: {formatPct(summary.progressPpm - 1_000_000, 2, true)} além
      </div>
    {:else if view === "mosaic"}
      <div class="mt-1 text-xs text-muted">cada quadradinho = {formatSats(cellSats)} sats</div>
    {/if}
  </div>
</section>

<style>
  .pulse {
    animation: pulse 1.2s ease-out;
  }
  @keyframes pulse {
    0% { transform: scale(1); }
    18% { transform: scale(1.06); }
    40% { transform: scale(0.98); }
    100% { transform: scale(1); }
  }
</style>
