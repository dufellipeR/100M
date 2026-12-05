<script lang="ts">
  // Particle burst drawn over the coin. Call burst() to fire.
  let { size = 460 }: { size?: number } = $props();

  let canvas: HTMLCanvasElement;
  let raf = 0;

  interface P {
    x: number;
    y: number;
    vx: number;
    vy: number;
    r: number;
    color: string;
    life: number;
  }

  const colors = ["#f7931a", "#ffb347", "#ffd27a", "#fff6e6", "#e07b00"];

  export function burst() {
    const dpr = window.devicePixelRatio || 1;
    canvas.width = canvas.height = size * dpr;
    const ctx = canvas.getContext("2d")!;
    ctx.scale(dpr, dpr);
    const parts: P[] = Array.from({ length: 110 }, () => {
      const a = Math.random() * Math.PI * 2;
      const v = 2.5 + Math.random() * 5.5;
      return {
        x: size / 2,
        y: size / 2,
        vx: Math.cos(a) * v,
        vy: Math.sin(a) * v - 1.5,
        r: 1.5 + Math.random() * 3,
        color: colors[Math.floor(Math.random() * colors.length)],
        life: 1,
      };
    });
    cancelAnimationFrame(raf);
    const step = () => {
      ctx.clearRect(0, 0, size, size);
      let alive = false;
      for (const p of parts) {
        p.vy += 0.12;
        p.vx *= 0.985;
        p.x += p.vx;
        p.y += p.vy;
        p.life -= 0.012;
        if (p.life <= 0) continue;
        alive = true;
        ctx.globalAlpha = p.life;
        ctx.fillStyle = p.color;
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.globalAlpha = 1;
      if (alive) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
  }

  $effect(() => () => cancelAnimationFrame(raf));
</script>

<canvas bind:this={canvas} class="pointer-events-none absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2" style="width:{size}px;height:{size}px"></canvas>
