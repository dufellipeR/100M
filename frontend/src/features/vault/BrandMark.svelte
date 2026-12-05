<script lang="ts">
  let { size = 56 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
  <defs>
    <linearGradient id="bm-g" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#ffb347" />
      <stop offset="1" stop-color="#e07b00" />
    </linearGradient>
  </defs>
  <circle cx="32" cy="32" r="30" fill="url(#bm-g)" />
  <text x="32" y="44" text-anchor="middle" font-size="34" font-weight="800" fill="#1a1205" transform="rotate(14 32 32)">₿</text>
</svg>
