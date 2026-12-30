import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwind from "@tailwindcss/vite";
export default defineConfig({
  plugins: [react(), tailwind()],
  resolve: {
    alias: { "@": path.resolve(__dirname, "./client") },
  },
  server: {
    host: "127.0.0.1",
    strictPort: true,
    proxy: {
      "/api": "http://127.0.0.1:8080",
      "/oauth/device": "http://127.0.0.1:8080",
      "/oauth/token": "http://127.0.0.1:8080",
    },
  },
  build: {
    outDir: "web/dist",
    emptyOutDir: true,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (
            id.includes("/node_modules/@base-ui/") ||
            id.includes("/node_modules/@floating-ui/")
          )
            return "controls";
          if (/\/node_modules\/(react|react-dom|scheduler)\//.test(id))
            return "react";
          if (id.includes("/node_modules/@tanstack/")) return "tanstack";
        },
      },
    },
  },
});
