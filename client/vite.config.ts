import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In development, the DCode server (server/cmd/dcode) runs on port 8080 and
// Vite forwards API and WebSocket requests to it.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      "/api": { target: "http://localhost:8080", ws: true },
    },
  },
});
