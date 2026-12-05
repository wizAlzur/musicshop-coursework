import { readFileSync } from "node:fs";
import { Agent } from "node:https";
import { resolve } from "node:path";
import { defineConfig } from "vite";

const pages = ["index", "catalog", "auth", "cart", "orders", "payment-result"];

export default defineConfig(({ command }) => ({
  server: command === "serve" ? {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": {
        target: "https://localhost:18443",
        agent: new Agent({ ca: readFileSync(new URL("../backend/.local/certs/localhost.crt", import.meta.url)) })
      }
    }
  } : undefined,
  build: {
    assetsInlineLimit: 0,
    rollupOptions: {
      input: Object.fromEntries(pages.map((name) => [name, resolve(import.meta.dirname, `${name}.html`)]))
    }
  }
}));
