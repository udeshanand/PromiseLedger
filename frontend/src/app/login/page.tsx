"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { AuthForm, type Credentials } from "@/components/auth-form";
import { useAuth } from "@/components/auth-provider";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

export default function LoginPage() {
  const router=useRouter();const {configured}=useAuth();
  async function signIn({email,password}:Credentials){
    const client=getSupabaseBrowserClient();if(!client)throw new Error("Authentication is not configured. Set the public Supabase URL and publishable key in frontend/.env.local.");
    const {error}=await client.auth.signInWithPassword({email,password});if(error)throw new Error(error.message);
    const invite = new URLSearchParams(window.location.hash.slice(1)).get("invite");
    router.replace(invite && /^[0-9a-f]{64}$/.test(invite) ? `/invites#token=${invite}` : "/dashboard");
  }
  return <main className="auth-page page-width"><section className="auth-card"><p className="eyebrow">Welcome back</p><h1>Sign in to your workspace</h1><p className="muted">Continue to your shared agreements and commitments.</p>{!configured&&<div className="notice notice-warning" role="status">Supabase Auth is not configured yet. Copy <code>frontend/.env.example</code> to <code>frontend/.env.local</code> and add your project URL and publishable key.</div>}<AuthForm mode="login" onSubmit={signIn}/><p className="auth-alternate"><Link href="/auth/recover">Forgot password?</Link></p><p className="auth-alternate">New to PromiseLedger? <Link href="/register">Create an account</Link></p></section></main>;
}
