import { afterEach, describe, expect, it, vi } from "vitest";
import { api } from "./promiseledger-api";
import type { Session } from "@supabase/supabase-js";

const session = { access_token: "synthetic-test-token" } as Session;

describe("agreement API client", () => {
  const originalURL = process.env.NEXT_PUBLIC_API_URL;
  afterEach(() => { vi.unstubAllGlobals(); process.env.NEXT_PUBLIC_API_URL = originalURL; });

  it("sends the verified session token and returns persisted API data", async () => {
    process.env.NEXT_PUBLIC_API_URL = "http://localhost:8080";
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(JSON.stringify([{ id: "synthetic-id" }]), { status: 200 })));
    const result = await api<{ id: string }[]>(session, "/agreements");
    expect(result).toEqual([{ id: "synthetic-id" }]);
    expect(fetch).toHaveBeenCalledWith(expect.stringMatching(/\/api\/v1\/agreements$/), expect.objectContaining({ headers: expect.objectContaining({ Authorization: "Bearer synthetic-test-token" }) }));
  });

  it("shows session expiry and safe API errors", async () => {
    process.env.NEXT_PUBLIC_API_URL = "http://localhost:8080";
    vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(new Response("", { status: 401 })).mockResolvedValueOnce(new Response(JSON.stringify({ message: "Agreement changed. Refresh and retry." }), { status: 409 })));
    await expect(api(session, "/agreements")).rejects.toThrow("session expired");
    await expect(api(session, "/agreements")).rejects.toThrow("Agreement changed");
  });

  it("sends a stable caller-supplied idempotency key for a write", async () => {
    process.env.NEXT_PUBLIC_API_URL = "http://localhost:8080";
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(JSON.stringify({ id: "synthetic-id" }), { status: 201 })));
    await api(session, "/agreements", "POST", { title: "Synthetic", party: "CLIENT" }, "test-key-12345");
    expect(fetch).toHaveBeenCalledWith(expect.any(String), expect.objectContaining({ headers: expect.objectContaining({ "Idempotency-Key": "test-key-12345" }) }));
  });

  it("blocks non-loopback plaintext and refuses to redirect a credential request", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    const payload = { api_key: "synthetic-request-only-key" };
    process.env.NEXT_PUBLIC_API_URL = "http://insecure.example";
    await expect(api(session, "/me/ai/connection", "POST", payload, undefined, undefined, "byok")).rejects.toThrow("HTTPS");
    expect(fetch).not.toHaveBeenCalled();
    process.env.NEXT_PUBLIC_API_URL = "https://api.example";
    await api(session, "/me/ai/connection", "POST", payload, undefined, undefined, "byok");
    expect(fetch).toHaveBeenCalledWith("https://api.example/api/v1/me/ai/connection", expect.objectContaining({
      redirect: "error", credentials: "omit", referrerPolicy: "no-referrer", body: JSON.stringify(payload),
    }));
  });
});
