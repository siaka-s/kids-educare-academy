import type { NextConfig } from "next";

// Address of the Go API as seen from the Next.js server.
// Development default: the API started with `go run ./cmd/api`.
const apiInternalUrl = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  // Production image (Dockerfile): .next/standalone holds a small server.js
  // with only the files it needs, instead of the whole node_modules.
  output: "standalone",
  // The browser always calls /api/... on the site itself, as in production
  // where the reverse proxy sends /api/* to Go. Here Next.js forwards it.
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiInternalUrl}/api/:path*` }];
  },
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
};

export default nextConfig;
