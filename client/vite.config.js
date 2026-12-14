import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// apiOrigin is the Go server that owns POST /chat.
const apiOrigin = "http://localhost:8080";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/chat": apiOrigin,
    },
  },
});
