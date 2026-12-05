import { describe, expect, it } from "vitest";
import {
  centsToInput,
  formatBRL,
  formatBTC,
  formatBTCShort,
  formatDate,
  formatPct,
  formatSats,
  formatSigned,
  formatUSD,
  parseAmountInput,
  parseBRLInput,
  rateToInput,
  satsToInput,
  todayISO,
} from "./format";

// Intl inserts a narrow no-break space between symbol and number.
const norm = (s: string) => s.replace(/ | /g, " ");

describe("format", () => {
  it("formats BRL and USD", () => {
    expect(norm(formatBRL(123456))).toBe("R$ 1.234,56");
    expect(norm(formatUSD(100))).toBe("US$ 1,00");
    expect(formatBRL(null)).toBe("—");
  });

  it("formats signed gains", () => {
    expect(norm(formatSigned(500, "BRL"))).toBe("+R$ 5,00");
    expect(norm(formatSigned(-500, "USD"))).toBe("−US$ 5,00");
    expect(norm(formatSigned(0, "BRL"))).toBe("R$ 0,00");
  });

  it("formats BTC with 8 decimals", () => {
    expect(formatBTC(123_456)).toBe("0,00123456");
    expect(formatBTC(150_000_000)).toBe("1,50000000");
    expect(formatBTC(2_100_000_000_000_000)).toBe("21.000.000,00000000");
    expect(formatBTCShort(50_000_000)).toBe("0,50");
    expect(formatBTCShort(123_456)).toBe("0,00123456");
  });

  it("formats sats and percent", () => {
    expect(formatSats(12_345_678)).toBe("12.345.678");
    expect(formatPct(123_456, 4)).toBe("12,3456 %");
    expect(formatPct(-50_000, 2)).toBe("−5,00 %");
    expect(formatPct(50_000, 1, true)).toBe("+5,0 %");
  });

  it("formats dates", () => {
    expect(formatDate("2025-03-14")).toBe("14/03/2025");
    expect(todayISO(new Date(2026, 0, 5))).toBe("2026-01-05");
  });

  it("round-trips input strings", () => {
    expect(satsToInput(123_000)).toBe("0,00123");
    expect(satsToInput(100_000_000)).toBe("1");
    expect(satsToInput(1_000_000_000_000)).toBe("10000");
    expect(centsToInput(123456)).toBe("1234,56");
    expect(centsToInput(5)).toBe("0,05");
    expect(rateToInput(5_712_300)).toBe("5,7123");
    expect(rateToInput(5_000_000)).toBe("5");
  });
});

describe("input parsing", () => {
  it("parses BRL like the Go side", () => {
    expect(parseBRLInput("1.234,56")).toBe(123456);
    expect(parseBRLInput("500.000")).toBe(50_000_000);
    expect(parseBRLInput("R$ 612.345,67")).toBe(61_234_567);
    expect(parseBRLInput("1234.5")).toBe(123450);
    expect(parseBRLInput("1,2345")).toBeNull();
    expect(parseBRLInput("abc")).toBeNull();
    expect(parseBRLInput("")).toBeNull();
  });

  it("parses amounts", () => {
    expect(parseAmountInput("0,001", "btc")).toBe(100_000);
    expect(parseAmountInput("1", "btc")).toBe(100_000_000);
    expect(parseAmountInput("0.000000001", "btc")).toBeNull();
    expect(parseAmountInput("100.000", "sats")).toBe(100_000);
    expect(parseAmountInput("12a", "sats")).toBeNull();
  });
});
