"use client";

import Link from "next/link";
import { type FormEvent, useState } from "react";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

export default function RecoverPage() {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const client = getSupabaseBrowserClient();
    if (!client) {
      setMessage("Authentication is unavailable. Try again later.");
      return;
    }
    const email = String(new FormData(event.currentTarget).get("email")).trim().toLowerCase();
    setBusy(true);
    try {
      await client.auth.resetPasswordForEmail(email, { redirectTo: `${window.location.origin}/auth/callback` });
    } catch {
      // Keep the public result identical regardless of account existence or delivery.
    } finally {
      setMessage("If the account can receive recovery email, open the link in this browser.");
      setBusy(false);
    }
  }

  return <main className="auth-page page-width"><section className="auth-card">
    <h1>Recover your account</h1>
    <form className="auth-form" onSubmit={submit}>
      <label htmlFor="recovery-email">Email address</label>
      <input id="recovery-email" name="email" type="email" autoComplete="email" required />
      <button className="button button-primary" disabled={busy} type="submit">Send recovery link</button>
    </form>
    <p role="status">{message}</p><Link href="/login">Return to sign in</Link>
  </section></main>;
}
