import { useCallback, useEffect, useId, useRef, useState } from "react";
import type { Session } from "@supabase/supabase-js";
import { api, apiForm } from "@/lib/promiseledger-api";
import { ReviewSuggestion, type DraftSuggestion, type Extraction, type Preview, type SuggestionField } from "./ai-suggestion-review";
import styles from "./ai-extraction-panel.module.css";

type Document = { id: string; filename: string; media_type: string; deletion_pending?: boolean };
type DocumentText = { document: Document; pages: string[] };
type PrivateResult = Extraction & { artifact_id: string };
type Run = { id: string; artifact_id: string | null; status: string; operation: "extract" | "generate"; started_at: string; provider: Provider };
type History = { items: Run[]; next_cursor: string };
type Source = { operation: "extract"; document_id: string; page: number; start: number; end: number }
  | { operation: "generate"; text: string };
type SharedSuggestion = { artifact_id: string; model: string; terms: Partial<DraftSuggestion>[] };
type SharePreview = { projection: SharedSuggestion; projection_sha256: string };
type CloudProvider = "gemini" | "openai";
type Provider = "disabled" | "ollama" | CloudProvider;
export type CloudModels = Partial<Record<CloudProvider, string>>;
type Consent = { provider: CloudProvider; notice_version: number; self_granted: boolean; both_granted: boolean };
const providerNames = { gemini: "Google Gemini", openai: "OpenAI" };

function post<T>(session: Session, path: string, body: unknown, signal: AbortSignal) {
  return api<T>(session, path, "POST", body, undefined, signal);
}

function shownDate(date: string) {
  return `${date.slice(0, 10)} ${date.slice(11, 16)} UTC`;
}

function SharedFields({ suggestion, onCopy }: { suggestion: SharedSuggestion; onCopy?: (term: DraftSuggestion) => void }) {
  return <div className={styles.review}>
    <p className="muted">Advisory suggestion from {suggestion.model}</p>
    {suggestion.terms.map((term, index) => <fieldset className={styles.suggestion} key={index}>
      <legend>Commitment {index + 1}</legend>
      {term.description && <p className={styles.value}>{term.description}</p>}
      {term.acceptance_criteria && <ul>{term.acceptance_criteria.map((criterion) => <li className={styles.value} key={criterion}>{criterion}</li>)}</ul>}
      {term.due_at && <p>Due {shownDate(term.due_at)}</p>}
      {term.amount_minor !== undefined && term.amount_minor !== null && <p>{new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(term.amount_minor / 100)}</p>}
      {onCopy && <button type="button" className="button" onClick={() => onCopy({
        description: term.description ?? "", acceptance_criteria: term.acceptance_criteria ?? [],
        due_at: term.due_at ?? null, amount_minor: term.amount_minor ?? null,
      })}>Copy shared fields to draft</button>}
    </fieldset>)}
  </div>;
}

export function PrivateAIWorkspace({ session, agreementId, enabled, cloudModels, onCopy }: {
  session: Session; agreementId: string; enabled: boolean; cloudModels: CloudModels; onCopy?: (suggestion: DraftSuggestion) => void;
}) {
  const id = useId();
  const root = `/agreements/${agreementId}`;
  const [documents, setDocuments] = useState<Document[]>([]);
  const [file, setFile] = useState<File>();
  const [document, setDocument] = useState<DocumentText>();
  const [page, setPage] = useState(0);
  const [firstLine, setFirstLine] = useState(1);
  const [lastLine, setLastLine] = useState<number>();
  const [brief, setBrief] = useState("");
  const [sourceMode, setSourceMode] = useState<"document" | "brief">("document");
  const [provider, setProvider] = useState<Provider>();
  const [consent, setConsent] = useState<Consent>();
  const [keyEntered, setKeyEntered] = useState(false);
  const [cancellable, setCancellable] = useState(false);
  const [modelChoice, setModelChoice] = useState<{ provider: CloudProvider; model: string }>();
  const [preview, setPreview] = useState<{ data: Preview; source: Source }>();
  const [result, setResult] = useState<PrivateResult>();
  const [history, setHistory] = useState<History>({ items: [], next_cursor: "" });
  const [shared, setShared] = useState<SharedSuggestion[]>([]);
  const [fields, setFields] = useState<Record<number, SuggestionField[]>>({});
  const [sharePreview, setSharePreview] = useState<SharePreview>();
  const [download, setDownload] = useState<{ url: string; expires_at: string }>();
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [pending, setPending] = useState("");
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState("");
  const lifetime = useRef<AbortController | null>(null);
  const active = useRef<AbortController | null>(null);
  const uploadInput = useRef<HTMLInputElement>(null);
  const keyInput = useRef<HTMLInputElement>(null);
  const previewHeading = useRef<HTMLHeadingElement>(null);
  const cloudProvider = provider === "gemini" || provider === "openai" ? provider : undefined;
  const model = cloudProvider ? cloudModels[cloudProvider] : undefined;
  const selectedModel = modelChoice?.provider === cloudProvider ? modelChoice?.model : model;
  const cloudOptions = (["gemini", "openai"] as const).filter((choice) => cloudModels[choice]);
  const consentPath = `${root}/ai/consent?provider=${cloudProvider}`;
  const currentConsent = consent?.provider === cloudProvider ? consent : undefined;

  const fetchPrivate = useCallback(<T,>(path: string, signal: AbortSignal) => api<T>(session, path, "GET", undefined, undefined, signal), [session]);
  const refresh = useCallback(async (signal: AbortSignal) => {
    const [nextDocuments, nextHistory, nextShared, preference] = await Promise.all([
      fetchPrivate<Document[]>(`${root}/documents`, signal), fetchPrivate<History>(`${root}/ai/runs`, signal),
      fetchPrivate<SharedSuggestion[]>(`${root}/ai/artifacts`, signal),
      fetchPrivate<{ provider: Provider }>("/me/ai/preferences", signal),
    ]);
    if (!signal.aborted) {
      setDocuments(nextDocuments); setHistory(nextHistory); setShared(nextShared); setProvider(preference.provider);
    }
  }, [fetchPrivate, root]);

  useEffect(() => {
    const controller = new AbortController();
    lifetime.current = controller;
    void Promise.resolve().then(() => refresh(controller.signal)).catch((cause: unknown) => {
      if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Could not load the private workspace.");
    });
    return () => controller.abort();
  }, [refresh]);

  useEffect(() => {
    if (!cloudProvider || !model) return;
    const controller = new AbortController();
    void fetchPrivate<Consent>(consentPath, controller.signal).then((next) => {
      if (!controller.signal.aborted) setConsent(next);
    }).catch((cause: unknown) => {
      if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Permission status is unavailable.");
    });
    return () => controller.abort();
  }, [cloudProvider, consentPath, fetchPrivate, model]);

  useEffect(() => {
    function clearOnExit() {
      if (keyInput.current) keyInput.current.value = "";
      setKeyEntered(false);
      active.current?.abort();
      setPreview(undefined);
    }
    window.addEventListener("pagehide", clearOnExit);
    return () => window.removeEventListener("pagehide", clearOnExit);
  }, []);

  useEffect(() => {
    if (preview) previewHeading.current?.focus();
  }, [preview]);

  async function perform(label: string, operation: (signal: AbortSignal) => Promise<void>, canCancel = false) {
    const workspace = lifetime.current?.signal;
    if (!workspace || workspace.aborted || active.current) return;
    const controller = new AbortController();
    const signal = AbortSignal.any([workspace, controller.signal]);
    active.current = controller;
    setPending(label); setCancellable(canCancel); setError(""); setFeedback("");
    try { await operation(signal); }
    catch (cause) {
      if (!signal.aborted) setError(cause instanceof Error ? cause.message : "The private operation could not be completed.");
    } finally {
      active.current = null;
      if (!workspace.aborted) { setPending(""); setCancellable(false); }
    }
  }

  function clearReview() {
    setPreview(undefined); setResult(undefined); setFields({}); setSharePreview(undefined); setFeedback("");
  }

  function clearKey() {
    if (keyInput.current) keyInput.current.value = "";
    setKeyEntered(false);
    setPreview(undefined);
  }

  function changeProvider(choice: Provider) {
    if (choice === provider) return;
    clearKey();
    clearReview();
    setConsent(undefined);
    setModelChoice(undefined);
    void perform("Saving your preference…", async (signal) => {
      await api(session, "/me/ai/preferences", "PUT", { provider: choice }, undefined, signal);
      if (!signal.aborted) setProvider(choice);
    });
  }

  async function selectDocument(documentId: string, signal: AbortSignal) {
    clearReview(); setDownload(undefined); setConfirmDelete(false); setDocument(undefined);
    if (!documentId) return;
    const next = await fetchPrivate<DocumentText>(`/documents/${documentId}/text`, signal);
    if (!signal.aborted) {
      setDocument(next); setPage(0); setFirstLine(1); setLastLine(undefined);
    }
  }

  const lines = (document?.pages[page] ?? "").split("\n");
  const endLine = lastLine ?? lines.length;
  const selectedText = lines.slice(firstLine - 1, endLine).join("\n");
  const excerptStart = firstLine === 1 ? 0 : Array.from(lines.slice(0, firstLine - 1).join("\n")).length + 1;
  const selections = Object.entries(fields).filter(([, values]) => values.length > 0).map(([term, values]) => ({ term: Number(term), fields: values }));
  const currentShared = shared.some((item) => item.artifact_id === result?.artifact_id);
  const byteCount = new TextEncoder().encode(sourceMode === "brief" ? brief : selectedText).length;
  const canPreview = (enabled && provider === "ollama" || !!(model && selectedModel === model && currentConsent?.both_granted)) &&
    !pending && byteCount > 0 && byteCount <= 2400 &&
    (sourceMode === "brief" ? brief.trim() !== "" : document && firstLine >= 1 && endLine >= firstLine && endLine <= lines.length && selectedText.trim() !== "");

  return <section className={`dashboard-card stack ${styles.panel}`} aria-labelledby={`${id}-heading`}>
    <h2 id={`${id}-heading`}>Private AI workspace</h2>
    <p>Use synthetic documents. Your source and history are visible only to you. Review each suggestion before copying or sharing.</p>
    {pending && <p role="status">{pending}</p>}
    {cancellable && <button type="button" className="button" onClick={() => {
      active.current?.abort();
      setFeedback(cloudProvider ? "Stopped waiting. Processing already sent to the provider may still incur charges. Check your private history." :
        "Stopped waiting for Ollama. Check your private history.");
    }}>Cancel AI request</button>}
    {error && <p className="notice notice-warning" role="alert">{error}</p>}
    {feedback && <p className="notice" role="status">{feedback}</p>}
    <label htmlFor={`${id}-mode`}>Processing mode</label>
    <select id={`${id}-mode`} value={cloudProvider ? (model ? "cloud" : "disabled") : provider ?? "disabled"}
      disabled={!!pending || !provider} onChange={(event) => {
        const choice = event.target.value;
        if (choice === "cloud") { if (cloudOptions[0]) changeProvider(cloudOptions[0]); }
        else changeProvider(choice === "ollama" ? "ollama" : "disabled");
      }}>
      <option value="disabled">Manual editing</option>
      <option value="ollama" disabled={!enabled}>Local Ollama</option>
      {cloudOptions.length > 0 && <option value="cloud">Cloud AI with your own key</option>}
    </select>
    {provider === "disabled" && <p>Use the agreement draft editor for manual editing.</p>}
    {provider === "ollama" && <p>{enabled ? "Ollama processes your text on this machine." : "Local Ollama is unavailable. Choose manual editing."}</p>}
    {cloudProvider && !model && <p>Cloud processing is disabled. Use the agreement draft editor or select local Ollama.</p>}
    {cloudProvider && model && <div className={styles.review}>
      <h3>External processing</h3>
      <label htmlFor={`${id}-provider`}>Cloud provider</label>
      <select id={`${id}-provider`} value={cloudProvider} disabled={!!pending}
        onChange={(event) => changeProvider(event.target.value as CloudProvider)}>
        {cloudOptions.map((choice) => <option value={choice} key={choice}>{providerNames[choice]}</option>)}
      </select>
      <label htmlFor={`${id}-model`}>Supported model</label>
      <select id={`${id}-model`} value={selectedModel ?? ""} disabled={!!pending} onChange={(event) => {
        setPreview(undefined); setModelChoice({ provider: cloudProvider, model: event.target.value });
      }}><option value="">Choose a model</option><option value={model}>{model}</option></select>
      <p id={`${id}-disclosure`}>When a party confirms a request, {providerNames[cloudProvider]} receives the previewed text for extraction or drafting. The provider’s billing and data-handling policies apply. Revoking permission stops future requests. It cannot recall text already sent.</p>
      <p role="status">{currentConsent?.both_granted ? "Both parties allow this provider." :
        currentConsent?.self_granted ? "You allowed this provider. Your counterparty still needs to allow it." : "Both parties must grant permission for this provider."}</p>
      <div className={styles.actions}>
        <button type="button" className="button" aria-describedby={`${id}-disclosure`} disabled={!!pending || !currentConsent}
          onClick={() => void perform("Saving your permission…", async (signal) => {
            if (!currentConsent) return;
            setPreview(undefined);
            const next = await api<Consent>(session, consentPath, "PUT",
              { granted: !currentConsent.self_granted, notice_version: currentConsent.notice_version }, undefined, signal);
            if (!signal.aborted) setConsent(next);
          })}>{currentConsent?.self_granted ? "Revoke my permission" : `Allow ${providerNames[cloudProvider]} for this agreement`}</button>
        <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Checking permissions…", async (signal) => {
          setPreview(undefined);
          const next = await fetchPrivate<Consent>(consentPath, signal);
          if (!signal.aborted) setConsent(next);
        })}>Refresh permission status</button>
      </div>
      <label htmlFor={`${id}-key`}>{providerNames[cloudProvider]} API key</label>
      <input className={styles.cloudKey} ref={keyInput} id={`${id}-key`} type="password" autoComplete="off" spellCheck={false}
        maxLength={512} disabled={!!pending} aria-describedby={`${id}-key-help`} onChange={(event) => {
          setKeyEntered(event.target.value.length > 0);
        }} />
      <p id={`${id}-key-help`}>The key stays in this workspace until you clear it or leave. The connection check reads model information without sending document text or requesting inference.</p>
      <div className={styles.actions}>
        <button type="button" className="button" disabled={!!pending || !keyEntered} onClick={clearKey}>Clear key</button>
        <button type="button" className="button" disabled={!!pending || !keyEntered || !selectedModel}
          onClick={() => void perform("Checking the provider connection…", async (signal) => {
            await api(session, "/me/ai/connection", "POST",
              { provider: cloudProvider, model: selectedModel, api_key: keyInput.current?.value.trim() }, undefined, signal, "byok");
            if (!signal.aborted) setFeedback("The key can read model information. Inference access depends on your provider project and billing.");
          }, true)}>Check provider connection</button>
      </div>
    </div>}
    <label htmlFor={`${id}-source-kind`}>Source</label>
    <select id={`${id}-source-kind`} value={sourceMode} disabled={!!pending} onChange={(event) => {
      clearReview(); setDownload(undefined); setConfirmDelete(false); setSourceMode(event.target.value as "document" | "brief");
      setDocument(undefined); setBrief(""); setFile(undefined);
    }}><option value="document">Private document</option><option value="brief">Requirements brief</option></select>
    {sourceMode === "document" ? <div className={styles.entry}>
      <form className={styles.entry} onSubmit={(event) => {
        event.preventDefault();
        if (!file) return;
        void perform("Validating and importing your document…", async (signal) => {
          const form = new FormData(); form.append("file", file);
          const uploaded = await apiForm<Document>(session, `${root}/documents`, form, signal);
          if (signal.aborted) return;
          setFile(undefined); if (uploadInput.current) uploadInput.current.value = "";
          await selectDocument(uploaded.id, signal);
          await refresh(signal);
        });
      }}>
        <label htmlFor={`${id}-file`}>Private TXT or text PDF</label>
        <input ref={uploadInput} type="file" id={`${id}-file`} accept=".txt,.pdf,text/plain,application/pdf" disabled={!!pending} onChange={(event) => {
          clearReview(); setDownload(undefined); setDocument(undefined); setConfirmDelete(false);
          setFile(event.target.files?.[0]);
        }} />
        <button className="button" disabled={!file || !!pending}>Import document</button>
      </form>
      {documents.length > 0 && <>
        <label htmlFor={`${id}-documents`}>Your imported documents</label>
        <select id={`${id}-documents`} value={document?.document.id ?? ""} disabled={!!pending} onChange={(event) => {
          const value = event.target.value;
          void perform("Reading your document…", (signal) => selectDocument(value, signal));
        }}>
          <option value="">Choose a document</option>
          {documents.filter((item) => !item.deletion_pending).map((item) => <option key={item.id} value={item.id}>{item.filename}</option>)}
        </select>
        {documents.filter((item) => item.deletion_pending).map((item) => <div className={styles.actions} key={item.id}>
          <p className={styles.value}>{item.filename} · Deletion pending</p>
          <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Retrying document deletion…", async (signal) => {
            await api(session, `/documents/${item.id}`, "DELETE", undefined, undefined, signal);
            await refresh(signal);
          })}>Retry deletion</button>
        </div>)}
      </>}
      {document && <>
        <div className={styles.actions}>
          <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Preparing a signed download…", async (signal) => {
            const value = await fetchPrivate<{ url: string; expires_at: string }>(`/documents/${document.document.id}/download`, signal);
            if (!signal.aborted) setDownload(value);
          })}>Prepare original download</button>
          <button type="button" className="button" disabled={!!pending} onClick={() => setConfirmDelete(!confirmDelete)}>Delete import</button>
        </div>
        {download && <a className="text-link" href={download.url} referrerPolicy="no-referrer" download>Download original (60-second link)</a>}
        {confirmDelete && <div className={styles.entry}><p>This removes the source and its private results. Sources cited by a shared suggestion are retained.</p>
          <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Deleting your import…", async (signal) => {
            const documentId = document.document.id;
            await selectDocument("", signal);
            try { await api(session, `/documents/${documentId}`, "DELETE", undefined, undefined, signal); }
            finally { if (!signal.aborted) await refresh(signal).catch(() => undefined); }
          })}>Confirm deletion</button></div>}
        {document.document.media_type === "application/pdf" && <>
          <label htmlFor={`${id}-page`}>PDF page</label>
          <select id={`${id}-page`} value={page} disabled={!!pending} onChange={(event) => {
            clearReview(); setPage(Number(event.target.value)); setFirstLine(1); setLastLine(undefined);
          }}>{document.pages.map((_, index) => <option value={index} key={index}>Page {index + 1}</option>)}</select>
        </>}
        <div className={styles.source}>
          <h3>Extracted source text</h3>
          <pre tabIndex={0} aria-label="Extracted source text">{document.pages[page] || "This page has no selectable text."}</pre>
        </div>
        {lines.length > 1 && <div className={styles.actions}>
          <label>First line <input type="number" min="1" max={lines.length} value={firstLine} disabled={!!pending} onChange={(event) => {
            clearReview(); setFirstLine(Number(event.target.value));
          }} /></label>
          <label>Last line <input type="number" min={firstLine} max={lines.length} value={endLine} disabled={!!pending} onChange={(event) => {
            clearReview(); setLastLine(Number(event.target.value));
          }} /></label>
        </div>}
      </>}
    </div> : <div className={styles.entry}>
      <label htmlFor={`${id}-brief`}>Requirements brief</label>
      <textarea id={`${id}-brief`} rows={5} maxLength={2400} disabled={!!pending} value={brief} onChange={(event) => { clearReview(); setBrief(event.target.value); }} />
    </div>}
    {(document || sourceMode === "brief") && <p>{byteCount.toLocaleString()} of 2,400 UTF-8 bytes {byteCount > 2400 && "· Choose fewer lines or shorten the brief."}</p>}
    <button type="button" className="button" disabled={!canPreview} onClick={() => void perform("Preparing the exact source preview…", async (signal) => {
      clearReview();
      const source: Source = sourceMode === "brief" ? { operation: "generate", text: brief } : {
        operation: "extract", document_id: document!.document.id, page: document!.document.media_type === "application/pdf" ? page + 1 : 0,
        start: excerptStart, end: excerptStart + Array.from(selectedText).length,
      };
      const data = await post<Preview>(session, `${root}/ai/preview`, {
        ...source, ...(cloudProvider ? { provider: cloudProvider, model: selectedModel } : {}),
      }, signal);
      if (!signal.aborted) setPreview({ data, source });
    })}>{cloudProvider ? "Preview cloud AI input" : "Preview local AI input"}</button>
    {preview && <div className={styles.source}>
      <h3 ref={previewHeading} tabIndex={-1}>Exact source preview</h3>
      <p>{preview.data.provider
        ? `Send this exact excerpt to ${providerNames[preview.data.provider]} using ${preview.data.model} to ${preview.source.operation === "generate" ? "draft suggestions" : "extract commitments"}. Provider billing and data-handling policies apply.`
        : `This text will be processed on this machine by ${preview.data.model}.`}</p>
      <pre tabIndex={0} aria-label="Exact normalized source text">{preview.data.source.text}</pre>
      {preview.data.provider && !keyEntered && <p>Enter your API key to send this request.</p>}
      <button type="button" className="button button-primary" disabled={!!pending || (!!preview.data.provider && !keyEntered)}
        onClick={() => void perform(preview.data.provider ? `Processing with ${providerNames[preview.data.provider]}…` : "Processing with local Ollama…", async (signal) => {
        setPreview(undefined);
        try {
          const cloud = preview.data.provider;
          const next = await api<PrivateResult>(session, `${root}/ai/runs`, "POST", {
            ...preview.source, preview_id: preview.data.preview_id, confirm: true,
            ...(cloud ? { provider: cloud, model: preview.data.model, api_key: keyInput.current?.value.trim() } : {}),
          }, undefined, signal, cloud ? "byok" : undefined);
          if (!signal.aborted) setResult(next);
        } finally {
          if (!signal.aborted) await refresh(signal).catch(() => undefined);
        }
      }, true)}>{preview.data.provider ? `Confirm and send to ${providerNames[preview.data.provider]}` :
        preview.source.operation === "generate" ? "Generate private draft" : "Extract private suggestions"}</button>
    </div>}
    {result && <div className={styles.review}>
      <h3>Review private suggestions</h3>
      {result.terms.length === 0 && <p role="status">No commitments found. Continue editing manually.</p>}
      {result.terms.map((term, index) => <ReviewSuggestion key={`${result.artifact_id}:${index}`} suggestion={term} number={index + 1} disabled={!!pending}
        onCopy={onCopy && ((value) => { onCopy(value); setFeedback("Selected fields copied. Review and edit them before saving the agreement draft."); })}
        onSelect={currentShared ? undefined : (values) => { setFields((all) => ({ ...all, [index]: values })); setSharePreview(undefined); }} />)}
      {!currentShared && result.terms.length > 0 && <button type="button" className="button" disabled={!!pending || !selections.length} onClick={() => void perform("Preparing the sharing preview…", async (signal) => {
        const data = await post<SharePreview>(session, `/ai/artifacts/${result.artifact_id}/share`, { selections, confirm: false }, signal);
        if (!signal.aborted) setSharePreview(data);
      })}>Preview selected fields for sharing</button>}
      {sharePreview && <>
        <h3>What your counterparty will see</h3>
        <SharedFields suggestion={sharePreview.projection} />
        <button type="button" className="button button-primary" disabled={!!pending} onClick={() => void perform("Sharing selected fields…", async (signal) => {
          await post(session, `/ai/artifacts/${result.artifact_id}/share`, { selections, confirm: true, projection_sha256: sharePreview.projection_sha256 }, signal);
          if (signal.aborted) return;
          setSharePreview(undefined); setFeedback("Selected fields shared with the current agreement members.");
          await refresh(signal);
        })}>Confirm sharing</button>
      </>}
    </div>}
    <div className={styles.review}>
      <h3>Private history</h3>
      {history.items.length === 0 && <p>Confirmed runs will appear here.</p>}
      {history.items.map((run) => <div className={styles.actions} key={run.id}>
        <p>{run.operation === "generate" ? "Draft" : "Extraction"} · {shownDate(run.started_at)} · {run.status}
          {run.provider === "gemini" || run.provider === "openai" ? ` · ${providerNames[run.provider]}` : ""}</p>
        {run.artifact_id && <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Loading your private result…", async (signal) => {
          const value = await fetchPrivate<{ extraction: Extraction; artifact_id: string }>(`/ai/artifacts/${run.artifact_id}`, signal);
          if (!signal.aborted) { clearReview(); setResult({ ...value.extraction, artifact_id: value.artifact_id }); }
        })}>Review {run.operation === "generate" ? "draft" : "extraction"}</button>}
      </div>)}
      {history.next_cursor && <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Loading older runs…", async (signal) => {
        const value = await fetchPrivate<History>(`${root}/ai/runs?before=${encodeURIComponent(history.next_cursor)}`, signal);
        if (!signal.aborted) setHistory((current) => ({ items: [...current.items, ...value.items], next_cursor: value.next_cursor }));
      })}>Show older runs</button>}
    </div>
    <div className={styles.review}>
      <h3>Shared suggestions</h3>
      {shared.length === 0 && <p>Explicitly shared fields will appear here.</p>}
      {shared.map((item) => <SharedFields key={item.artifact_id} suggestion={item} onCopy={onCopy} />)}
      <button type="button" className="button" disabled={!!pending} onClick={() => void perform("Refreshing suggestions…", refresh)}>Refresh suggestions</button>
    </div>
  </section>;
}
