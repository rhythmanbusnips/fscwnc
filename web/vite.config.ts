// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  build: { outDir: "../.local/web", emptyOutDir: true },
  server: { proxy: { "/api": "http://127.0.0.1:8080" } },
});
