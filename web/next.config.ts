import path from "path";
import type { NextConfig } from "next";

const apiOrigin = (process.env.IAPI_API_ORIGIN ?? "http://127.0.0.1:8088").replace(/\/$/, "");

const nextConfig: NextConfig = {
  outputFileTracingRoot: path.join(__dirname),
  env: {
    NEXT_PUBLIC_COLLECT_ORIGIN: apiOrigin,
  },
  async rewrites() {
    return [{ source: "/backend/:path*", destination: `${apiOrigin}/:path*` }];
  },
};

export default nextConfig;
