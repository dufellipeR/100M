// Fictional 18-month DCA used for the README screenshots (?demo=1).
// Average cost, like the Go ledger; floats are fine for mock data.
import type { Point, Summary, Transaction } from "$bindings/modules/portfolio";

type Row = { date: string; sats: number; price: number; rate: number; kind: "buy" | "sell"; note: string };

// BTC price in R$ and USD/BRL rate per month (rough, fictional curve)
const months: [string, number, number][] = [
  ["2025-06-05", 590_000, 5.55], ["2025-07-05", 640_000, 5.52], ["2025-08-05", 620_000, 5.45],
  ["2025-09-05", 600_000, 5.38], ["2025-10-05", 660_000, 5.40], ["2025-11-05", 560_000, 5.33],
  ["2025-12-05", 490_000, 5.40], ["2026-01-05", 480_000, 5.42], ["2026-02-05", 450_000, 5.50],
  ["2026-03-05", 430_000, 5.58], ["2026-04-05", 470_000, 5.62], ["2026-05-05", 510_000, 5.60],
  ["2026-06-05", 540_000, 5.55], ["2026-07-05", 580_000, 5.50], ["2026-08-05", 560_000, 5.48],
  ["2026-09-05", 600_000, 5.45], ["2026-10-05", 640_000, 5.40], ["2026-11-05", 650_000, 5.38],
];
const budget = [15_000, 15_000, 20_000, 15_000, 12_500, 25_000, 30_000, 30_000, 40_000, 40_000, 25_000, 20_000, 20_000, 15_000, 17_500, 15_000, 12_500, 15_000];

const rows: Row[] = months.map(([date, price, rate], i) => ({
  date, price, rate, kind: "buy", note: i === 8 ? "queda, aporte dobrado" : "DCA",
  sats: Math.round((budget[i] / price) * 1e8),
}));
rows.splice(10, 0, { date: "2025-10-20", sats: 5_000_000, price: 700_000, rate: 5.38, kind: "sell", note: "realizei um pouco" });
rows.sort((a, b) => a.date.localeCompare(b.date));

const quoteBRL = 682_000, quoteUSD = 125_600;
let held = 0, costBRL = 0, costUSD = 0, realBRL = 0, realUSD = 0, bought = 0, sold = 0, cum = 0;
const timeline: Point[] = [];
for (const r of rows) {
  const brl = (r.sats / 1e8) * r.price, usd = brl / r.rate;
  if (r.kind === "buy") {
    held += r.sats; bought += r.sats; costBRL += brl; costUSD += usd;
  } else {
    const outB = costBRL * (r.sats / held), outU = costUSD * (r.sats / held);
    realBRL += brl - outB; realUSD += usd - outU; costBRL -= outB; costUSD -= outU;
    held -= r.sats; sold += r.sats;
  }
  const d = r.kind === "buy" ? r.sats : -r.sats;
  cum += d;
  timeline.push({ date: r.date, daySats: d, cumSats: cum });
}

const c = (v: number) => Math.round(v * 100);
const valueBRL = (held / 1e8) * quoteBRL, valueUSD = (held / 1e8) * quoteUSD;
const goal = 100_000_000, progress = Math.round((held / goal) * 1e6);

export const demoSummary: Summary = {
  txCount: rows.length, sellCount: 1, totalSats: held, boughtSats: bought, soldSats: sold, goalSats: goal, progressPpm: progress,
  milestones: [1, 10, 25, 50, 75, 100].map((p) => ({ percent: p, reached: p * 1e4 <= progress })), pendingRateCount: 0,
  costBrl: c(costBRL), costUsd: c(costUSD), realizedBrl: c(realBRL), realizedUsd: c(realUSD),
  avgPriceBrl: c(costBRL / (held / 1e8)), avgPriceUsd: c(costUSD / (held / 1e8)),
  hasPrice: true, priceAt: new Date().toISOString(), priceBrl: c(quoteBRL), priceUsd: c(quoteUSD),
  valueBrl: c(valueBRL), valueUsd: c(valueUSD),
  pnlBrl: c(valueBRL - costBRL), pnlBrlPpm: Math.round(((valueBRL - costBRL) / costBRL) * 1e6),
  pnlUsd: c(valueUSD - costUSD), pnlUsdPpm: Math.round(((valueUSD - costUSD) / costUSD) * 1e6),
};

export const demoTxs: Transaction[] = rows
  .map((r, i) => ({
    id: String(i), kind: r.kind, date: r.date, sats: r.sats, price_brl: c(r.price), usd_brl_rate: Math.round(r.rate * 1e6),
    rate_source: "coingecko", note: r.note, ref: "", created_at: "", updated_at: "",
  }))
  .reverse();

export const demoTimeline = timeline;
