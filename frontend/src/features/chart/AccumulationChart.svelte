<script lang="ts">
  import { LineChart } from "echarts/charts";
  import { GridComponent, MarkLineComponent, TooltipComponent } from "echarts/components";
  import * as echarts from "echarts/core";
  import { CanvasRenderer } from "echarts/renderers";
  import type { Point } from "$bindings/modules/portfolio";
  import { formatBTC, formatBTCShort, formatDate, formatSats, todayISO } from "$shared/format/format";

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

  const BTC = 100_000_000;

  function option() {
    const pts = timeline.map((p) => [p.date, p.cumSats / BTC, p.daySats] as const);
    // extend the last level to today so the step line reaches the present
    const today = todayISO();
    if (pts.length && pts[pts.length - 1][0] < today) pts.push([today, pts[pts.length - 1][1], 0]);

    const maxCum = pts.reduce((m, p) => Math.max(m, p[1]), 0);
    const yMax = scaleToGoal ? Math.max(goalSats / BTC, maxCum) : undefined;
    const lines = milestones
      .map((pct) => ({ pct, v: (goalSats * pct) / 100 / BTC }))
      .filter((m) => scaleToGoal || m.v <= maxCum * 1.3);

    return {
      backgroundColor: "transparent",
      animationDuration: 700,
      grid: { left: 12, right: 64, top: 24, bottom: 8, containLabel: true },
      tooltip: {
        trigger: "axis",
        backgroundColor: "#1d1d26",
        borderColor: "#2a2a36",
        textStyle: { color: "#e5e7eb", fontSize: 12 },
        axisPointer: { lineStyle: { color: "#f7931a55" } },
        formatter: (params: { data: [string, number, number] }[]) => {
          const [date, cum, day] = params[0].data;
          const dayLine = day > 0 ? `<div style="color:#22c55e">+${formatBTC(day)} BTC neste dia</div>` : "";
          return `<div style="font-weight:600;margin-bottom:4px">${formatDate(date)}</div>
            <div><span style="color:#f7931a">${formatBTC(Math.round(cum * BTC))}</span> BTC</div>
            <div style="color:#9ca3af">${formatSats(Math.round(cum * BTC))} sats</div>${dayLine}`;
        },
      },
      xAxis: {
        type: "time",
        axisLine: { lineStyle: { color: "#2a2a36" } },
        axisLabel: { color: "#9ca3af", hideOverlap: true },
        splitLine: { show: false },
      },
      yAxis: {
        type: "value",
        min: 0,
        max: yMax,
        axisLabel: { color: "#9ca3af", formatter: (v: number) => formatBTCShort(Math.round(v * BTC)) },
        splitLine: { lineStyle: { color: "#1f1f29" } },
      },
      series: [
        {
          type: "line",
          step: "end",
          data: pts,
          symbol: "circle",
          symbolSize: (v: [string, number, number]) => (v[2] > 0 ? 7 : 0),
          lineStyle: { color: "#f7931a", width: 2.5 },
          itemStyle: { color: "#f7931a", borderColor: "#0b0b0f", borderWidth: 2 },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: "rgba(247,147,26,0.35)" },
              { offset: 1, color: "rgba(247,147,26,0.02)" },
            ]),
          },
          markLine: {
            silent: true,
            symbol: "none",
            label: { color: "#9ca3af", fontSize: 11, formatter: (p: { name: string }) => p.name },
            data: lines.map((m) => ({
              name: m.pct === 100 ? "Meta" : `${m.pct}%`,
              yAxis: m.v,
              lineStyle: { color: m.pct === 100 ? "#f7931a" : "#3a3a48", type: m.pct === 100 ? "solid" : "dashed", width: 1 },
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

<section class="flex h-full flex-col rounded-2xl border border-border bg-surface p-5">
  <header class="flex items-center justify-between">
    <h2 class="font-semibold">Evolução do acumulado</h2>
    <label class="flex cursor-pointer items-center gap-2 text-xs text-muted">
      <input type="checkbox" class="size-3.5 accent-btc" bind:checked={scaleToGoal} />
      Escala até a meta
    </label>
  </header>
  <div class="relative mt-3 min-h-[260px] flex-1">
    <div bind:this={el} class="absolute inset-0"></div>
    {#if timeline.length === 0}
      <div class="absolute inset-0 grid place-items-center text-sm text-muted">Seus aportes aparecerão aqui.</div>
    {/if}
  </div>
</section>
