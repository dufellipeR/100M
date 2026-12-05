<script lang="ts">
  import { tokens } from "$shared/ui/tokens";
  import { GLYPH_BARS, GLYPH_MAIN, GLYPH_ROTATION } from "$shared/ui/glyph";

  let { size = 56 }: { size?: number } = $props();
  const id = `bm-${Math.random().toString(36).slice(2, 7)}`;
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
  <defs>
    <linearGradient {id} x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color={tokens.btcLight} />
      <stop offset="1" stop-color={tokens.btcDark} />
    </linearGradient>
  </defs>
  <circle cx="32" cy="32" r="30" fill="url(#{id})" />
  <g transform="translate(32 32) rotate({GLYPH_ROTATION}) scale(0.42) translate(-50 -50)" fill="none" stroke={tokens.glyphOn} stroke-linecap="round" stroke-linejoin="round">
    <path d={GLYPH_MAIN} stroke-width="10" />
    <path d={GLYPH_BARS} stroke-width="7" />
  </g>
</svg>
