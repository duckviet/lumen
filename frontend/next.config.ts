import type { NextConfig } from "next";

// The Go API is private; the browser only talks to this origin, so session cookies stay first-party.
const BACKEND_URL = process.env.BACKEND_URL ?? "http://127.0.0.1:8080";

// No cacheComponents/partialPrefetching: OpenNext on Cloudflare Workers doesn't support them yet
// (every page hangs or 500s). Revisit when https://github.com/opennextjs/opennextjs-cloudflare/pull/1318 lands.
const nextConfig: NextConfig = {
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  rewrites: async () => [
    { source: "/api/:path*", destination: `${BACKEND_URL}/api/:path*` },
    { source: "/health/:path*", destination: `${BACKEND_URL}/health/:path*` },
  ],
};

export default nextConfig;
