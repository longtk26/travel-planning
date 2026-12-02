import type { NextConfig } from "next";

const apiBaseUrl = process.env.API_BASE_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  // Docker: `next build` emits a self-contained server (.next/standalone) with only the files it needs.
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  // The browser talks to the Go API through this same-origin path: no CORS, and the API's
  // relative photo URLs (/api/v1/places/:id/photos/:n) resolve without extra config.
  async rewrites() {
    return [{ source: "/api/v1/:path*", destination: `${apiBaseUrl}/api/v1/:path*` }];
  },
};

export default nextConfig;
