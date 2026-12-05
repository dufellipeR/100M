<script lang="ts">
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
  const noPrice = $derived(!s.hasPrice ? "Atualize a cotação para ver valores." : undefined);
</script>

<!-- 3 cards on top, 2 wider below -->
<div class="grid grid-cols-6 gap-3 [&>*:nth-child(-n+3)]:col-span-2 [&>*:nth-child(n+4)]:col-span-3">
  <StatCard label="Acumulado" value="{formatBTC(s.totalSats)} BTC" sub="{formatSats(s.totalSats)} sats" tone="btc" />

  <StatCard label="Valor atual" value={formatBRL(s.valueBrl)} sub={formatUSD(s.valueUsd)} note={noPrice} />

  <StatCard
    label="Ganho / perda"
    value="{formatSigned(s.pnlBrl, 'BRL')}{s.pnlBrlPpm != null ? '  (' + formatPct(s.pnlBrlPpm, 2, true) + ')' : ''}"
    sub="{formatSigned(s.pnlUsd, 'USD')}{s.pnlUsdPpm != null ? '  (' + formatPct(s.pnlUsdPpm, 2, true) + ')' : ''}"
    tone={pnlTone}
    note={noPrice ?? (s.pnlUsd == null && s.pendingRateCount > 0 ? usdNote : undefined)}
  />

  <StatCard label="Preço médio" value={formatBRL(s.avgPriceBrl)} sub={formatUSD(s.avgPriceUsd)}>
    {#if s.priceBrl != null}
      <span class="tabular mt-1 text-xs text-muted/80">Atual: {formatBRL(s.priceBrl)}</span>
    {/if}
  </StatCard>

  <StatCard label="Total investido" value={formatBRL(s.costBrl)} sub={formatUSD(s.costUsd)} note={usdNote} />
</div>
