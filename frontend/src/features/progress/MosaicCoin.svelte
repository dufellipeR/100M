<script lang="ts">
  import { tokens } from "$shared/ui/tokens";
  import { GLYPH_BARS, GLYPH_MAIN, GLYPH_ROTATION, GLYPH_STROKE_BARS, GLYPH_STROKE_MAIN } from "$shared/ui/glyph";

  // 10 000 cells inside a circle; each one is goal/10 000. The ₿ glyph cells
  // light up first (the coin is being "minted"), then the rest grows from the
  // center outwards. At 100 % the mosaic is the Bitcoin logo.
  let { progress, size = 300 }: { progress: number; size?: number } = $props();

  const CELLS = 10_000;
  const GRID = 114; // circle of diameter 114 holds ≥ 10 000 cells

  interface Cell {
    x: number;
    y: number;
    glyph: boolean;
    shade: number;
  }

  function mulberry32(seed: number) {
    return () => {
      seed |= 0;
      seed = (seed + 0x6d2b79f5) | 0;
      let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function buildCells(): Cell[] {
    // rasterize the glyph at grid resolution
    const off = document.createElement("canvas");
    off.width = off.height = GRID;
    const g = off.getContext("2d")!;
    g.translate(GRID / 2, GRID / 2);
    g.rotate((GLYPH_ROTATION * Math.PI) / 180);
    const k = (GRID * 0.66) / 100;
    g.scale(k, k);
    g.translate(-50, -50);
    g.strokeStyle = "#000";
    g.lineCap = g.lineJoin = "round";
    g.lineWidth = GLYPH_STROKE_MAIN;
    g.stroke(new Path2D(GLYPH_MAIN));
    g.lineWidth = GLYPH_STROKE_BARS;
    g.stroke(new Path2D(GLYPH_BARS));
    const alpha = g.getImageData(0, 0, GRID, GRID).data;

    const rnd = mulberry32(21_000_000);
    const c = (GRID - 1) / 2;
    const all: (Cell & { d: number })[] = [];
    for (let y = 0; y < GRID; y++) {
      for (let x = 0; x < GRID; x++) {
        const d = Math.hypot(x - c, y - c);
        all.push({ x, y, d, glyph: alpha[(y * GRID + x) * 4 + 3] > 110, shade: rnd() });
      }
    }
    // keep the 10 000 cells closest to the center (a disc)
    all.sort((a, b) => a.d - b.d);
    const disc = all.slice(0, CELLS);
    const glyph = disc.filter((c) => c.glyph).sort((a, b) => a.y - b.y || a.x - b.x);
    // the rest grows from the center outwards with a jittered edge, so the
    // lit area reads as one organic disc around the glyph instead of noise
    const rest = disc
      .filter((c) => !c.glyph)
      .map((c) => ({ c, k: c.d + rnd() * 7 }))
      .sort((a, b) => a.k - b.k)
      .map((x) => x.c);
    return [...glyph, ...rest];
  }

  let canvas: HTMLCanvasElement;
  let cells: Cell[] | null = null;

  const lit = $derived(Math.min(CELLS, Math.max(0, Math.floor(progress * CELLS))));

  $effect(() => {
    const n = lit;
    cells ??= buildCells();
    const dpr = window.devicePixelRatio || 1;
    canvas.width = canvas.height = Math.round(size * dpr);
    const ctx = canvas.getContext("2d")!;
    ctx.scale(dpr, dpr);
    ctx.clearRect(0, 0, size, size);
    const cell = size / GRID;
    const gap = Math.min(0.5, cell * 0.18);
    cells.forEach((c, i) => {
      if (i < n) {
        ctx.fillStyle = c.glyph ? `hsl(36 100% ${93 + c.shade * 5}%)` : `hsl(${30 + c.shade * 8} 93% ${48 + c.shade * 10}%)`;
      } else {
        ctx.fillStyle = c.glyph ? tokens.coinEmptyStroke : `hsl(220 26% ${13 + c.shade * 3}%)`;
      }
      ctx.fillRect(c.x * cell + gap / 2, c.y * cell + gap / 2, cell - gap, cell - gap);
    });
  });
</script>

<div role="img" aria-label="Mosaico: {lit} de {CELLS} células acesas">
  <canvas bind:this={canvas} style="width:{size}px;height:{size}px"></canvas>
</div>
