"use client";

import { useCallback, useEffect, useState } from "react";
import { useAuth } from "@/components/auth-provider";
import { api, apiForm, apiHTML, type ActivityEvent, type ActivityPage, type Agreement, type Obligation, type Term, type Version } from "@/lib/promiseledger-api";

const money = (minor: number) => new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(minor / 100);
const formatUTC = (value: string) => new Intl.DateTimeFormat("en-IN", { timeZone: "UTC", year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", timeZoneName: "short" }).format(new Date(value));

function TermDetails({ term }: { term: Term }) {
  return <div className="stack">
    <p>{term.description}</p>
    <ul>{term.acceptance_criteria.map((criterion, index) => <li key={index}>{criterion}</li>)}</ul>
    <p>Deadline: {term.due_at || "None"}</p>
    <p>Amount: {money(term.amount_minor)}</p>
    <p>Review days: {term.review_days} · Payment due days: {term.payment_due_days}</p>
  </div>;
}

export function ExecutionPanel({ agreementId, onAgreementChange }: { agreementId: string; onAgreementChange?: (agreement: Agreement) => void }) {
  const { session, loading } = useAuth();
  const [agreement, setAgreement] = useState<Agreement | null>(null);
  const [versions, setVersions] = useState<Version[]>([]);
  const [obligations, setObligations] = useState<Obligation[]>([]);
  const [activity, setActivity] = useState<ActivityEvent[]>([]);
  const [activityCursor, setActivityCursor] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [note, setNote] = useState<Record<string, string>>({});
  const [reason, setReason] = useState<Record<string, string>>({});
  const [reportAmount, setReportAmount] = useState<Record<string, string>>({});
  const [paymentReference, setPaymentReference] = useState<Record<string, string>>({});
  const [correctionAmount, setCorrectionAmount] = useState<Record<string, string>>({});
  const [stagedEvidence, setStagedEvidence] = useState<Record<string, string>>({});
  const [amendmentTerms, setAmendmentTerms] = useState<Term[]>([]);
  const [amendmentRevision, setAmendmentRevision] = useState<number | null>(null);

  const refresh = useCallback(async () => {
    if (!session) return;
    const [a, o, v, events] = await Promise.all([
      api<Agreement>(session, `/agreements/${agreementId}`),
      api<Obligation[]>(session, `/agreements/${agreementId}/obligations`),
      api<Version[]>(session, `/agreements/${agreementId}/versions`),
      api<ActivityPage>(session, `/agreements/${agreementId}/activity`),
    ]);
    setAgreement(a); setObligations(o); setVersions(v); setActivity(events.items); setActivityCursor(events.next_cursor);
    onAgreementChange?.(a);
  }, [agreementId, session, onAgreementChange]);

  useEffect(() => {
    let active = true;
    void Promise.resolve().then(() => refresh()).catch((cause: unknown) => {
      if (active) setError(cause instanceof Error ? cause.message : "Execution data could not be loaded.");
    });
    return () => { active = false; };
  }, [refresh]);

  async function act(fn: () => Promise<unknown>, message: string) {
    setBusy(true); setError(""); setNotice("");
    try { await fn(); await refresh(); setNotice(message); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "The action could not be completed."); }
    finally { setBusy(false); }
  }

  async function loadOlderActivity() {
    if (!session || !activityCursor || busy) return;
    setBusy(true); setError("");
    try { const page=await api<ActivityPage>(session,`/agreements/${agreementId}/activity?cursor=${encodeURIComponent(activityCursor)}`); setActivity((current)=>[...current,...page.items]); setActivityCursor(page.next_cursor); }
    catch(cause){setError(cause instanceof Error?cause.message:"Older activity could not be loaded.");}
    finally{setBusy(false);}
  }

  async function downloadReport() {
    if(!session||busy)return;
    setBusy(true);setError("");
    try{const html=await apiHTML(session,`/agreements/${agreementId}/report?download=1`);const url=URL.createObjectURL(new Blob([html],{type:"text/html"}));const link=document.createElement("a");link.href=url;link.download="promiseledger-report.html";link.click();window.setTimeout(()=>URL.revokeObjectURL(url),1000);setNotice("Printable HTML report downloaded.");}
    catch(cause){setError(cause instanceof Error?cause.message:"Report could not be downloaded.");}
    finally{setBusy(false);}
  }

  async function openReport() {
    if(!session||busy)return;
    const tab=window.open("about:blank","_blank");
    if(!tab){setError("Allow the new tab to open the printable report.");return;}
    setBusy(true);setError("");
    try{const html=await apiHTML(session,`/agreements/${agreementId}/report`);const url=URL.createObjectURL(new Blob([html],{type:"text/html"}));tab.location.href=url;window.setTimeout(()=>URL.revokeObjectURL(url),60000);setNotice("Printable report opened.");}
    catch(cause){tab.close();setError(cause instanceof Error?cause.message:"Report could not be opened.");}
    finally{setBusy(false);}
  }

  if (!session || !agreement) return <section className="dashboard-card" aria-live="polite"><p>{error || "Loading agreement activity…"}</p></section>;
  const memberId = session.user?.id;
  const canMutate = !loading && !!memberId && !!session.access_token && agreement.id === agreementId && agreement.state === "ACTIVE" && (agreement.party === "CLIENT" || agreement.party === "PROVIDER");
  const canActAsClient = canMutate && agreement.party === "CLIENT";
  const canActAsProvider = canMutate && agreement.party === "PROVIDER";
  const active = versions.find((version) => version.id === agreement.active_version_id && version.state === "ACTIVE");
  const openAmendment = versions.find((version) => version.change_type === "AMENDMENT" && (version.state === "DRAFT" || version.state === "PROPOSED"));
  const pendingAmendment = openAmendment?.state === "PROPOSED" ? openAmendment : undefined;
  const canProposeAmendment = canMutate && !!active && !openAmendment;
  const amendmentOpen = canProposeAmendment && amendmentRevision === agreement.revision;
  const eligibleToClose = canMutate && !!active && !openAmendment && obligations.every((item) =>
    (item.state === "ACCEPTED" || item.state === "SUPERSEDED") && item.payments.every((payment) =>
      payment.state === "CONFIRMED" || (payment.state === "DISPUTED" && item.payments.some((replacement) =>
        replacement.replacement_of_payment_id === payment.id && replacement.state === "CONFIRMED"))));

  return <section className="execution-workspace" aria-label="Agreement execution">
    <div className="section-heading"><div><p className="eyebrow">Execution</p><h2>Commitments and history</h2></div><a className="button" href="#agreement-activity">View activity</a></div>
    {error && <p className="notice notice-warning" role="alert">{error}</p>}
    {notice && <p className="notice" role="status">{notice}</p>}
    <section className="dashboard-card stack" aria-labelledby="obligations-title">
      <div className="section-heading"><div><h3 id="obligations-title">Obligations</h3><p className="muted">Deadlines are evaluated in UTC. Overdue flags do not change agreement terms.</p></div><span className="state-pill">{obligations.filter((item) => item.risk === "OVERDUE").length} overdue</span></div>
      {obligations.length === 0 ? <p className="muted">No obligations are attached to this agreement yet.</p> : <div className="obligation-list">{obligations.map((item) => <article className="obligation-item" key={item.id}>
        <div className="section-heading"><div><h4>{item.stable_term_key}</h4><p>{item.description}</p></div><span className={`risk-pill risk-${item.risk.toLowerCase()}`}>{item.risk === "OVERDUE" ? "Overdue" : item.state === "ACCEPTED" ? "Complete" : item.state.replaceAll("_", " ").toLowerCase()}</span></div>
        <p className="muted">Provider responsible · version {item.version_id.slice(0, 8)} · due {item.due_at ? formatUTC(item.due_at) : "no deadline"}</p>
        {item.acceptance_criteria.length > 0 && <ul>{item.acceptance_criteria.map((criterion) => <li key={criterion}>{criterion}</li>)}</ul>}
        {item.submissions.length > 0 && <div className="record-list"><h5>Submissions and reviews</h5>{item.submissions.map((submission) => <div className="record-row" key={submission.id}><div><strong>Revision {submission.revision_no}</strong><p>{submission.note || "No note provided."}</p><small>{formatUTC(submission.submitted_at)}</small>{submission.decision && <p>{submission.decision.replaceAll("_", " ")}{submission.reason ? `: ${submission.reason}` : ""}</p>}
          {submission.evidence.map((file) => <button className="text-link" type="button" key={file.id} disabled={busy} onClick={() => void act(async () => { const result = await api<{ url: string }>(session, `/evidence/${file.id}/download`); window.open(result.url, "_blank", "noopener,noreferrer"); }, "Private evidence link issued for 60 seconds.")}>Download {file.filename}</button>)}
        </div>{canActAsClient && item.state === "SUBMITTED" && submission.decision === null && !!submission.author_id && submission.author_id !== memberId && <div className="review-actions"><label htmlFor={`reason-${submission.id}`}>Revision reason (required to request changes)</label><input id={`reason-${submission.id}`} value={reason[submission.id] || ""} onChange={(event) => setReason((old) => ({ ...old, [submission.id]: event.target.value }))} /><button type="button" className="button button-primary" disabled={busy} onClick={() => void act(() => api(session, `/submissions/${submission.id}/review`, "POST", { decision: "ACCEPTED" }), "Work accepted.")}>Accept work</button><button type="button" className="button" disabled={busy || !reason[submission.id]?.trim()} onClick={() => void act(() => api(session, `/submissions/${submission.id}/review`, "POST", { decision: "REVISION_REQUESTED", reason: reason[submission.id] }), "Revision requested.")}>Request revision</button></div>}</div>)}</div>}
        {canActAsProvider && (item.state === "PENDING" || item.state === "REVISION_REQUESTED") ? <form className="stack execution-form" onSubmit={(event) => { event.preventDefault(); const formElement=event.currentTarget; void act(async () => { const form = new FormData(formElement); const file = form.get("evidence"); let evidenceIds = stagedEvidence[item.id] ? [stagedEvidence[item.id]] : []; if (!evidenceIds.length && file instanceof File && file.size) { const upload = new FormData(); upload.append("file", file); const created = await apiForm<{ id: string }>(session, `/obligations/${item.id}/evidence`, upload); evidenceIds = [created.id]; setStagedEvidence((old)=>({...old,[item.id]:created.id})); } await api(session, `/obligations/${item.id}/submissions`, "POST", { note: note[item.id] || "", evidence_ids: evidenceIds }); setStagedEvidence((old)=>{const next={...old};delete next[item.id];return next;}); formElement.reset(); }, "Submission recorded."); }}>
          <label htmlFor={`note-${item.id}`}>Submission note</label><textarea id={`note-${item.id}`} value={note[item.id] || ""} maxLength={4000} onChange={(event) => setNote((old) => ({ ...old, [item.id]: event.target.value }))} />
          <label htmlFor={`evidence-${item.id}`}>Evidence file (PDF, DOCX, JPEG, PNG or text; up to 10 MiB)</label><input id={`evidence-${item.id}`} name="evidence" type="file" accept="application/pdf,.pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,.docx,image/jpeg,.jpg,.jpeg,image/png,.png,text/plain,.txt" />
          <button className="button button-primary" disabled={busy}>{busy ? "Saving…" : "Submit work"}</button>
        </form> : null}
        {canActAsClient && item.state === "ACCEPTED" && item.amount_minor > item.confirmed_minor && <form className="inline-form execution-form" onSubmit={(event) => { event.preventDefault(); void act(() => api(session, `/obligations/${item.id}/payments`, "POST", { amount_minor: Math.round(Number(reportAmount[item.id]) * 100), currency: "INR", reference: paymentReference[item.id] || "" }), "Payment reported for provider confirmation."); }}>
          <label htmlFor={`amount-${item.id}`}>Report payment (INR)</label><input id={`amount-${item.id}`} type="number" min="0.01" step="0.01" max={Math.max(0, item.amount_minor - item.confirmed_minor) / 100} required value={reportAmount[item.id] || ""} onChange={(event) => setReportAmount((old) => ({ ...old, [item.id]: event.target.value }))} />
          <label htmlFor={`reference-${item.id}`}>Reference</label><input id={`reference-${item.id}`} maxLength={500} value={paymentReference[item.id] || ""} onChange={(event) => setPaymentReference((old) => ({ ...old, [item.id]: event.target.value }))} />
          <button className="button" disabled={busy}>Report payment</button>
        </form>}
        {item.payments.length > 0 && <div className="record-list"><h5>Payment reconciliation</h5>{item.payments.map((payment) => <div className="record-row" key={payment.id}><div><strong>{money(payment.amount_minor)} · {payment.state.toLowerCase().replaceAll("_", " ")}</strong><p>{payment.reference || "No reference"}</p></div>
          {canActAsProvider && payment.state === "REPORTED" && payment.amount_minor <= item.amount_minor - item.confirmed_minor && <div className="form-actions"><button type="button" className="button button-primary" disabled={busy} onClick={() => void act(() => api(session, `/payments/${payment.id}/confirm`, "POST", { decision: "CONFIRM" }), "Payment confirmed.")}>Confirm</button><button type="button" className="button" disabled={busy} onClick={() => void act(() => api(session, `/payments/${payment.id}/confirm`, "POST", { decision: "DISPUTE" }), "Payment disputed.")}>Dispute</button></div>}
          {canMutate && payment.state === "DISPUTED" && !item.payments.some((replacement) => replacement.replacement_of_payment_id === payment.id && replacement.state === "PENDING_CORRECTION_APPROVAL") && <div className="review-actions"><label htmlFor={`correction-${payment.id}`}>Replacement amount (INR)</label><input id={`correction-${payment.id}`} type="number" min="0.01" step="0.01" value={correctionAmount[payment.id] || ""} onChange={(event) => setCorrectionAmount((old) => ({ ...old, [payment.id]: event.target.value }))} /><button type="button" className="button" disabled={busy || !correctionAmount[payment.id]} onClick={() => void act(() => api(session, `/payments/${payment.id}/corrections`, "POST", { amount_minor: Math.round(Number(correctionAmount[payment.id]) * 100), currency: "INR", reference: payment.reference }), "Correction proposed; both parties must approve its hash.")}>Propose correction</button></div>}
          {payment.state === "PENDING_CORRECTION_APPROVAL" && <div className="stack"><p className="hash-line">Correction hash: <code>{payment.correction_request_hash}</code></p>{canMutate && payment.correction_request_hash && <button type="button" className="button" disabled={busy} onClick={() => void act(() => api(session, `/payments/${payment.id}/correction-approvals`, "POST", { content_hash: payment.correction_request_hash }), "Correction approval recorded.")}>Approve exact correction</button>}</div>}
        </div>)}</div>}
      </article>)}</div>}
    </section>

    <section className="dashboard-card stack" aria-labelledby="amendments-title"><div className="section-heading"><div><h3 id="amendments-title">Amendments</h3><p className="muted">The active terms remain in force until both parties approve the same version and hash.</p></div>{canProposeAmendment && <button className="button" type="button" disabled={busy} onClick={() => { setAmendmentTerms(active?.terms.map((term) => ({ ...term })) || []); setAmendmentRevision(amendmentOpen ? null : agreement.revision); }}>{amendmentOpen ? "Close editor" : "Propose amendment"}</button>}</div>
      {pendingAmendment && <div className="record-row"><div><strong>Version {pendingAmendment.version_no} awaiting approval</strong><p className="hash-line">SHA-256: <code>{pendingAmendment.content_hash}</code></p><p>{pendingAmendment.approvals.length} of 2 approvals</p></div>{canMutate && pendingAmendment.parent_id === active?.id && !!pendingAmendment.content_hash && !pendingAmendment.approvals.includes(memberId) && <button className="button button-primary" type="button" disabled={busy} onClick={() => void act(() => api(session, `/amendments/${pendingAmendment.id}/approve`, "POST", { content_hash: pendingAmendment.content_hash, expected_revision: agreement.revision }), "Amendment approval recorded.")}>Approve exact amendment</button>}{canMutate && pendingAmendment.author_id === memberId && <button className="button" type="button" disabled={busy} onClick={() => void act(() => api(session, `/amendments/${pendingAmendment.id}/withdraw`, "POST", {}), "Amendment withdrawn.")}>Withdraw</button>}</div>}
       {pendingAmendment && active && <section aria-label="Changes awaiting approval" className="stack">
         <h4>Changes awaiting approval</h4>
         {Array.from(new Set([...active.terms, ...pendingAmendment.terms].map((term) => term.stable_term_key))).map((key) => {
           const current = active.terms.find((term) => term.stable_term_key === key);
           const proposed = pendingAmendment.terms.find((term) => term.stable_term_key === key);
           return <div key={key} className="term-fieldset stack">
             <strong>{key}</strong>
             <div className="field-pair">
               <div><h4>Current version {active.version_no}</h4>{current ? <TermDetails term={current} /> : <p>New commitment</p>}</div>
               <div><h4>Proposed version {pendingAmendment.version_no}</h4>{proposed ? <TermDetails term={proposed} /> : <p>Removed commitment</p>}</div>
             </div>
           </div>;
         })}
       </section>}
      {amendmentOpen && <form className="stack execution-form" onSubmit={(event) => { event.preventDefault(); void act(() => api(session, `/agreements/${agreementId}/amendments`, "POST", { expected_revision: agreement.revision, terms: amendmentTerms }), "Amendment proposed. The active agreement remains unchanged until both approvals."); setAmendmentRevision(null); }}><p>Update descriptions, deadlines, or amounts. Existing work and payment history stays attached to its original terms.</p>{amendmentTerms.map((term,index)=><fieldset className="term-fieldset" key={term.stable_term_key}><legend>{term.stable_term_key}</legend><label htmlFor={`amend-description-${index}`}>Description</label><textarea id={`amend-description-${index}`} value={term.description} onChange={(event)=>setAmendmentTerms((current)=>current.map((value,i)=>i===index?{...value,description:event.target.value}:value))}/><label htmlFor={`amend-due-${index}`}>Due date (UTC)</label><input id={`amend-due-${index}`} type="datetime-local" value={term.due_at?term.due_at.slice(0,16):""} onChange={(event)=>setAmendmentTerms((current)=>current.map((value,i)=>i===index?{...value,due_at:event.target.value?new Date(`${event.target.value}Z`).toISOString():null}:value))}/><label htmlFor={`amend-amount-${index}`}>Amount (INR)</label><input id={`amend-amount-${index}`} type="number" min="0" step="0.01" value={term.amount_minor/100} onChange={(event)=>setAmendmentTerms((current)=>current.map((value,i)=>i===index?{...value,amount_minor:Math.round(Number(event.target.value)*100)}:value))}/><button className="text-link" type="button" onClick={()=>setAmendmentTerms((current)=>current.filter((_,i)=>i!==index))}>Remove commitment</button></fieldset>)}<button className="button" type="button" disabled={amendmentTerms.length>=50} onClick={()=>setAmendmentTerms((current)=>[...current,{stable_term_key:`new-${crypto.randomUUID().slice(0,8)}`,description:"",acceptance_criteria:[],due_at:null,review_days:2,payment_due_days:3,amount_minor:0}])}>Add commitment</button><button className="button button-primary" disabled={busy || amendmentTerms.length===0}>Propose these terms</button></form>}
       <section aria-label="Version history" className="stack">
         <h4>Version history</h4>
         {versions.filter((version) => version.id !== pendingAmendment?.id).map((version) => <details key={version.id}>
           <summary>Version {version.version_no} · {version.change_type.toLowerCase()} · {version.state.toLowerCase()}</summary>
           {version.content_hash && <p className="hash-line">SHA-256: <code>{version.content_hash}</code></p>}
           <p>{version.approvals.length} of 2 approvals</p>
           {version.terms.map((term) => <div className="term-fieldset" key={term.stable_term_key}><strong>{term.stable_term_key}</strong><TermDetails term={term} /></div>)}
         </details>)}
       </section>
    </section>

    <section className="dashboard-card stack" aria-labelledby="closure-title"><h3 id="closure-title">Closure</h3>{agreement.state === "COMPLETED" ? <p role="status">Both parties voted to close this agreement.</p> : <><p className="muted">{eligibleToClose ? "All obligations and payments are settled. Each party must vote to close." : "Closure is available after all obligations, disputes, payments, and amendments are settled."}</p>{canMutate && <button className="button button-primary" type="button" disabled={busy || !eligibleToClose} onClick={() => void act(() => api(session, `/agreements/${agreementId}/close`, "POST", { expected_revision: agreement.revision }), "Closure vote recorded.")}>Vote to close</button>}</>}</section>

    <section id="agreement-activity" className="dashboard-card stack" aria-labelledby="activity-title"><div className="section-heading"><div><h3 id="activity-title">Activity</h3><p className="muted">Newest events first; older history loads in pages.</p></div><div className="form-actions"><button className="button" type="button" disabled={busy} onClick={()=>void openReport()}>Open printable report</button><button className="button" type="button" disabled={busy} onClick={()=>void downloadReport()}>Download HTML report</button></div></div>{activity.length===0?<p className="muted">No activity recorded yet.</p>:<><ol className="activity-list">{activity.map((event)=><li key={event.sequence}><strong>{event.action.replaceAll("."," ")}</strong><span>{formatUTC(event.occurred_at)}</span><small>{event.resource_type}{event.resource_id?` · ${event.resource_id.slice(0,8)}`:""}</small></li>)}</ol>{activityCursor&&<button className="button" type="button" disabled={busy} onClick={()=>void loadOlderActivity()}>{busy?"Loading…":"Load older activity"}</button>}</>}</section>
  </section>;
}
