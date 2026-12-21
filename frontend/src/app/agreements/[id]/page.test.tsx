import { beforeEach, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import AgreementPage from "./page";
import type { Version } from "@/lib/promiseledger-api";

const api = vi.fn();
let versions: Version[];
vi.mock("next/navigation", () => ({ useParams: () => ({ id: "synthetic-agreement" }), useRouter: () => ({ replace: vi.fn() }) }));
vi.mock("@/components/auth-provider", () => ({ useAuth: () => ({ loading: false, session: { access_token: "synthetic-token", user: { id: "synthetic-member" } } }) }));
vi.mock("@/lib/promiseledger-api", () => ({ api: (...args: unknown[]) => api(...args), apiForm: vi.fn(), apiHTML: vi.fn() }));

const oldTerms = [
  { stable_term_key: "changed", description: "Old scope", acceptance_criteria: ["Old criterion"], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 10000 },
  { stable_term_key: "kept", description: "Same scope", acceptance_criteria: ["Same criterion"], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 5000 },
  { stable_term_key: "removed", description: "Removed scope", acceptance_criteria: [], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 0 },
];
const newTerms = [
  { stable_term_key: "changed", description: "Updated scope", acceptance_criteria: ["New criterion"], due_at: null, review_days: 4, payment_due_days: 3, amount_minor: 25000 },
  { stable_term_key: "kept", description: "Same scope", acceptance_criteria: ["Same criterion"], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 5000 },
  { stable_term_key: "added", description: "New scope", acceptance_criteria: ["New term"], due_at: null, review_days: 2, payment_due_days: 3, amount_minor: 7500 },
];

beforeEach(() => {
  vi.clearAllMocks();
  versions = [
    { id: "v1", version_no: 1, parent_id: null, change_type: "INITIAL", state: "REJECTED", author_id: "synthetic-member", content_hash: "a".repeat(64), canonical_schema_version: 1, terms: oldTerms, approvals: [] },
    { id: "v2", version_no: 2, parent_id: "v1", change_type: "INITIAL", state: "ACTIVE", author_id: "other-member", content_hash: "b".repeat(64), canonical_schema_version: 1, terms: newTerms, approvals: ["synthetic-member", "other-member"] },
  ];
  api.mockImplementation((_session, path) => {
    if (path === "/agreements/synthetic-agreement") return Promise.resolve({ id: "synthetic-agreement", title: "Synthetic comparison", currency: "INR", state: "ACTIVE", revision: 4, created_by: "other-member", party: "CLIENT", active_version_id: "v2" });
    if (path === "/agreements/synthetic-agreement/versions") return Promise.resolve(versions);
    if (path === "/agreements/synthetic-agreement/obligations") return Promise.resolve([]);
    if (path === "/agreements/synthetic-agreement/activity") return Promise.resolve({ items: [] });
    return Promise.resolve([]);
  });
});

it("uses amendment actions only for a proposed amendment on an active agreement", async () => {
  versions.push({ ...versions[1], id: "v3", version_no: 3, parent_id: "v2", change_type: "AMENDMENT", state: "PROPOSED", author_id: "other-member", content_hash: "c".repeat(64), approvals: [] });
  render(<AgreementPage />);
  expect(await screen.findByRole("button", { name: "Approve exact amendment" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Approve exact version" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Create revised draft" })).not.toBeInTheDocument();
});

it("shows changed fields plus added, removed, and unchanged terms from adjacent version data", async () => {
  render(<AgreementPage />);

  const comparison = within(await screen.findByRole("region", { name: "Changes from version 1" }));
  expect(comparison.getByText("changed").parentElement).toHaveTextContent("Description: Old scope → Updated scope");
  expect(comparison.getByText("changed").parentElement).toHaveTextContent("Acceptance criteria: Old criterion → New criterion");
  expect(comparison.getByText("changed").parentElement).toHaveTextContent("Amount: ₹100.00 → ₹250.00");
  expect(comparison.getByText("changed").parentElement).toHaveTextContent("Review days: 2 → 4");
  expect(comparison.getByText("kept").parentElement).toHaveTextContent("Unchanged");
  expect(comparison.getByText("added").parentElement).toHaveTextContent("Added");
  expect(comparison.getByText("removed").parentElement).toHaveTextContent("Removed");
});
