import { useEffect, useId, useRef, useState } from "react";
import type { Session } from "@supabase/supabase-js";
import { api } from "@/lib/promiseledger-api";
import { PrivateAIWorkspace, type CloudModels } from "./private-ai-workspace";
import { ReviewSuggestion, type DraftSuggestion, type Extraction, type Preview } from "./ai-suggestion-review";
import styles from "./ai-extraction-panel.module.css";

export type { DraftSuggestion } from "./ai-suggestion-review";

const warnings: Record<string, string> = { amount_missing: "Some suggestions need a manually verified amount.", due_date_missing: "Some suggestions have no verified due date." };
const limit = 2400;

export function AIExtractionPanel({ session, agreementId, onCopy }: { session: Session; agreementId: string; onCopy?: (value: DraftSuggestion) => void }) {
  const id = useId();
  const path = `/agreements/${agreementId}/ai`;
  const [availability, setAvailability] = useState<"checking" | "available" | "unavailable">("checking");
  const [privateWorkspace, setPrivateWorkspace] = useState(false);
  const [cloudModels, setCloudModels] = useState<CloudModels>({});
  const [text, setText] = useState("");
  const [preview, setPreview] = useState<Preview | null>(null);
  const [extraction, setExtraction] = useState<Extraction | null>(null);
  const [pending, setPending] = useState<"preview" | "extract" | null>(null);
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState("");
  const lifetime = useRef<AbortController | null>(null);
  const active = useRef(false);
  const bytes = new TextEncoder().encode(text).length;

  useEffect(() => {
    const controller = new AbortController();
    lifetime.current = controller;
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    void api<{ enabled: boolean; private_workspace?: boolean; cloud_models?: CloudModels }>(session, path, "GET", undefined, undefined, controller.signal)
      .then(({ enabled, private_workspace, cloud_models }) => {
        if (!controller.signal.aborted) {
          setAvailability(enabled ? "available" : "unavailable");
          setPrivateWorkspace(private_workspace === true);
          setCloudModels(cloud_models ?? {});
        }
      })
      .catch(() => { if (!controller.signal.aborted) setAvailability("unavailable"); });
    return () => controller.abort();
  }, [path, session]);

  async function request(action: "preview" | "extract") {
    const signal = lifetime.current?.signal;
    if (!signal || signal.aborted || active.current) return;
    active.current = true;
    setPending(action);
    setError("");
    setFeedback("");
    setExtraction(null);
    try {
      if (action === "preview") {
        setPreview(null);
        const next = await api<Preview>(session, `${path}/preview`, "POST", { text }, undefined, signal);
        if (!signal.aborted) setPreview(next);
      } else if (preview) {
        setPreview(null);
        const result = await api<Extraction>(session, `${path}/runs`, "POST", { preview_id: preview.preview_id, text: preview.source.text, confirm: true }, undefined, signal);
        if (!signal.aborted) setExtraction(result);
      }
    } catch (cause) {
      if (!signal.aborted) setError(cause instanceof Error ? cause.message : "Extraction could not be completed. Continue editing manually.");
    } finally {
      active.current = false;
      if (!signal.aborted) setPending(null);
    }
  }

  if (privateWorkspace) return <PrivateAIWorkspace key={`${session.user.id}:${agreementId}`} session={session} agreementId={agreementId}
    enabled={availability === "available"} cloudModels={cloudModels} onCopy={onCopy} />;
  if (process.env.NODE_ENV !== "development" || !onCopy) return null;

  return <section className={`dashboard-card stack ${styles.panel}`} aria-labelledby={`${id}-title`}>
    <h2 id={`${id}-title`}>Extract commitments</h2>
    <p className="muted">Development only. Use synthetic text. Review each suggestion against its source before copying values into the draft.</p>
    {availability === "checking" && <p role="status">Checking local AI availability…</p>}
    {availability === "unavailable" && <p role="status">Local AI is unavailable. Continue in the draft editor below.</p>}
    {availability === "available" && <>
      <form className={styles.entry} onSubmit={(event) => { event.preventDefault(); void request("preview"); }}>
        <label htmlFor={`${id}-source`}>Synthetic TXT excerpt</label>
        <textarea id={`${id}-source`} required rows={5} aria-describedby={`${id}-limit`} aria-invalid={bytes > limit}
          value={text} disabled={pending !== null} onChange={(event) => { setText(event.target.value); setPreview(null); setExtraction(null); setError(""); setFeedback(""); }} />
        <p id={`${id}-limit`} className={bytes > limit ? styles.limitError : "muted"}>{bytes.toLocaleString()} of 2,400 UTF-8 bytes</p>
        <button type="submit" className="button" disabled={pending !== null || !text.trim() || bytes > limit}>Preview source</button>
      </form>
      {preview && <div className={styles.source}>
        <h3>Exact source preview</h3>
        <p className="muted">This text will be sent to local Ollama ({preview.model}). The preview expires in two minutes.</p>
        <pre tabIndex={0} aria-label="Exact normalized source text">{preview.source.text}</pre>
        <button type="button" className="button button-primary" onClick={() => void request("extract")}>Extract from this text</button>
      </div>}
      {pending && <p role="status">{pending === "preview" ? "Preparing the exact source preview…" : "Extracting suggestions with the local model…"}</p>}
      {error && <p className={`notice notice-warning ${styles.message}`} role="alert">{error}</p>}
      {extraction && <div className={styles.review}>
        <h3>Review suggestions</h3>
        <p role="status">{extraction.terms.length ? `${extraction.terms.length} ${extraction.terms.length === 1 ? "suggestion" : "suggestions"} to review.` : "No commitments were found. Continue editing manually."}</p>
        {extraction.warnings.map((warning) => warnings[warning] && <p className={styles.reviewNote} key={warning}>{warnings[warning]}</p>)}
        {extraction.terms.map((suggestion, index) => <ReviewSuggestion key={index} suggestion={suggestion} number={index+1} onCopy={(value) => {
          onCopy(value);
          setFeedback(`Copied selected values from suggestion ${index+1} into the draft editor. Review the draft and save it when ready.`);
        }} />)}
      </div>}
      {feedback && <p role="status" className="notice">{feedback} <a className="text-link" href="#terms-heading">Go to draft</a></p>}
    </>}
  </section>;
}
