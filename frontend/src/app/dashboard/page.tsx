"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";

type Profile = { id: string; display_name: string };

export default function DashboardPage() {
  const router = useRouter();
  const { loading, session, configured } = useAuth();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState("");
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
    return () => { active = false; };
  }, [apiURL, configured, loading, router, session]);

  if (loading) return <main className="page-width dashboard"><p role="status">Restoring your session…</p></main>;
  if (error || configurationError) {
    return <main className="page-width dashboard"><div className="notice notice-warning" role="alert">{error || configurationError}</div><p>Sign-in succeeded, but the profile service may still need configuration.</p></main>;
  }
  return (
    <main className="page-width dashboard">
      <p className="eyebrow">Your workspace</p>
      <h1>Welcome{profile?.display_name ? `, ${profile.display_name}` : ""}</h1>
      <p className="muted">Your PromiseLedger foundation is ready for agreement workflows in a later phase.</p>
      <section className="dashboard-card">
        <span className="card-icon" aria-hidden="true">✓</span>
        <div>
          <h2>Account connected</h2>
          <p>{profile ? "Your authenticated profile was retrieved from the Go API." : "Loading your profile…"}</p>
          {profile && <code className="profile-id">{profile.id}</code>}
        </div>
      </section>
      <div className="notice"><strong>Product workflows are not available yet.</strong><br />Agreement creation and invitations will be added in a later implementation phase.</div>
    </main>
  );
}
