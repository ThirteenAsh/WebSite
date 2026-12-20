import { fileURLToPath, URL } from "node:url";

import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import Inspector from "vite-plugin-vue-inspector";

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    //使用自定义的一款编辑器
    Inspector({
      launchEditor:
        process.env.LAUNCH_EDITOR ||
        (process.platform === "win32"
          ? fileURLToPath(new URL("./openidea.cmd", import.meta.url))
          : "code"),
      toggleButtonVisibility: "always",
    }),
  ],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": { target: "http://127.0.0.1:8080" },
      "/uploads": { target: "http://127.0.0.1:8080" },
    },
  },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
});
