import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import { ExecutionPanel } from "./agreement-execution-panel";

const api = vi.fn();
let party: "CLIENT" | "PROVIDER" = "PROVIDER";
vi.mock("@/components/auth-provider", () => ({ useAuth: () => ({ session: { access_token: "synthetic", user: { id: "current-member" } } }) }));
vi.mock("@/lib/promiseledger-api", () => ({ api: (...args: unknown[]) => api(...args), apiForm: vi.fn(), apiHTML: vi.fn() }));

const obligation = {
  id: "obligation-1", agreement_id: "agreement-1", version_id: "version-1", stable_term_key: "design", description: "Deliver design", acceptance_criteria: [], due_at: null, amount_minor: 12500, state: "PENDING", risk: "ON_TRACK", responsible_party: "PROVIDER", confirmed_minor: 0, payments: [],
  submissions: [{ id: "submission-1", revision_no: 1, author_id: "provider-member", note: "First draft", submitted_at: "2026-12-02T00:00:00Z", decision: null, reason: "", evidence: [] }],
};

beforeEach(() => {
  vi.clearAllMocks();
  api.mockImplementation((_session, path) => {
    if (path === "/agreements/agreement-1") return Promise.resolve({ id: "agreement-1", title: "Synthetic", state: "ACTIVE", revision: 3, created_by: "other", party, active_version_id: "version-1" });
    if (path === "/agreements/agreement-1/obligations") return Promise.resolve([{ ...obligation, state: party === "CLIENT" ? "SUBMITTED" : "PENDING" }]);
    if (path === "/agreements/agreement-1/versions") return Promise.resolve([{ id: "version-1", version_no: 1, parent_id: null, state: "ACTIVE", author_id: "other", content_hash: "a".repeat(64), terms: [], approvals: [] }]);
    if (path === "/agreements/agreement-1/activity") return Promise.resolve({ items: [{ sequence: 1, actor_id: "other", action: "submission.created", resource_type: "submission", resource_id: "submission-1", occurred_at: "2026-12-02T00:00:00Z" }] });
    return Promise.resolve({ id: "created" });
  });
});

it("shows submission controls to the provider and persists the submitted note", async () => {
  party = "PROVIDER";
  render(<ExecutionPanel agreementId="agreement-1" />);
  const submit = await screen.findByRole("button", { name: "Submit work" });
  fireEvent.change(screen.getByLabelText("Submission note"), { target: { value: "Ready for review" } });
  fireEvent.click(submit);
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/obligations/obligation-1/submissions", "POST", { note: "Ready for review", evidence_ids: [] }));
  expect(screen.queryByRole("button", { name: "Accept work" })).not.toBeInTheDocument();
});

it("shows review actions to the client for an awaiting submission", async () => {
  party = "CLIENT";
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Accept work" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Request revision" })).toBeDisabled();
  fireEvent.click(screen.getByRole("button", { name: "Accept work" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/submissions/submission-1/review", "POST", { decision: "ACCEPTED" }));
  expect(screen.queryByRole("button", { name: "Submit work" })).not.toBeInTheDocument();
});
