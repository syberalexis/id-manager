import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The built SPA is embedded into the Go binary (web/dist) and served at the root.
export default defineConfig({
  plugins: [react()],
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:7070",
    },
  },
});
