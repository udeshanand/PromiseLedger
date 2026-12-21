import type { Session } from "@supabase/supabase-js";

export type Agreement = { id: string; title: string; currency: string; state: string; revision: number; created_by: string; party: "CLIENT" | "PROVIDER"; active_version_id: string | null };
export type Term = { stable_term_key: string; description: string; acceptance_criteria: string[]; due_at: string | null; review_days: number; payment_due_days: number; amount_minor: number };
export type Version = { id: string; version_no: number; parent_id: string | null; change_type: "INITIAL" | "AMENDMENT"; state: string; author_id: string; content_hash: string | null; canonical_schema_version: number; terms: Term[]; approvals: string[] };
export type Evidence = { id: string; filename: string; media_type: string; size_bytes: number; uploaded_at: string };
export type Submission = { id: string; revision_no: number; author_id: string; note: string; submitted_at: string; decision: "ACCEPTED" | "REVISION_REQUESTED" | null; reason: string; evidence: Evidence[] };
export type Payment = { id: string; amount_minor: number; currency: string; reference: string; state: string; replacement_of_payment_id: string | null; created_at: string; correction_request_hash: string | null };
export type Obligation = { id: string; agreement_id: string; version_id: string; stable_term_key: string; description: string; acceptance_criteria: string[]; due_at: string | null; amount_minor: number; state: string; risk: string; responsible_party: string; confirmed_minor: number; submissions: Submission[]; payments: Payment[] };
export type ActivityEvent = { sequence: number; actor_id: string; action: string; resource_type: string; resource_id: string | null; occurred_at: string };
export type ActivityPage = { items: ActivityEvent[]; next_cursor: string | null };

export async function api<T>(session: Session, path: string, method = "GET", body?: unknown, idempotencyKey?: string, signal?: AbortSignal, credential?: "byok"): Promise<T> {
  const base = process.env.NEXT_PUBLIC_API_URL;
  if (!base) throw new Error("The backend API URL is not configured.");
  if (credential === "byok") {
    const endpoint = new URL(base);
    const loopback = ["localhost", "127.0.0.1", "[::1]"];
    const local = typeof window !== "undefined" && loopback.includes(window.location.hostname) &&
      endpoint.protocol === "http:" && loopback.includes(endpoint.hostname);
    if ((!local && endpoint.protocol !== "https:") || endpoint.username || endpoint.password ||
        endpoint.search || endpoint.hash || endpoint.pathname !== "/") {
      throw new Error("Connect to the PromiseLedger API over HTTPS to use a cloud key.");
    }
  }
  const response = await fetch(`${base.replace(/\/$/, "")}/api/v1${path}`, {
    method,
    headers: { Authorization: `Bearer ${session.access_token}`, ...(body === undefined ? {} : { "Content-Type": "application/json" }), ...(method === "GET" ? {} : { "Idempotency-Key": idempotencyKey || crypto.randomUUID() }) },
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
    ...(credential === "byok" ? { redirect: "error", credentials: "omit", referrerPolicy: "no-referrer" } as const : {}),
    signal,
  });
  if (response.status === 401) throw new Error("Your session expired. Sign in again.");
  if (!response.ok) {
    const error = await response.json().catch(() => null) as { message?: string } | null;
    throw new Error(error?.message || `Request failed (${response.status}).`);
  }
  return response.status === 204 ? undefined as T : await response.json() as T;
}

export async function apiForm<T>(session: Session, path: string, form: FormData, signal?: AbortSignal): Promise<T> {
  const base = process.env.NEXT_PUBLIC_API_URL;
  if (!base) throw new Error("The backend API URL is not configured.");
  const response = await fetch(`${base.replace(/\/$/, "")}/api/v1${path}`, {
    method: "POST",
    headers: { Authorization: `Bearer ${session.access_token}`, "Idempotency-Key": crypto.randomUUID() },
    body: form,
    cache: "no-store",
    signal,
  });
  if (response.status === 401) throw new Error("Your session expired. Sign in again.");
  if (!response.ok) {
    const error = await response.json().catch(() => null) as { message?: string } | null;
    throw new Error(error?.message || `Request failed (${response.status}).`);
  }
  return await response.json() as T;
}

export async function apiHTML(session: Session, path: string): Promise<string> {
  const base = process.env.NEXT_PUBLIC_API_URL;
  if (!base) throw new Error("The backend API URL is not configured.");
  const response = await fetch(`${base.replace(/\/$/, "")}/api/v1${path}`, {
    headers: { Authorization: `Bearer ${session.access_token}` }, cache: "no-store",
  });
  if (response.status === 401) throw new Error("Your session expired. Sign in again.");
  if (!response.ok) throw new Error(`Report request failed (${response.status}).`);
  return response.text();
}
