<script lang="ts">
  import { cubicInOut, cubicOut } from "svelte/easing";
  import { Tween } from "svelte/motion";
  import type { Point, Summary } from "$bindings/modules/portfolio";
  import { formatBTC, formatBTCShort, formatDate, formatPct, formatSats } from "$shared/format/format";
  import Celebration from "./Celebration.svelte";
  import LiquidCoin from "./LiquidCoin.svelte";
  import MosaicCoin from "./MosaicCoin.svelte";

  interface Props {
    summary: Summary;
    timeline: Point[];
    view: "liquid" | "mosaic";
    onviewchange: (v: "liquid" | "mosaic") => void;
  }
  let { summary, timeline, view, onviewchange }: Props = $props();

  const COIN = 320;
  const MILESTONES = [1, 10, 25, 50, 75, 100];
  const reducedMotion = typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // Timing (RF-03.6): the replay is slower than the initial fill so each
  // contribution is noticeable, but capped so long histories don't drag.
  const FILL_MS = 1400;
  const REPLAY_TOTAL_MS = 3000;
  const STEP_MIN_MS = 350;
  const STEP_MAX_MS = 900;
  const STEP_PAUSE_MS = 140;

  const target = $derived(summary.progressPpm / 1_000_000);
  const over = $derived(summary.progressPpm > 1_000_000);
  const cellSats = $derived(Math.round(summary.goalSats / 10_000));

  // `shown` is the single animated value every visual reads (coin, ruler,
  // percentage), so they always move together.
  const shown = new Tween(0, { duration: FILL_MS, easing: cubicOut });
  const shownPpm = $derived(Math.round(shown.current * 1_000_000));

  // the contribution being replayed, or null when following the real value
  let replaying = $state<{ date: string; daySats: number } | null>(null);
  let runId = 0;

  // initial fill and later changes (new/edited contributions) ease to the target
  $effect(() => {
    const t = target;
    if (replaying) return;
    shown.set(t, { duration: reducedMotion ? 0 : FILL_MS, easing: cubicOut });
  });

  const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

  /** Empties the coin and refills it contribution by contribution. */
  async function replay() {
    const id = ++runId;
    if (reducedMotion || timeline.length === 0 || summary.goalSats <= 0) {
      replaying = null;
      return;
    }
    const steps = timeline.map((p) => ({ v: p.cumSats / summary.goalSats, date: p.date, daySats: p.daySats }));
    const stepMs = Math.min(STEP_MAX_MS, Math.max(STEP_MIN_MS, REPLAY_TOTAL_MS / steps.length));

    replaying = { date: "", daySats: 0 };
    await shown.set(0, { duration: 0 });
    await sleep(250);
    for (const s of steps) {
      if (id !== runId) return; // a newer replay took over
      replaying = { date: s.date, daySats: s.daySats };
      await shown.set(s.v, { duration: stepMs, easing: cubicInOut });
      await sleep(STEP_PAUSE_MS);
    }
    if (id !== runId) return;
    replaying = null; // hand back to the live value (also catches edits made meanwhile)
  }

  function selectView(v: "liquid" | "mosaic") {
    if (v === view) return;
    onviewchange(v);
    replay();
  }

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
          onclick={() => selectView(v as "liquid" | "mosaic")}>{label}</button
        >
      {/each}
    </div>
  </header>

  <div class="mt-4 flex flex-1 items-center justify-center gap-5">
    <div class="relative" class:pulse={pulsing}>
      {#if view === "liquid"}
        <LiquidCoin progress={shown.current} size={COIN} {reducedMotion} />
      {:else}
        <MosaicCoin progress={shown.current} size={COIN} />
      {/if}
      <Celebration bind:this={celebration} />
    </div>

    <!-- milestone ruler -->
    <div class="relative w-28 shrink-0" style="height:{COIN * 0.9}px" aria-label="Marcos">
      <div class="absolute top-0 bottom-0 left-[5px] w-0.5 rounded bg-border"></div>
      <div class="absolute bottom-0 left-[5px] w-0.5 rounded bg-btc" style="height:{pos(shown.current)}"></div>
      {#each MILESTONES as p (p)}
        {@const reached = shownPpm >= p * 10_000}
        <div class="absolute left-0 flex -translate-y-1/2 items-center gap-2" style="bottom:calc({pos(p / 100)} - 6px)">
          <span
            class="size-3 rounded-full border-2 transition-colors duration-300 {reached ? 'border-btc bg-btc shadow-[0_0_10px_var(--color-btc)]' : 'border-border bg-bg'}"
          ></span>
          <span class="tabular text-xs whitespace-nowrap {reached ? 'text-text' : 'text-muted'}">
            <strong class="font-semibold">{p}%</strong>
            <span class="text-muted">· {formatBTCShort((summary.goalSats * p) / 100)}</span>
          </span>
        </div>
      {/each}
    </div>
  </div>

  <div class="mt-4 text-center">
    <div class="tabular text-[44px] leading-none font-bold tracking-tight" title={formatPct(summary.progressPpm, 4)}>
      {formatPct(shownPpm, 2)}
    </div>
    <div class="tabular mt-2 h-5 text-sm text-muted" aria-live="off">
      {#if replaying}
        {#if replaying.date}
          <span class="text-text">{formatDate(replaying.date)}</span> · <span class={replaying.daySats < 0 ? "text-loss" : "text-gain"}>{replaying.daySats < 0 ? "" : "+"}{formatBTC(replaying.daySats)} BTC</span>
        {/if}
      {:else}
        <span class="text-btc">{formatBTC(summary.totalSats)}</span> de {formatBTCShort(summary.goalSats)} BTC
      {/if}
    </div>
    {#if over && !replaying}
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
