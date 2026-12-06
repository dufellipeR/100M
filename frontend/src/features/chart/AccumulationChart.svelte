<script lang="ts">
  import { LineChart } from "echarts/charts";
  import { GridComponent, MarkLineComponent, TooltipComponent } from "echarts/components";
  import * as echarts from "echarts/core";
  import { CanvasRenderer } from "echarts/renderers";
  import type { Point } from "$bindings/modules/portfolio";
  import { formatBTC, formatBTCShort, formatDate, formatSats, todayISO } from "$shared/format/format";
  import { tokens as t } from "$shared/ui/tokens";

  echarts.use([LineChart, GridComponent, TooltipComponent, MarkLineComponent, CanvasRenderer]);

  interface Props {
    timeline: Point[];
    goalSats: number;
    milestones: number[];
  }
  let { timeline, goalSats, milestones }: Props = $props();

  let el: HTMLDivElement;
  let chart: echarts.ECharts | undefined;
  let scaleToGoal = $state(false);

  // text alternative for screen readers
  const summaryText = $derived.by(() => {
    if (!timeline.length) return "Nenhuma transação registrada ainda.";
    const last = timeline[timeline.length - 1];
    return `${timeline.length} dias com movimentação, de ${formatDate(timeline[0].date)} a ${formatDate(last.date)}. Acumulado atual: ${formatBTC(last.cumSats)} BTC.`;
  });

  const BTC = 100_000_000;

  function shiftDay(iso: string, days: number) {
    const d = new Date(iso + "T12:00:00");
    d.setDate(d.getDate() + days);
    return todayISO(d);
  }

  function option() {
    const pts: [string, number, number][] = timeline.map((p) => [p.date, p.cumSats / BTC, p.daySats]);
    if (pts.length) {
      // start from zero the day before the first contribution, so even a
      // single day renders as a step instead of a lone dot
      pts.unshift([shiftDay(pts[0][0], -1), 0, 0]);
      // extend the last level to today so the line reaches the present
      const today = todayISO();
      if (pts[pts.length - 1][0] < today) pts.push([today, pts[pts.length - 1][1], 0]);
      else pts.push([shiftDay(today, 1), pts[pts.length - 1][1], 0]);
    }

    const maxCum = pts.reduce((m, p) => Math.max(m, p[1]), 0);
    const yMax = scaleToGoal ? Math.max(goalSats / BTC, maxCum) : undefined;
    const lines = milestones
      .map((pct) => ({ pct, v: (goalSats * pct) / 100 / BTC }))
      .filter((m) => scaleToGoal || m.v <= maxCum * 1.3);

    return {
      backgroundColor: "transparent",
      animationDuration: 700,
      textStyle: { fontFamily: "Inter Variable, system-ui, sans-serif" },
      grid: { left: 8, right: 56, top: 20, bottom: 4, containLabel: true },
      tooltip: {
        trigger: "axis",
        backgroundColor: t.surface2,
        borderColor: t.border,
        textStyle: { color: t.text, fontSize: 12 },
        axisPointer: { lineStyle: { color: t.btc, opacity: 0.4 } },
        formatter: (params: { data: [string, number, number] }[]) => {
          const [date, cum, day] = params[0].data;
          const dayLine =
            day > 0
              ? `<div style="color:${t.gain}">+${formatBTC(day)} BTC neste dia</div>`
              : day < 0
                ? `<div style="color:${t.loss}">${formatBTC(day)} BTC neste dia</div>`
                : "";
          return `<div style="font-weight:600;margin-bottom:4px">${formatDate(date)}</div>
            <div><span style="color:${t.btc}">${formatBTC(Math.round(cum * BTC))}</span> BTC</div>
            <div style="color:${t.muted}">${formatSats(Math.round(cum * BTC))} sats</div>${dayLine}`;
        },
      },
      xAxis: {
        type: "time",
        axisLine: { lineStyle: { color: t.border } },
        axisTick: { show: false },
        axisLabel: { color: t.muted, fontSize: 12, hideOverlap: true, formatter: { day: "{dd}/{MM}", month: "{dd}/{MM}", year: "{yyyy}" } },
        minInterval: 86_400_000,
        splitLine: { show: false },
      },
      yAxis: {
        type: "value",
        min: 0,
        max: yMax,
        axisLabel: { color: t.muted, fontSize: 12, formatter: (v: number) => formatBTCShort(Math.round(v * BTC)) },
        splitLine: { lineStyle: { color: t.grid } },
      },
      series: [
        {
          type: "line",
          step: "end",
          data: pts,
          symbol: "circle",
          symbolSize: (v: [string, number, number]) => (v[2] > 0 ? 7 : 0),
          lineStyle: { color: t.btc, width: 2.5 },
          itemStyle: { color: t.btc, borderColor: t.surface, borderWidth: 2 },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: "rgba(247,147,26,0.42)" },
              { offset: 1, color: "rgba(247,147,26,0.04)" },
            ]),
          },
          markLine: {
            silent: true,
            symbol: "none",
            label: { color: t.muted, fontSize: 12, formatter: (p: { name: string }) => p.name },
            data: lines.map((m) => ({
              name: m.pct === 100 ? "Meta" : `${m.pct}%`,
              yAxis: m.v,
              lineStyle: { color: m.pct === 100 ? t.btc : t.border, type: m.pct === 100 ? "solid" : "dashed", width: 1 },
            })),
          },
        },
      ],
    };
  }

  $effect(() => {
    chart = echarts.init(el, undefined, { renderer: "canvas" });
    const ro = new ResizeObserver(() => chart?.resize());
    ro.observe(el);
    return () => {
      ro.disconnect();
      chart?.dispose();
      chart = undefined;
    };
  });

  $effect(() => {
    // re-render when inputs change (reads make this effect reactive)
    void [timeline, goalSats, milestones, scaleToGoal];
    chart?.setOption(option() as echarts.EChartsCoreOption, { notMerge: true });
  });
</script>

<section class="rise flex h-full flex-col rounded-2xl border border-border bg-surface p-5" style="--i:5" aria-labelledby="chart-title">
  <header class="flex items-center justify-between">
    <h2 id="chart-title" class="text-base font-semibold">Evolução do acumulado</h2>
    <label class="flex items-center gap-2 text-xs text-muted transition-colors hover:text-text">
      <input type="checkbox" class="size-4 accent-btc" bind:checked={scaleToGoal} />
      Escala até a meta
    </label>
  </header>
  <p class="sr-only">{summaryText}</p>
  <div class="relative mt-3 min-h-[260px] flex-1">
    <div bind:this={el} class="absolute inset-0" aria-hidden="true"></div>
    {#if timeline.length === 0}
      <div class="absolute inset-0 grid place-items-center text-sm text-muted">Seus aportes aparecerão aqui.</div>
    {/if}
  </div>
</section>
