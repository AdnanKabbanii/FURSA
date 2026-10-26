import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Allow an isolated verification build without replacing a running preview.
  distDir: process.env.FURSA_NEXT_DIST_DIR ?? ".next",
  cacheComponents: true,
  // Don't advertise the framework version to scanners.
  poweredByHeader: false,
  experimental: {
    // The /api/v1 rewrite proxy defaults to a 30 s timeout; idea generation
    // can take longer when the pipeline repairs a draft. The Go route allows 3 min.
    proxyTimeout: 180_000,
  },
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  // The browser talks to the Go API through this same-origin path, so the
  // session cookie is first-party and CSRF checks see a same-origin request.
  async rewrites() {
    const api = process.env.FURSA_API_URL ?? "http://localhost:8080";
    return [{ source: "/api/v1/:path*", destination: `${api}/api/v1/:path*` }];
  },
  // Baseline browser hardening for every page. A full Content-Security-Policy
  // needs nonces for the inline theme script; tracked separately.
  async headers() {
    return [{
      source: "/:path*",
      headers: [
        { key: "X-Content-Type-Options", value: "nosniff" },
        { key: "X-Frame-Options", value: "DENY" },
        { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
        { key: "Permissions-Policy", value: "camera=(), microphone=(self), geolocation=()" },
      ],
    }];
  },
  // "/" is redirected by src/proxy.ts to the visitor's language.
};

export default nextConfig;
