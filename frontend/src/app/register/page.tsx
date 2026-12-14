"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { AuthForm, type Credentials } from "@/components/auth-form";
import { useAuth } from "@/components/auth-provider";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

export default function RegisterPage() {
  const router=useRouter();const {configured}=useAuth();const [confirmation,setConfirmation]=useState(false);
  async function signUp({email,password}:Credentials){
    const client=getSupabaseBrowserClient();if(!client)throw new Error("Authentication is not configured. Set the public Supabase URL and publishable key in frontend/.env.local.");
    const {data,error}=await client.auth.signUp({email,password,options:{emailRedirectTo:`${window.location.origin}/auth/callback`}});if(error)throw new Error(error.message);
    if(data.session)router.replace("/dashboard");else setConfirmation(true);
  }
  return <main className="auth-page page-width"><section className="auth-card"><p className="eyebrow">Get started</p><h1>Create your account</h1><p className="muted">One account can take either party role in different agreements.</p>{!configured&&<div className="notice notice-warning" role="status">Supabase Auth is not configured yet. Add the public project URL and publishable key to <code>frontend/.env.local</code>.</div>}{confirmation&&<div className="notice" role="status">Account request received. If email verification is enabled, check your inbox to finish signing up. Delivery is not verified in this environment.</div>}<AuthForm mode="register" onSubmit={signUp}/><p className="auth-alternate">Already registered? <Link href="/login">Sign in</Link></p></section></main>;
}
