"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";

export function Navigation() {
  const { user, signOut } = useAuth();
  const router = useRouter();
  const [signOutError, setSignOutError] = useState(false);
  const [signingOut, setSigningOut] = useState(false);
  async function logout() {
    setSignOutError(false);
    setSigningOut(true);
    try {
      await signOut();
      router.replace("/");
    } catch {
      setSignOutError(true);
    } finally {
      setSigningOut(false);
    }
  }
  return (
    <>
      <header className="site-header">
        <Link className="brand" href="/" aria-label="PromiseLedger home"><span className="brand-mark">P</span>PromiseLedger</Link>
        <nav aria-label="Main navigation">
          {user ? <><Link href="/dashboard">Dashboard</Link><button className="nav-button" type="button" disabled={signingOut} onClick={() => void logout()}>{signingOut ? "Signing out…" : "Sign out"}</button></> : <><Link href="/login">Sign in</Link><Link className="nav-cta" href="/register">Get started</Link></>}
        </nav>
      </header>
      {signOutError && <p className="notice notice-warning page-width" role="alert">Sign out failed. You are still signed in. Try again.</p>}
    </>
  );
}
