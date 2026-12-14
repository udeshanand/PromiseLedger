import { useState } from "react";
import styles from "./ai-extraction-panel.module.css";

export type SuggestionField = "description" | "acceptance_criteria" | "due_at" | "amount_minor";
type Citation = { field: SuggestionField; start: number; end: number; quote: string; source_id: string; source_sha256: string; page: number | null };
export type Suggestion = { description: string; acceptance_criteria: string[]; due_at: string | null; amount_minor: number | null; needs_review: boolean; citations: Citation[] };
export type Preview = { preview_id: string; source: { text: string }; model: string; expires_at: string; provider?: "gemini" | "openai" };
export type Extraction = { terms: Suggestion[]; warnings: string[] };
export type DraftSuggestion = Pick<Suggestion, SuggestionField>;

const labels: Record<SuggestionField, string> = { description: "Description", acceptance_criteria: "Acceptance criteria", due_at: "Due date (UTC)", amount_minor: "Amount (INR)" };
const fields = Object.keys(labels) as SuggestionField[];

export function ReviewSuggestion({ suggestion, number, disabled, onCopy, onSelect }: {
  suggestion: Suggestion; number: number; disabled?: boolean; onCopy?: (value: DraftSuggestion) => void;
  onSelect?: (fields: SuggestionField[]) => void;
}) {
  const [selected, setSelected] = useState<SuggestionField[]>([]);
  return <fieldset className={styles.suggestion} disabled={disabled}>
    <legend>Suggestion {number} · Review required</legend>
    {fields.map((field) => {
      const value = suggestion[field];
      const present = value !== null && (!Array.isArray(value) || value.length > 0);
      const display = field === "amount_minor" && suggestion.amount_minor !== null
        ? new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(suggestion.amount_minor / 100)
        : Array.isArray(value) ? value.join("\n") : value;
      return <div className={styles.field} key={field}>
        {present && (onCopy || onSelect) ? <label className={styles.choose}>
          <input type="checkbox" name={field} checked={selected.includes(field)} onChange={(event) => {
            const checked = event.target.checked;
            const next = checked ? [...selected, field] : selected.filter((item) => item !== field);
            setSelected(next);
            onSelect?.(next);
          }} />
          <span>Select {labels[field].toLowerCase()}</span>
        </label> : <strong>{labels[field]}</strong>}
        <p className={styles.value}>{present ? display : "Missing · enter or leave unset as appropriate"}</p>
        {suggestion.citations.filter((citation) => citation.field === field).map((citation) => <blockquote key={`${citation.start}-${citation.end}`}>
          <span>{citation.page ? `Page ${citation.page}, characters` : "Source text at characters"} {citation.start}–{citation.end}</span><p>{citation.quote}</p>
        </blockquote>)}
      </div>;
    })}
    {onCopy && <button type="button" className="button" disabled={!selected.length} onClick={() => onCopy({
      description: selected.includes("description") ? suggestion.description : "",
      acceptance_criteria: selected.includes("acceptance_criteria") ? suggestion.acceptance_criteria : [],
      due_at: selected.includes("due_at") ? suggestion.due_at : null,
      amount_minor: selected.includes("amount_minor") ? suggestion.amount_minor : null,
    })}>Copy selected values</button>}
  </fieldset>;
}
