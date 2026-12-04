import type { NextConfig } from "next";

// The Go API is private; the browser only talks to this origin, so session cookies stay first-party.
const BACKEND_URL = process.env.BACKEND_URL ?? "http://127.0.0.1:8080";

const nextConfig: NextConfig = {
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
  // Every page sits behind a client-side session check (app-shell.tsx), so the server-rendered
  // shell never contains page content and default instant-navigation validation flags each route.
  // Validate only segments that opt in with `export const instant`.
  experimental: {
    instantInsights: { validationLevel: "manual-warning" },
  },
  rewrites: async () => [
    { source: "/api/:path*", destination: `${BACKEND_URL}/api/:path*` },
    { source: "/health/:path*", destination: `${BACKEND_URL}/health/:path*` },
  ],
};

export default nextConfig;
