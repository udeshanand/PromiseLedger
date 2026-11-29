"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { getSupabaseBrowserClient } from "@/lib/supabase";

export default function AuthCallbackPage(){
  const router=useRouter();const [message,setMessage]=useState("Completing authentication…");
  useEffect(()=>{
    let active=true;const client=getSupabaseBrowserClient();const code=new URLSearchParams(window.location.search).get("code");
    if(!client){void Promise.resolve().then(()=>{if(active)setMessage("Authentication is not configured. Return to sign in after setup.");});return()=>{active=false;};}
    if(!code){void Promise.resolve().then(()=>{if(active)setMessage("The authentication link is missing or expired. Request a new link and try again.");});return()=>{active=false;};}
    void client.auth.exchangeCodeForSession(code).then(({error})=>{
      if(!active)return;if(error){setMessage("The authentication link could not be verified. Request a new link and try again.");return;}router.replace("/dashboard");
    });
    return()=>{active=false;};
  },[router]);
  return <main className="auth-page page-width"><section className="auth-card"><p className="eyebrow">Authentication</p><h1>Finishing sign in</h1><p className="muted" role="status">{message}</p></section></main>;
}
