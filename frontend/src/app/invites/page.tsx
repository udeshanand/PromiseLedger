"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { api } from "@/lib/promiseledger-api";

export default function InvitePage() {
  const [token, setToken] = useState("");
  const router = useRouter();
  const { loading, session } = useAuth();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    const sync = () => setToken(new URLSearchParams(window.location.hash.slice(1)).get("token") || "");
    window.addEventListener("hashchange", sync);
    queueMicrotask(sync);
    return () => window.removeEventListener("hashchange", sync);
  }, []);
  async function redeem() {
    if (!session || busy) return;
    if (!/^[0-9a-f]{64}$/.test(token)) { setError("Invalid invitation link."); return; }
    setBusy(true); setError("");
    try {
      const result = await api<{ agreement_id: string }>(session, "/invites/redeem", "POST", { token });
      router.replace(`/agreements/${result.agreement_id}`);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Invitation could not be redeemed.");
    } finally { setBusy(false); }
  }
  return <main className="page-width auth-page"><section className="auth-card"><p className="eyebrow">Private invitation</p><h1>Join an agreement</h1><p className="muted">Sign in with the verified email address this invitation was sent to. The link works once and expires after 48 hours.</p>
    {error && <p className="notice notice-warning" role="alert">{error}</p>}
    {loading ? <p role="status">Restoring your session…</p> : !/^[0-9a-f]{64}$/.test(token) ? <p className="notice notice-warning" role="alert">This invitation link is invalid.</p> : session ? <button className="button button-primary full-width" disabled={busy} onClick={() => void redeem()}>{busy ? "Joining…" : "Join agreement"}</button> : <p><Link className="button button-primary" href={`/login#invite=${token}`}>Sign in to join</Link></p>}
  </section></main>;
}
