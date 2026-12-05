<script lang="ts">
  import Bitcoin from "@lucide/svelte/icons/bitcoin";
  import PiggyBank from "@lucide/svelte/icons/piggy-bank";
  import Tag from "@lucide/svelte/icons/tag";
  import TrendingDown from "@lucide/svelte/icons/trending-down";
  import TrendingUp from "@lucide/svelte/icons/trending-up";
  import Wallet from "@lucide/svelte/icons/wallet";
  import type { Summary } from "$bindings/modules/portfolio";
  import { formatBRL, formatBTC, formatPct, formatSats, formatSigned, formatUSD } from "$shared/format/format";
  import StatCard from "./StatCard.svelte";

  let { summary }: { summary: Summary } = $props();

  const s = $derived(summary);
  const pnlTone = $derived(s.pnlBrl == null || s.pnlBrl === 0 ? "default" : s.pnlBrl > 0 ? "gain" : "loss");
  const usdNote = $derived(
    s.pendingRateCount > 0
      ? `${s.pendingRateCount} aporte${s.pendingRateCount > 1 ? "s" : ""} sem cotação USD: valores em dólar incompletos.`
      : undefined,
  );
  const noPrice = $derived(!s.hasPrice ? "Clique em Atualizar para buscar a cotação." : undefined);
  const withPct = (v: string, ppm: number | null) => (ppm != null ? `${v}  (${formatPct(ppm, 2, true)})` : v);
</script>

<!-- 3 cards on top, 2 wider below -->
<div class="grid grid-cols-6 gap-4 [&>*:nth-child(-n+3)]:col-span-2 [&>*:nth-child(n+4)]:col-span-3">
  <StatCard index={0} icon={Bitcoin} label="Acumulado" value="{formatBTC(s.totalSats)} BTC" sub="{formatSats(s.totalSats)} sats" tone="btc" />

  <StatCard index={1} icon={Wallet} label="Valor atual" value={formatBRL(s.valueBrl)} sub={formatUSD(s.valueUsd)} note={noPrice} />

  <StatCard
    index={2}
    icon={pnlTone === "loss" ? TrendingDown : TrendingUp}
    label={pnlTone === "loss" ? "Perda" : "Ganho"}
    value={withPct(formatSigned(s.pnlBrl, "BRL"), s.pnlBrlPpm)}
    sub={withPct(formatSigned(s.pnlUsd, "USD"), s.pnlUsdPpm)}
    tone={pnlTone}
    note={noPrice ?? (s.pnlUsd == null && s.pendingRateCount > 0 ? usdNote : undefined)}
  />

  <StatCard index={3} icon={Tag} label="Preço médio" value={formatBRL(s.avgPriceBrl)} sub={formatUSD(s.avgPriceUsd)}>
    {#if s.priceBrl != null}
      <span class="tabular mt-2 text-xs text-muted">Cotação atual: <span class="text-text">{formatBRL(s.priceBrl)}</span></span>
    {/if}
  </StatCard>

  <StatCard index={4} icon={PiggyBank} label="Total investido" value={formatBRL(s.costBrl)} sub={formatUSD(s.costUsd)} note={usdNote} />
</div>
