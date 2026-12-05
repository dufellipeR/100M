<script lang="ts">
  import { Tween } from "svelte/motion";
  import { cubicOut } from "svelte/easing";
  import { tokens } from "$shared/ui/tokens";
  import { GLYPH_BARS, GLYPH_MAIN, GLYPH_ROTATION, GLYPH_STROKE_BARS, GLYPH_STROKE_MAIN } from "$shared/ui/glyph";

  // progress: 0..1+ (values above 1 render as full)
  let { progress, size = 300, reducedMotion = false }: { progress: number; size?: number; reducedMotion?: boolean } = $props();

  const uid = Math.random().toString(36).slice(2, 8);
  const p = $derived(Math.min(Math.max(progress, 0), 1));
  const level = new Tween(0, { duration: 1400, easing: cubicOut });
  $effect(() => {
    level.set(p, { duration: reducedMotion ? 0 : 1400 });
  });

  // Coin spans y 12..228, so the liquid level maps linearly onto that range
  // (the milestone ruler uses the same mapping).
  const waveY = $derived.by(() => {
    const l = level.current;
    if (l >= 0.999) return -12; // fully covered, waves above the rim
    const y = 228 - l * 216;
    return l > 0 && y > 222 ? 222 : y; // keep a visible sliver for any p > 0
  });
  // Two periods (480 wide) so translating by -240 loops seamlessly. The level
  // is baked into `d`: clipPath children must be shapes (a <g> is invalid and
  // WebKit drops the whole clip).
  const wave = (y: number) => `M0 ${y} Q60 ${y - 9} 120 ${y} T240 ${y} T360 ${y} T480 ${y} V${y + 300} H0 Z`;
  const glow = $derived(`drop-shadow(0 0 ${10 + 34 * p}px rgba(247,147,26,${0.08 + 0.4 * p}))`);
</script>

<svg width={size} height={size} viewBox="0 0 240 240" style="filter:{glow}" role="img" aria-label="Moeda Bitcoin {Math.round(p * 100)}% preenchida">
  <defs>
    <radialGradient id="gold-{uid}" cx="35%" cy="30%" r="80%">
      <stop offset="0" stop-color={tokens.btcLight} />
      <stop offset="0.55" stop-color={tokens.btc} />
      <stop offset="1" stop-color={tokens.btcDark} />
    </radialGradient>
    <radialGradient id="grey-{uid}" cx="35%" cy="30%" r="80%">
      <stop offset="0" stop-color={tokens.coinEmpty} />
      <stop offset="1" stop-color={tokens.coinEmptyDark} />
    </radialGradient>
    <clipPath id="coin-{uid}"><circle cx="120" cy="120" r="108" /></clipPath>
    <clipPath id="front-{uid}">
      <path d={wave(waveY)}>
        {#if !reducedMotion}<animateTransform attributeName="transform" type="translate" from="0 0" to="-240 0" dur="4.5s" repeatCount="indefinite" />{/if}
      </path>
    </clipPath>
    <clipPath id="back-{uid}">
      <path d={wave(waveY - 5)}>
        {#if !reducedMotion}<animateTransform attributeName="transform" type="translate" from="-240 0" to="0 0" dur="7s" repeatCount="indefinite" />{/if}
      </path>
    </clipPath>
  </defs>

  {#snippet coin(fill: string, ring: string, glyph: string, glyphOpacity: number)}
    <circle cx="120" cy="120" r="108" fill={fill} />
    <circle cx="120" cy="120" r="96" fill="none" stroke={ring} stroke-width="2" />
    <g transform="translate(120 120) rotate({GLYPH_ROTATION}) scale(1.45) translate(-50 -50)" fill="none" stroke={glyph} stroke-linecap="round" stroke-linejoin="round" opacity={glyphOpacity}>
      <path d={GLYPH_MAIN} stroke-width={GLYPH_STROKE_MAIN} />
      <path d={GLYPH_BARS} stroke-width={GLYPH_STROKE_BARS} />
    </g>
  {/snippet}

  <!-- empty coin -->
  {@render coin(`url(#grey-${uid})`, tokens.coinEmptyStroke, tokens.coinEmptyStroke, 1)}
  <circle cx="120" cy="120" r="107" fill="none" stroke={tokens.coinEmptyStroke} stroke-width="2" />

  <!-- liquid: back wave (depth) then front wave -->
  <g clip-path="url(#coin-{uid})">
    <g clip-path="url(#back-{uid})" opacity="0.45">
      {@render coin(`url(#gold-${uid})`, "rgba(255,215,154,0.33)", tokens.glyphOn, 1)}
    </g>
    <g clip-path="url(#front-{uid})">
      {@render coin(`url(#gold-${uid})`, "rgba(255,215,154,0.33)", tokens.glyphOn, 1)}
    </g>
  </g>

  <!-- liquid surface highlight -->
  {#if level.current > 0 && level.current < 0.999}
    <g clip-path="url(#coin-{uid})">
      <path d={wave(waveY)} fill="none" stroke={tokens.btcLight} stroke-width="2.5" opacity="0.75">
        {#if !reducedMotion}<animateTransform attributeName="transform" type="translate" from="0 0" to="-240 0" dur="4.5s" repeatCount="indefinite" />{/if}
      </path>
    </g>
  {/if}

  <!-- rim highlight -->
  <circle cx="120" cy="120" r="107" fill="none" stroke="url(#gold-{uid})" stroke-width="2" opacity={0.25 + 0.75 * p} />
</svg>
