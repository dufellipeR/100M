// pt-BR formatters. Values arrive from Go as integers (sats, cents, ppm);
// formatting is the only place where they become display strings.

export const SATS_PER_BTC = 100_000_000;

const brl = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });
const usd = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "USD" });
const int = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 0 });

/** R$ 1.234,56 */
export function formatBRL(cents: number | null | undefined): string {
  return cents == null ? "—" : brl.format(cents / 100);
}

/** US$ 1.234,56 */
export function formatUSD(cents: number | null | undefined): string {
  return cents == null ? "—" : usd.format(cents / 100);
}

/** +R$ 1.234,56 / −R$ 12,00 (explicit sign, for gains/losses) */
export function formatSigned(cents: number | null | undefined, currency: "BRL" | "USD"): string {
  if (cents == null) return "—";
  const f = currency === "BRL" ? formatBRL : formatUSD;
  if (cents === 0) return f(0);
  return (cents > 0 ? "+" : "−") + f(Math.abs(cents));
}

/** 0,12345678 (always 8 decimals, integer part grouped) */
export function formatBTC(sats: number | null | undefined): string {
  if (sats == null) return "—";
  const neg = sats < 0;
  const abs = Math.abs(Math.trunc(sats));
  const whole = Math.floor(abs / SATS_PER_BTC);
  const frac = String(abs % SATS_PER_BTC).padStart(8, "0");
  return (neg ? "−" : "") + int.format(whole) + "," + frac;
}

/** Compact BTC: trims trailing zeros but keeps at least 2 decimals (0,5 → "0,50"; 1 → "1,00"). */
export function formatBTCShort(sats: number): string {
  const full = formatBTC(sats);
  const [w, f] = full.split(",");
  const trimmed = f.replace(/0+$/, "");
  return w + "," + trimmed.padEnd(2, "0");
}

/** 12.345.678 */
export function formatSats(sats: number | null | undefined): string {
  return sats == null ? "—" : int.format(Math.trunc(sats));
}

/** ppm → "12,34 %". 1_000_000 ppm = 100 %. */
export function formatPct(ppm: number | null | undefined, decimals = 2, signed = false): string {
  if (ppm == null) return "—";
  const pct = ppm / 10_000;
  const s = new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  }).format(Math.abs(pct));
  const sign = pct < 0 ? "−" : signed && pct > 0 ? "+" : "";
  return `${sign}${s} %`;
}

/** "2025-03-14" → "14/03/2025" */
export function formatDate(isoDay: string): string {
  const [y, m, d] = isoDay.split("-");
  return `${d}/${m}/${y}`;
}

/** RFC3339 → "14/03/2025 às 14:32" (local time) */
export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return "—";
  const dt = new Date(iso);
  const date = dt.toLocaleDateString("pt-BR");
  const time = dt.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
  return `${date} às ${time}`;
}

/** Today in local time as YYYY-MM-DD. */
export function todayISO(now = new Date()): string {
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

/** sats → editable BTC input string ("0,00123"), trailing zeros trimmed. */
export function satsToInput(sats: number): string {
  return formatBTC(sats).replace(/\./g, "").replace(/,?0+$/, "") || "0";
}

/** cents → editable BRL input string ("1234,56"). */
export function centsToInput(cents: number): string {
  const abs = Math.abs(cents);
  return `${Math.floor(abs / 100)},${String(abs % 100).padStart(2, "0")}`;
}

/** Rate (×1e6) → editable input string ("5,712345"). */
export function rateToInput(rate: number): string {
  const whole = Math.floor(rate / 1_000_000);
  const frac = String(rate % 1_000_000).padStart(6, "0").replace(/0+$/, "");
  return frac ? `${whole},${frac}` : String(whole);
}

/** Rate (×1e6) → display "R$ 5,7123" per US$ 1. */
export function formatRate(rate: number | null | undefined): string {
  if (rate == null) return "—";
  return new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 4, maximumFractionDigits: 4 }).format(rate / 1_000_000);
}

// --- input parsing for live previews ----------------------------------------
// Go is the source of truth for validation; these mirror its rules closely
// enough to preview values while the user types. They return null when the
// text is not (yet) a valid number.

/** "1.234,56" | "1234.56" | "R$ 1.234" → cents */
export function parseBRLInput(text: string): number | null {
  let s = text.trim().replace(/^R\$/, "").replace(/\s/g, "");
  if (!s || s.startsWith("-")) return null;
  const lastDot = s.lastIndexOf(".");
  const lastComma = s.lastIndexOf(",");
  if (lastDot >= 0 && lastComma >= 0) {
    const dec = lastComma > lastDot ? "," : ".";
    const thou = dec === "," ? "." : ",";
    s = s.split(thou).join("").replace(dec, ".");
  } else if (lastDot >= 0 || lastComma >= 0) {
    const sep = lastComma >= 0 ? "," : ".";
    const parts = s.split(sep);
    if (parts.length === 2 && parts[1].length <= 2) s = parts.join(".");
    else if (parts.slice(1).every((p) => p.length === 3)) s = parts.join("");
    else return null;
  }
  if (!/^\d*\.?\d{0,2}$/.test(s) || s === "" || s === ".") return null;
  return Math.round(Number(s) * 100);
}

/** BTC ("0,001") or sats ("100.000") → sats */
export function parseAmountInput(text: string, unit: "btc" | "sats"): number | null {
  const s = text.trim();
  if (!s || s.startsWith("-")) return null;
  if (unit === "sats") {
    const d = s.replace(/[\s.,_]/g, "");
    return /^\d+$/.test(d) ? Number(d) : null;
  }
  const n = s.replace(",", ".");
  if (!/^\d*\.?\d{0,8}$/.test(n) || n === "" || n === ".") return null;
  const [w, f = ""] = n.split(".");
  return Number(w || "0") * SATS_PER_BTC + Number(f.padEnd(8, "0"));
}
