// Token values for places that cannot use Tailwind classes (canvas, SVG
// gradients, ECharts). Keep in sync with app.css @theme.
export const tokens = {
  bg: "#0a0e17",
  surface: "#121826",
  surface2: "#1a2233",
  border: "#273246",
  grid: "#1c2535",
  text: "#f1f5f9",
  muted: "#94a3b8",
  btc: "#f7931a",
  btcLight: "#ffc56b",
  btcDark: "#b85f00",
  gain: "#22c55e",
  loss: "#f87171",
  coinEmpty: "#1e2738",
  coinEmptyDark: "#131a28",
  coinEmptyStroke: "#33405a",
  glyphOn: "#fff6e6",
} as const;
