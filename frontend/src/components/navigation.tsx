"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/auth-provider";

export function Navigation() {
  const { user, signOut } = useAuth();
  const router = useRouter();
  async function logout() {
    try { await signOut(); } finally { router.replace("/"); }
  }
  return (
    <header className="site-header">
      <Link className="brand" href="/" aria-label="PromiseLedger home"><span className="brand-mark">P</span>PromiseLedger</Link>
      <nav aria-label="Main navigation">
        {user ? <><Link href="/dashboard">Dashboard</Link><button className="nav-button" type="button" onClick={() => void logout()}>Sign out</button></> : <><Link href="/login">Sign in</Link><Link className="nav-cta" href="/register">Get started</Link></>}
      </nav>
    </header>
  );
}
