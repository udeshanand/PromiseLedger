import type { NextConfig } from "next";
import { PHASE_PRODUCTION_BUILD } from "next/constants";

function httpsOrigin(value: string | undefined, name: string): string {
  const origin = value && URL.parse(value);
  if (!origin || origin.protocol !== "https:" || origin.username || origin.password || origin.pathname !== "/" ||
    origin.search || origin.hash || value?.includes("?") || value?.includes("#")) {
    throw new Error(`${name} must be an HTTPS origin.`);
  }
  return origin.origin;
}

function publishableKey(key: string | undefined): boolean {
  if (key?.startsWith("sb_publishable_")) return true;
  try {
    const parts = key?.split(".");
    return parts?.length === 3 && JSON.parse(Buffer.from(parts[1], "base64url").toString()).role === "anon";
  } catch {
    return false;
  }
}

export default function config(phase: string): NextConfig {
  const building = phase === PHASE_PRODUCTION_BUILD;
  const origins = building ? [
    httpsOrigin(process.env.NEXT_PUBLIC_API_URL, "NEXT_PUBLIC_API_URL"),
    httpsOrigin(process.env.NEXT_PUBLIC_SUPABASE_URL, "NEXT_PUBLIC_SUPABASE_URL"),
  ] : [];
  if (building && !publishableKey(process.env.NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY)) {
    throw new Error("NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY must be a public Supabase key.");
  }

  return {
    poweredByHeader: false,
    reactStrictMode: true,
    async headers() {
      const headers = [
        { key: "X-Content-Type-Options", value: "nosniff" },
        { key: "Referrer-Policy", value: "no-referrer" },
        { key: "X-Frame-Options", value: "DENY" },
        { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
      ];
      if (building) {
        headers.push({ key: "Content-Security-Policy", value: [
          "default-src 'self'", "script-src 'self' 'unsafe-inline'", "style-src 'self' 'unsafe-inline'",
          `connect-src 'self' ${origins.join(" ")}`, "img-src 'self' data: blob:", "object-src 'none'",
          "frame-ancestors 'none'", "base-uri 'self'", "form-action 'self'",
        ].join("; ") });
      }
      return [
        { source: "/:path*", headers },
        { source: "/auth/callback", headers: [{ key: "Cache-Control", value: "private, no-store" }] },
      ];
    },
  };
}
