"use client";

import { useCallback, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { useAuth } from "@/components/auth-provider";
import { api, type Agreement, type Term, type Version } from "@/lib/promiseledger-api";
import { ExecutionPanel } from "@/components/agreement-execution-panel";
import { AIExtractionPanel, type DraftSuggestion } from "@/components/ai-extraction-panel";

const emptyTerm = (): Term => ({ stable_term_key: "", description: "", acceptance_criteria: [], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 0 });
const formatMoney = (minor: number) => new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(minor / 100);
function termChanges(before: Term, after: Term): string[] {
  const fields: {name:string;old:string;next:string}[] = [
    {name:"Description",old:before.description,next:after.description},
    {name:"Acceptance criteria",old:before.acceptance_criteria.join("; "),next:after.acceptance_criteria.join("; ")},
    {name:"Due date",old:before.due_at || "None",next:after.due_at || "None"},
    {name:"Amount",old:formatMoney(before.amount_minor),next:formatMoney(after.amount_minor)},
    {name:"Review days",old:String(before.review_days),next:String(after.review_days)},
    {name:"Payment due days",old:String(before.payment_due_days),next:String(after.payment_due_days)},
  ];
  return fields.filter((field) => field.old !== field.next).map((field) => `${field.name}: ${field.old} → ${field.next}`);
}

export default function AgreementPage() {
  const id = useParams<{ id: string }>().id;
  const auth = useAuth();
  return <AgreementWorkspace key={`${id}:${auth.session?.user?.id ?? "anonymous"}`} id={id} auth={auth} />;
}

type DraftTerm = Omit<Term, "amount_minor"> & { amount_minor: number | null };

function AgreementWorkspace({ id, auth }: { id: string; auth: ReturnType<typeof useAuth> }) {
  const router = useRouter();
  const { loading, session } = auth;
  const [agreement, setAgreement] = useState<Agreement | null>(null);
  const [versions, setVersions] = useState<Version[]>([]);
  const [terms, setTerms] = useState<DraftTerm[]>([emptyTerm()]);
  const [ready, setReady] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [email, setEmail] = useState("");
  const [invite, setInvite] = useState("");
  const [pendingInvites, setPendingInvites] = useState<{id:string;email:string;expires_at:string}[]>([]);

  const refresh = useCallback(async () => {
    if (!session) return;
    const [a, v] = await Promise.all([api<Agreement>(session, `/agreements/${id}`), api<Version[]>(session, `/agreements/${id}/versions`)]);
    setAgreement(a); setVersions(v); setReady(true);
    if (a.created_by === session.user.id) setPendingInvites(await api(session, `/agreements/${id}/invites`));
    const draft = v.find((item) => item.change_type === "INITIAL" && item.state === "DRAFT");
    if (draft) setTerms(draft.terms.length ? draft.terms : [emptyTerm()]);
  }, [id, session]);

  useEffect(() => {
    if (loading) return;
    if (!session) { router.replace("/login"); return; }
    let active = true;
    void Promise.all([api<Agreement>(session, `/agreements/${id}`), api<Version[]>(session, `/agreements/${id}/versions`)])
      .then(async ([a, v]) => { if (active) { setAgreement(a); setVersions(v); setReady(true); const draft = v.find((item) => item.change_type === "INITIAL" && item.state === "DRAFT"); if (draft) setTerms(draft.terms.length ? draft.terms : [emptyTerm()]); if (a.created_by === session.user.id) { const invitations = await api<{id:string;email:string;expires_at:string}[]>(session, `/agreements/${id}/invites`); if (active) setPendingInvites(invitations); } } })
      .catch((cause: unknown) => { if (active) { setError(cause instanceof Error ? cause.message : "Agreement could not be loaded."); setReady(true); } });
    return () => { active = false; };
  }, [id, loading, router, session]);

  async function act(fn: () => Promise<unknown>, message: string) {
    setBusy(true); setError(""); setSuccess("");
    try { await fn(); await refresh(); setSuccess(message); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Operation failed."); }
    finally { setBusy(false); }
  }
  function updateTerm(index: number, patch: Partial<DraftTerm>) {
    setTerms((current) => current.map((term, i) => i === index ? { ...term, ...patch } : term));
  }
  function copySuggestion(suggestion: DraftSuggestion) {
    const next = { ...emptyTerm(), ...suggestion };
    setTerms((current) => current.length === 1 && JSON.stringify(current[0]) === JSON.stringify(emptyTerm()) ? [next] : [...current, next]);
  }
  const initialVersions = versions.filter((version) => version.change_type === "INITIAL");
  const latestInitial = initialVersions.at(-1);
  const latest = !agreement?.active_version_id || agreement.active_version_id === latestInitial?.id ? latestInitial : undefined;
  const draft = !agreement?.active_version_id && (agreement?.state === "DRAFT" || agreement?.state === "NEGOTIATING") ? initialVersions.find((v) => v.state === "DRAFT") : undefined;
  const proposed = !agreement?.active_version_id && agreement?.state === "NEGOTIATING" ? initialVersions.find((v) => v.state === "PROPOSED") : undefined;
  const previous = latest?.parent_id ? versions.find((v) => v.id === latest.parent_id) : null;
  if (loading || !ready) return <main className="page-width dashboard"><p role="status">Loading agreement…</p></main>;
  if (!agreement) return <main className="page-width dashboard"><p className="notice notice-warning" role="alert">{error || "Agreement not found."}</p><Link href="/dashboard">Back to dashboard</Link></main>;
  const knownRole = agreement.party === "CLIENT" || agreement.party === "PROVIDER";
  const canAct = !!session?.user?.id && !!session.access_token && agreement.id === id && knownRole;

  return <main className="page-width dashboard agreement-page">
    <Link className="text-link" href="/dashboard">← All agreements</Link>
    <p className="eyebrow">Shared agreement</p>
    <div className="agreement-heading"><div><h1>{agreement.title}</h1><p className="muted">Your role: {knownRole ? agreement.party.toLowerCase() : "unresolved"} · Revision {agreement.revision}</p></div><span className="state-pill">{agreement.state.toLowerCase()}</span></div>
    {error && <p className="notice notice-warning" role="alert">{error}</p>}
    {success && <p className="notice" role="status">{success}</p>}
    {canAct && agreement.state === "DRAFT" && agreement.created_by === session?.user.id && <section className="dashboard-card stack" aria-labelledby="invite-heading">
      <h2 id="invite-heading">Invite your counterparty</h2>
      <p className="muted">The link is bound to the invited person’s verified email and expires in 48 hours. Reissuing revokes the previous link.</p>
      <form className="inline-form" onSubmit={(event) => { event.preventDefault(); void act(async () => {
        const opposite = agreement.party === "CLIENT" ? "PROVIDER" : "CLIENT";
        const result = await api<{ token: string }>(session!, `/agreements/${id}/invites`, "POST", { email, party: opposite });
        setInvite(`${window.location.origin}/invites#token=${result.token}`);
      }, "Invite created. Share the link privately with the intended recipient."); }}>
        <label htmlFor="invite-email">Counterparty email</label><input id="invite-email" type="email" value={email} onChange={(event) => setEmail(event.target.value)} required autoComplete="email" />
        <button className="button button-primary" disabled={busy}>Create invite link</button>
      </form>
      {invite && <div className="notice"><label htmlFor="invite-link">Private invitation link</label><input id="invite-link" readOnly value={invite} onFocus={(event) => event.target.select()} /><button type="button" className="button" onClick={() => void navigator.clipboard.writeText(invite)}>Copy link</button></div>}
      {pendingInvites.map((item) => <div className="pending-invite" key={item.id}><span>Pending: {item.email} · expires {new Date(item.expires_at).toLocaleString()}</span><button type="button" className="button" disabled={busy} onClick={() => void act(() => api(session!, `/agreements/${id}/invites/${item.id}`, "DELETE"), "Invitation revoked.")}>Revoke</button></div>)}
    </section>}
    {session && canAct && <AIExtractionPanel agreementId={id} session={session} onCopy={draft ? copySuggestion : undefined} />}
    {canAct && draft && <section className="dashboard-card stack" aria-labelledby="terms-heading">
      <h2 id="terms-heading">Version {draft.version_no} draft</h2>
      <p className="muted">Both participants may edit the draft. Proposal freezes the terms for approval.</p>
      <form onSubmit={(event) => { event.preventDefault();
        if (terms.some((term) => term.amount_minor === null)) { setError("Enter an amount for each commitment before saving."); return; }
        void act(() => api(session!, `/agreements/${id}/versions/${draft.id}`, "PUT", { expected_revision: agreement.revision, terms }), "Draft saved."); }}>
        {terms.map((term, index) => <fieldset className="term-fieldset" key={index}><legend>Commitment {index + 1}</legend>
          <label htmlFor={`key-${index}`}>Stable key</label><input id={`key-${index}`} required maxLength={120} value={term.stable_term_key} onChange={(event) => updateTerm(index, { stable_term_key: event.target.value })} />
          <label htmlFor={`description-${index}`}>Description</label><textarea id={`description-${index}`} required maxLength={4000} value={term.description} onChange={(event) => updateTerm(index, { description: event.target.value })} />
          <label htmlFor={`criteria-${index}`}>Acceptance criteria, one per line</label><textarea id={`criteria-${index}`} value={term.acceptance_criteria.join("\n")} onChange={(event) => updateTerm(index, { acceptance_criteria: event.target.value.split("\n").map((v) => v.trim()).filter(Boolean) })} />
          <label htmlFor={`due-${index}`}>Due date (UTC)</label><input id={`due-${index}`} type="datetime-local" value={term.due_at ? term.due_at.slice(0, 16) : ""} onChange={(event) => updateTerm(index, { due_at: event.target.value ? new Date(`${event.target.value}Z`).toISOString() : null })} />
          <label htmlFor={`amount-${index}`}>Amount (INR)</label><input id={`amount-${index}`} type="number" required min="0" max="90071992547409" step="0.01" value={term.amount_minor === null ? "" : term.amount_minor / 100} onChange={(event) => updateTerm(index, { amount_minor: event.target.value ? Math.round(Number(event.target.value) * 100) : null })} />
          <div className="field-pair"><div><label htmlFor={`review-${index}`}>Review days</label><input id={`review-${index}`} type="number" min="0" max="365" value={term.review_days} onChange={(event) => updateTerm(index, { review_days: Number(event.target.value) })} /></div><div><label htmlFor={`payment-${index}`}>Payment due days</label><input id={`payment-${index}`} type="number" min="0" max="365" value={term.payment_due_days} onChange={(event) => updateTerm(index, { payment_due_days: Number(event.target.value) })} /></div></div>
          {terms.length > 1 && <button type="button" className="text-link" onClick={() => setTerms((current) => current.filter((_, i) => i !== index))}>Remove commitment</button>}
        </fieldset>)}
        <div className="form-actions"><button type="button" className="button" onClick={() => setTerms((current) => [...current, emptyTerm()])}>Add commitment</button><button className="button button-primary" disabled={busy}>Save draft</button></div>
      </form>
      <button className="button" disabled={busy || draft.terms.length === 0} onClick={() => void act(() => api(session!, `/agreements/${id}/versions/${draft.id}/propose`, "POST", { expected_revision: agreement.revision }), "Version proposed. Both parties can now approve its exact hash.")}>Propose saved draft</button>
    </section>}
    {latest && previous && <section className="dashboard-card stack" aria-labelledby="changes-heading"><h2 id="changes-heading">Changes from version {previous.version_no}</h2><ul className="change-list">{latest.terms.map((term) => { const before = previous.terms.find((v) => v.stable_term_key === term.stable_term_key); const changes = before ? termChanges(before, term) : []; return <li key={term.stable_term_key}><strong>{term.stable_term_key}</strong>: {before ? changes.length ? <ul>{changes.map((change) => <li key={change}>{change}</li>)}</ul> : "Unchanged" : "Added"}</li>; })}{previous.terms.filter((term) => !latest.terms.some((v) => v.stable_term_key === term.stable_term_key)).map((term) => <li key={term.stable_term_key}><strong>{term.stable_term_key}</strong>: Removed</li>)}</ul></section>}
    {proposed && <section className="dashboard-card stack" aria-labelledby="approval-heading"><h2 id="approval-heading">Version {proposed.version_no} awaiting approval</h2><p className="muted">Review every term before approving. Approval binds this version and content hash.</p><ul className="term-summary">{proposed.terms.map((term) => <li key={term.stable_term_key}><strong>{term.stable_term_key}</strong><p>{term.description}</p><small>{formatMoney(term.amount_minor)} · {term.due_at ? new Date(term.due_at).toLocaleDateString() : "No due date"}</small></li>)}</ul><p className="hash-line">SHA-256: <code>{proposed.content_hash}</code></p><p>{proposed.approvals.length} of 2 approvals recorded</p>
      {canAct && !proposed.approvals.includes(session!.user.id) && <button className="button button-primary" disabled={busy} onClick={() => void act(() => api(session!, `/agreements/${id}/versions/${proposed.id}/approve`, "POST", { agreement_id: id, version_id: proposed.id, canonical_schema_version: proposed.canonical_schema_version, content_hash: proposed.content_hash, expected_revision: agreement.revision }), "Approval recorded.")}>Approve exact version</button>}
      {canAct && <button className="button" disabled={busy} onClick={() => void act(() => api(session!, `/agreements/${id}/versions`, "POST", { parent_id: proposed.id, expected_revision: agreement.revision, terms: proposed.terms }), "New draft revision created.")}>Create revised draft</button>}
    </section>}
    {(agreement.state === "ACTIVE" || agreement.state === "COMPLETED") && <ExecutionPanel agreementId={id} onAgreementChange={setAgreement} />}
  </main>;
}
