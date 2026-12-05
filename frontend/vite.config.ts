import { defineConfig } from "vite";
import { fileURLToPath } from "node:url";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  resolve: {
    alias: {
      $bindings: fileURLToPath(new URL("./bindings/twentyonem/internal", import.meta.url)),
      $shared: fileURLToPath(new URL("./src/shared", import.meta.url)),
      $features: fileURLToPath(new URL("./src/features", import.meta.url)),
    },
  },
  plugins: [tailwindcss(), svelte(), wails("./bindings")],
  build: {
    // desktop app: the bundle is loaded from disk, chunk size is not a concern
    chunkSizeWarningLimit: 1500,
  },
  test: {
    include: ["src/**/*.test.ts"],
  },
});
