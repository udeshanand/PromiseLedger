"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { api, type Agreement } from "@/lib/promiseledger-api";

type Profile = { id: string; display_name: string };

export default function DashboardPage() {
  const router = useRouter();
  const { loading, session, configured } = useAuth();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState("");
  const [agreements, setAgreements] = useState<Agreement[] | null>(null);
  const [title, setTitle] = useState("");
  const [party, setParty] = useState<"CLIENT" | "PROVIDER">("CLIENT");
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const apiURL = process.env.NEXT_PUBLIC_API_URL;
  const configurationError = !apiURL ? "The backend API URL is not configured." : "";

  useEffect(() => {
    if (loading) return;
    if (!configured || !session) {
      router.replace("/login");
      return;
    }
    if (!apiURL) return;

    let active = true;
    void fetch(`${apiURL.replace(/\/$/, "")}/api/v1/me`, {
      headers: { Authorization: `Bearer ${session.access_token}` },
    })
      .then(async (response) => {
        if (!response.ok) {
          throw new Error(response.status === 503 ? "The backend or database is not ready yet." : "Your profile could not be loaded.");
        }
        return await response.json() as Profile;
      })
      .then((data) => { if (active) setProfile(data); })
      .catch((cause: unknown) => {
        if (active) setError(cause instanceof Error ? cause.message : "The backend could not be reached.");
      });
    void api<Agreement[]>(session, "/agreements")
      .then((data) => { if (active) setAgreements(data); })
      .catch((cause: unknown) => { if (active) setError(cause instanceof Error ? cause.message : "Agreements could not be loaded."); });
    return () => { active = false; };
  }, [apiURL, configured, loading, router, session]);

  async function createAgreement(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!session || !title.trim() || saving) return;
    setSaving(true); setFormError("");
    try {
      const agreement = await api<Agreement>(session, "/agreements", "POST", { title: title.trim(), party });
      router.push(`/agreements/${agreement.id}`);
    } catch (cause) {
      setFormError(cause instanceof Error ? cause.message : "Agreement could not be created.");
    } finally { setSaving(false); }
  }

  if (loading) return <main className="page-width dashboard"><p role="status">Restoring your session…</p></main>;
  if (error || configurationError) {
    return <main className="page-width dashboard"><div className="notice notice-warning" role="alert">{error || configurationError}</div><p>Sign-in succeeded, but the profile service may still need configuration.</p></main>;
  }
  return (
    <main className="page-width dashboard">
      <p className="eyebrow">Your workspace</p>
      <h1>Welcome{profile?.display_name ? `, ${profile.display_name}` : ""}</h1>
      <p className="muted">Create a shared agreement or return to an existing one.</p>
      <section className="dashboard-card">
        <span className="card-icon" aria-hidden="true">✓</span>
        <div>
          <h2>Account connected</h2>
          <p>{profile ? "Your authenticated profile was retrieved from the Go API." : "Loading your profile…"}</p>
          {profile && <code className="profile-id">{profile.id}</code>}
        </div>
      </section>
      <div className="workspace-grid">
        <section className="dashboard-card stack" aria-labelledby="create-heading">
          <h2 id="create-heading">New agreement</h2>
          <form className="auth-form" onSubmit={(event) => void createAgreement(event)}>
            <label htmlFor="agreement-title">Agreement title</label>
            <input id="agreement-title" value={title} onChange={(event) => setTitle(event.target.value)} required maxLength={200} placeholder="Website project" />
            <label htmlFor="agreement-party">Your role in this agreement</label>
            <select id="agreement-party" value={party} onChange={(event) => setParty(event.target.value as "CLIENT" | "PROVIDER")}><option value="CLIENT">Client</option><option value="PROVIDER">Provider</option></select>
            {formError && <p className="form-error" role="alert">{formError}</p>}
            <button className="button button-primary" disabled={saving}>{saving ? "Creating…" : "Create draft"}</button>
          </form>
        </section>
        <section aria-labelledby="agreements-heading">
          <h2 id="agreements-heading">Your agreements</h2>
          {agreements === null ? <p role="status">Loading agreements…</p> : agreements.length === 0 ? <p className="notice">No agreements yet. Create a draft to begin.</p> :
            <ul className="agreement-list">{agreements.map((agreement) => <li key={agreement.id}><Link href={`/agreements/${agreement.id}`}><strong>{agreement.title}</strong><span>{agreement.state.toLowerCase()} · {agreement.party.toLowerCase()}</span></Link></li>)}</ul>}
        </section>
      </div>
    </main>
  );
}
