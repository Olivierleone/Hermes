import { defineConfig, loadEnv } from "vite";
import { Agent } from "node:http";

const agent = new Agent({
  keepAlive: true,
  keepAliveMsecs: 1000,
  maxSockets: 8,
  maxFreeSockets: 4,
  scheduling: "lifo",
});

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");

  return {
    server: {
      host: "127.0.0.1",
      port: 5173,
      proxy: {
        "/api": {
          target: env.HERMES_BACKEND_URL || "http://127.0.0.1:8099",
          changeOrigin: true,
          agent,
          proxyTimeout: 30000,
          timeout: 30000,
        },
      },
    },
  };
});
