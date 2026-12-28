import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

const SERVER = process.env.SERVER_HOST ?? "localhost:8080";
const APP_VERSION = process.env.APP_VERSION || "dev";

export default defineConfig({
  define: {
    "import.meta.env.APP_VERSION": JSON.stringify(APP_VERSION),
  },
  resolve: { tsconfigPaths: true },
  plugins: [react(), tailwindcss()],
  server: {
    host: "0.0.0.0",
    proxy: {
      "/api": { target: `http://${SERVER}`, ws: true },
      "/flowers": `http://${SERVER}`,
      "/healthz": `http://${SERVER}`,
    },
  },
});
