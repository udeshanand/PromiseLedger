"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

type Outcome = "signed-in" | "recover" | "invalid";

async function completeLink(): Promise<Outcome> {
  const query = new URLSearchParams(window.location.search);
  const code = query.get("code");
  window.history.replaceState(null, "", window.location.pathname);
  const client = getSupabaseBrowserClient();
  if (!client || !code || query.has("error")) return "invalid";

  const { data, error } = await client.auth.exchangeCodeForSession(code);
  if (error || !data.session) return "invalid";
  if ("redirectType" in data && data.redirectType === "recovery") return "recover";
  return "signed-in";
}

export default function AuthCallbackPage() {
  const router = useRouter();
  const exchange = useRef<Promise<Outcome> | null>(null);
  const [outcome, setOutcome] = useState<Outcome>();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let active = true;
    exchange.current ??= completeLink().catch(() => "invalid");
    void exchange.current.then((result) => {
      if (!active) return;
      if (result === "signed-in") router.replace("/dashboard");
      else setOutcome(result);
    });
    return () => { active = false; };
  }, [router]);

  async function savePassword(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const client = getSupabaseBrowserClient();
    if (!client || outcome !== "recover") return;
    const password = String(new FormData(event.currentTarget).get("password"));
    setBusy(true);
    setMessage("");
    try {
      const { error } = await client.auth.updateUser({ password });
      if (error) throw error;
      await client.auth.signOut({ scope: "local" });
      router.replace("/login");
    } catch {
      setMessage("The password could not be updated. Check the password or request a fresh recovery link.");
    } finally {
      setBusy(false);
    }
  }

  return <main className="auth-page page-width"><section className="auth-card">
    <h1>{outcome === "recover" ? "Choose a new password" : "Completing authentication"}</h1>
    {outcome === "recover" ? <form className="auth-form" onSubmit={savePassword}>
      <label htmlFor="new-password">New password</label>
      <input id="new-password" name="password" type="password" autoComplete="new-password" minLength={8} required />
      <button className="button button-primary" type="submit" disabled={busy}>Update password</button>
      {message && <p className="form-error" role="alert">{message}</p>}
    </form> : outcome === "invalid" ? <>
      <p role="status">The authentication link is invalid or expired. Open a fresh link in the browser you used to request it.</p>
      <Link href="/login">Return to sign in</Link>
    </> : <p role="status">Verifying your link…</p>}
  </section></main>;
}
