import type { NextConfig } from "next";

import { AuthPath } from "./constants/url-path";

// The Go API runs on :8080. The browser only ever talks to Next (:3000), so the
// session cookie stays same-origin and no CORS setup is needed.
const API_URL = process.env.API_URL ?? "http://localhost:8080";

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
  images: { unoptimized: true },
  async redirects() {
    // ponytail: no landing page yet; point "/" at /dashboard once the app shell exists.
    return [{ source: "/", destination: AuthPath.LOGIN, permanent: false }];
  },
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${API_URL}/api/:path*` }];
  },
  async headers() {
    // The reset token sits in the URL; never leak it to other sites via Referer.
    return [
      {
        source: AuthPath.RESET_PASSWORD,
        headers: [{ key: "Referrer-Policy", value: "no-referrer" }],
      },
    ];
  },
};

export default nextConfig;
