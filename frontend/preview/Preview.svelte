<script lang="ts">
  import type { Summary, Transaction, Point } from "$bindings/modules/portfolio";
  import AccumulationChart from "$features/chart/AccumulationChart.svelte";
  import StatsGrid from "$features/portfolio/StatsGrid.svelte";
  import TxList from "$features/portfolio/TxList.svelte";
  import ProgressPanel from "$features/progress/ProgressPanel.svelte";
  import BrandMark from "$features/vault/BrandMark.svelte";
  import TxForm from "$features/portfolio/TxForm.svelte";
  import CreateVault from "$features/vault/CreateVault.svelte";
  import McpSettings from "$features/settings/McpSettings.svelte";
  import { settings } from "$features/settings/store.svelte";
  import { demoSummary, demoTxs, demoTimeline } from "./demo";
  const params = new URLSearchParams(location.search);
  // ?screen=mcp&mcp=off|on|error renders the Claude integration settings
  const mcpState = params.get("mcp") ?? "on";
  settings.mcp = {
    enabled: mcpState !== "off",
    running: mcpState === "on",
    url: "http://127.0.0.1:21210/mcp",
    error: mcpState === "error" ? "porta 21210 em uso" : "",
    command: mcpState === "off" ? "" : 'claude mcp add --transport http --scope user 21m http://127.0.0.1:21210/mcp --header "Authorization: Bearer abcDEF123_-xyz"',
  };
  // ?autotoggle=1 clicks the other view after load to exercise the replay
  if (params.get("autotoggle")) {
    setTimeout(() => (document.querySelector('[role="radio"][aria-checked="false"]') as HTMLElement | null)?.click(), 1600);
  }
  import Button from "$shared/ui/Button.svelte";

  let currentView = $state((new URLSearchParams(location.search).get("view") ?? "liquid") as "liquid" | "mosaic");
  const ms = [1, 10, 25, 50, 75, 100];
  // ?sales=1 adds a sale (average cost: R$ 252.098,60/BTC → realized on 0,1 BTC at R$ 300.000)
  const sales = !!params.get("sales");
  const demo = !!params.get("demo"); // ?demo=1: 18-month DCA for the README
  const summary: Summary = demo ? demoSummary : sales ? {
    txCount: 3, sellCount: 1, totalSats: 52_551_300, boughtSats: 62_551_300, soldSats: 10_000_000, goalSats: 100_000_000, progressPpm: 525_513,
    milestones: ms.map((p) => ({ percent: p, reached: p <= 52 })), pendingRateCount: 1,
    costBrl: 13_248_109, costUsd: null, realizedBrl: 479_014, realizedUsd: null, avgPriceBrl: 25_209_860, avgPriceUsd: null,
    hasPrice: true, priceAt: new Date().toISOString(), priceBrl: 24_645_100, priceUsd: 4_322_000,
    valueBrl: 12_951_400, valueUsd: 2_271_265, pnlBrl: -296_709, pnlBrlPpm: -22_400, pnlUsd: null, pnlUsdPpm: null,
  } : {
    txCount: 2, sellCount: 0, boughtSats: 62_551_300, soldSats: 0, realizedBrl: 0, realizedUsd: null, totalSats: 62_551_300, goalSats: 100_000_000, progressPpm: 625_513,
    milestones: ms.map((p) => ({ percent: p, reached: p <= 62 })), pendingRateCount: 0,
    costBrl: 15_769_095, costUsd: 2_765_489, avgPriceBrl: 25_209_860, avgPriceUsd: 4_421_154,
    hasPrice: true, priceAt: new Date().toISOString(), priceBrl: 24_645_100, priceUsd: 4_322_000,
    valueBrl: 15_415_830, valueUsd: 2_703_530, pnlBrl: -353_265, pnlBrlPpm: -22_400, pnlUsd: -61_959, pnlUsdPpm: -22_400,
  };
  const txs: Transaction[] = demo ? demoTxs : [
    ...(sales ? [{ id: "3", kind: "sell", date: "2026-12-05", sats: 10_000_000, price_brl: 30_000_000, usd_brl_rate: null, rate_source: "", note: "realizei lucro", ref: "", created_at: "", updated_at: "" }] : []),
    { id: "1", date: "2026-12-05", sats: 36_231_300, price_brl: 24_200_000, usd_brl_rate: 5_702_100, rate_source: "coingecko", note: "", kind: "buy", ref: "", created_at: "", updated_at: "" },
    { id: "2", date: "2026-11-20", sats: 26_320_000, price_brl: 26_600_000, usd_brl_rate: null, rate_source: "", note: "DCA", kind: "buy", ref: "", created_at: "", updated_at: "" },
  ];
  const timeline: Point[] = demo ? demoTimeline : sales
    ? [
        { date: "2026-11-20", daySats: 26_320_000, cumSats: 26_320_000 },
        { date: "2026-11-28", daySats: 36_231_300, cumSats: 62_551_300 },
        { date: "2026-12-05", daySats: -10_000_000, cumSats: 52_551_300 },
      ]
    : [
        { date: "2026-11-20", daySats: 26_320_000, cumSats: 26_320_000 },
        { date: "2026-12-05", daySats: 36_231_300, cumSats: 62_551_300 },
      ];
</script>

{#if params.get("screen") === "mcp"}
  <div class="mx-auto mt-10 max-w-2xl rounded-2xl border border-border bg-surface p-6"><McpSettings /></div>
{:else if params.get("screen") === "create"}
  <CreateVault ondone={() => {}} onimport={() => {}} />
{:else}
<div class="flex min-h-screen flex-col">
  <header class="flex items-center justify-between border-b border-border bg-bg/90 px-6 py-3">
    <div class="flex items-center gap-3"><BrandMark size={30} /><div class="leading-tight"><span class="block text-base font-bold">21M</span><span class="block text-xs text-muted">Rumo a 1,00 BTC</span></div></div>
    <Button variant="primary">Aporte</Button>
  </header>
  <main class="mx-auto grid w-full max-w-[1520px] grid-cols-1 gap-4 p-6 xl:grid-cols-[minmax(440px,500px)_1fr]">
    <div class="xl:row-span-2"><ProgressPanel {summary} {timeline} view={currentView} onviewchange={(v) => (currentView = v)} /></div>
    <StatsGrid {summary} />
    <AccumulationChart {timeline} goalSats={summary.goalSats} milestones={ms} />
    <div class="xl:col-span-2"><TxList {txs} onedit={() => {}} ondelete={() => {}} /></div>
  </main>
</div>
{#if params.get("modal")}
  <TxForm defaultUnit="btc" editing={params.get("modal") === "sell" ? txs[0] : null} onclose={() => {}} onsaved={() => {}} />
{/if}
{/if}
