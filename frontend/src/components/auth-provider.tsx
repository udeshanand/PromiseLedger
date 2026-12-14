"use client";

import { createContext, useContext, useEffect, useMemo, useState } from "react";
import type { Session, User } from "@supabase/supabase-js";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

type AuthState = {
  configured: boolean;
  loading: boolean;
  session: Session | null;
  user: User | null;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const client = useMemo(() => getSupabaseBrowserClient(), []);
  const [session, setSession] = useState<Session | null>(null);
  const [sessionResolved, setSessionResolved] = useState(false);
  const loading = client !== null && !sessionResolved;

  useEffect(() => {
    if (!client) {
      return;
    }
    let active = true;
    let authEventCount = 0;
    const snapshotEventCount = authEventCount;
    const { data: listener } = client.auth.onAuthStateChange((_event, nextSession) => {
      if (active) {
        authEventCount++;
        setSession(nextSession);
        setSessionResolved(true);
      }
    });
    void client.auth.getSession().then(({ data, error }) => {
      if (!active || authEventCount !== snapshotEventCount) return;
      if (!error) setSession(data.session);
      setSessionResolved(true);
    }).catch(() => { if (active && authEventCount === snapshotEventCount) setSessionResolved(true); });
    return () => {
      active = false;
      listener.subscription.unsubscribe();
    };
  }, [client]);

  const value = useMemo<AuthState>(() => ({
    configured: client !== null,
    loading,
    session,
    user: session?.user ?? null,
    signOut: async () => {
      if (!client) return;
      const { error } = await client.auth.signOut();
      if (error) throw error;
      setSession(null);
    },
  }), [client, loading, session]);

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth must be used inside AuthProvider");
  return value;
}
