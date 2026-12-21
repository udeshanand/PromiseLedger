import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import { ExecutionPanel } from "./agreement-execution-panel";
import type { Obligation, Payment, Submission, Version } from "@/lib/promiseledger-api";

const api = vi.fn();
let party: string | null | undefined = "PROVIDER";
let obligationState = "PENDING";
let agreementState: string;
let memberId: string | undefined;
let loading: boolean;
let submissions: Submission[] | undefined;
let payments: Payment[];
let confirmedMinor: number;
let versions: Version[];
let activeVersionId: string | null;
vi.mock("@/components/auth-provider", () => ({ useAuth: () => ({ loading, session: { access_token: "synthetic", user: { id: memberId } } }) }));
vi.mock("@/lib/promiseledger-api", () => ({ api: (...args: unknown[]) => api(...args), apiForm: vi.fn(), apiHTML: vi.fn() }));

const obligation: Obligation = {
  id: "obligation-1", agreement_id: "agreement-1", version_id: "version-1", stable_term_key: "design", description: "Deliver design", acceptance_criteria: [], due_at: null, amount_minor: 12500, state: "PENDING", risk: "ON_TRACK", responsible_party: "PROVIDER", confirmed_minor: 0, payments: [],
  submissions: [{ id: "submission-1", revision_no: 1, author_id: "provider-member", note: "First draft", submitted_at: "2026-12-02T00:00:00Z", decision: null, reason: "", evidence: [] }],
};

const activeVersion: Version = { id: "version-1", version_no: 1, parent_id: null, change_type: "INITIAL", state: "ACTIVE", author_id: "other", content_hash: "a".repeat(64), canonical_schema_version: 1, terms: [], approvals: [] };
const amendment: Version = { ...activeVersion, id: "version-2", parent_id: "version-1", version_no: 2, change_type: "AMENDMENT", state: "PROPOSED", author_id: "current-member" };
const payment: Payment = { id: "payment-1", amount_minor: 2500, currency: "INR", reference: "Synthetic payment", state: "REPORTED", replacement_of_payment_id: null, created_at: "2026-12-02T00:00:00Z", correction_request_hash: null };
const disputed = { ...payment, state: "DISPUTED" };
const replacement = { ...payment, id: "payment-2", reference: "Synthetic replacement", replacement_of_payment_id: payment.id, correction_request_hash: "c".repeat(64) };

beforeEach(() => {
  vi.clearAllMocks();
  party = "PROVIDER";
  obligationState = "PENDING";
  agreementState = "ACTIVE";
  memberId = "current-member";
  loading = false;
  submissions = undefined;
  payments = [];
  confirmedMinor = 0;
  versions = [activeVersion];
  activeVersionId = activeVersion.id;
  api.mockImplementation((_session, path) => {
    if (path === "/agreements/agreement-1") return Promise.resolve({ id: "agreement-1", title: "Synthetic", state: agreementState, revision: 3, created_by: "other", party, active_version_id: activeVersionId });
    if (path === "/agreements/agreement-1/obligations") return Promise.resolve([{ ...obligation, state: obligationState, payments, confirmed_minor: confirmedMinor, submissions: submissions ?? (obligationState === "SUBMITTED" ? obligation.submissions : []) }]);
    if (path === "/agreements/agreement-1/versions") return Promise.resolve(versions);
    if (path === "/agreements/agreement-1/activity") return Promise.resolve({ items: [{ sequence: 1, actor_id: "other", action: "submission.created", resource_type: "submission", resource_id: "submission-1", occurred_at: "2026-12-02T00:00:00Z" }] });
    return Promise.resolve({ id: "created" });
  });
});

it("shows submission controls to the provider and persists the submitted note", async () => {
  party = "PROVIDER";
  obligationState = "PENDING";
  render(<ExecutionPanel agreementId="agreement-1" />);
  const submit = await screen.findByRole("button", { name: "Submit work" });
  fireEvent.change(screen.getByLabelText("Submission note"), { target: { value: "Ready for review" } });
  fireEvent.click(submit);
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/obligations/obligation-1/submissions", "POST", { note: "Ready for review", evidence_ids: [] }));
  expect(screen.queryByRole("button", { name: "Accept work" })).not.toBeInTheDocument();
});

it("shows review actions to the client for an awaiting submission", async () => {
  party = "CLIENT";
  obligationState = "SUBMITTED";
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Accept work" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Request revision" })).toBeDisabled();
  fireEvent.click(screen.getByRole("button", { name: "Accept work" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/submissions/submission-1/review", "POST", { decision: "ACCEPTED" }));
  expect(screen.queryByRole("button", { name: "Submit work" })).not.toBeInTheDocument();
});

it("keeps pending obligations readable to the client without submission or evidence controls", async () => {
  party = "CLIENT";
  obligationState = "PENDING";
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Deliver design")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Submit work" })).not.toBeInTheDocument();
  expect(screen.queryByLabelText("Submission note")).not.toBeInTheDocument();
  expect(screen.queryByLabelText(/Evidence file/)).not.toBeInTheDocument();
});

it.each(["PENDING", "REVISION_REQUESTED"])("allows Provider submission in %s", async (state) => {
  obligationState = state;
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Submit work" })).toBeEnabled();
  expect(screen.getByLabelText(/Evidence file/)).toBeInTheDocument();
});

it.each(["SUBMITTED", "ACCEPTED", "SUPERSEDED"])("hides Provider submission in %s", async (state) => {
  obligationState = state;
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Deliver design")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Submit work" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Accept work" })).not.toBeInTheDocument();
});

it.each(["wrong state", "own submission", "decided"])("hides Client review for %s", async (scenario) => {
  party = "CLIENT";
  obligationState = scenario === "wrong state" ? "PENDING" : "SUBMITTED";
  submissions = [{ ...obligation.submissions[0], author_id: scenario === "own submission" ? memberId! : "provider-member", decision: scenario === "decided" ? "ACCEPTED" : null }];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("First draft")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Accept work" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Request revision" })).not.toBeInTheDocument();
});

it("submits a Client revision request with its reason", async () => {
  party = "CLIENT";
  obligationState = "SUBMITTED";
  render(<ExecutionPanel agreementId="agreement-1" />);
  const button = await screen.findByRole("button", { name: "Request revision" });
  fireEvent.change(screen.getByLabelText(/Revision reason/), { target: { value: "Update the design" } });
  fireEvent.click(button);
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/submissions/submission-1/review", "POST", { decision: "REVISION_REQUESTED", reason: "Update the design" }));
});

it.each(["CLIENT", "PROVIDER"])("renders eligible payment actions for %s", async (role) => {
  party = role;
  obligationState = "ACCEPTED";
  payments = [payment];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Synthetic payment")).toBeInTheDocument();
  if (role === "CLIENT") {
    expect(screen.getByRole("button", { name: "Report payment" })).toBeEnabled();
    expect(screen.queryByRole("button", { name: "Confirm" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Dispute" })).not.toBeInTheDocument();
  } else {
    expect(screen.queryByRole("button", { name: "Report payment" })).not.toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Confirm" })).toBeEnabled();
    expect(screen.getByRole("button", { name: "Dispute" })).toBeEnabled();
  }
});

it("hides payment reporting when no approved balance remains", async () => {
  party = "CLIENT";
  obligationState = "ACCEPTED";
  confirmedMinor = obligation.amount_minor;
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Deliver design")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Report payment" })).not.toBeInTheDocument();
});

it.each(["CLIENT", "PROVIDER"])("allows %s to propose and approve eligible corrections and blocks a second pending replacement", async (role) => {
  party = role;
  obligationState = "ACCEPTED";
  payments = [disputed];
  const { rerender } = render(<ExecutionPanel key="before" agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Propose correction" })).toBeInTheDocument();
  payments = [disputed, { ...replacement, state: "PENDING_CORRECTION_APPROVAL" }];
  rerender(<ExecutionPanel key="after" agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Approve exact correction" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Propose correction" })).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Vote to close" })).toBeDisabled();
});

it.each(["CLIENT", "PROVIDER"])("allows closure by %s when the disputed original has a confirmed replacement", async (role) => {
  party = role;
  obligationState = "ACCEPTED";
  payments = [disputed, { ...replacement, state: "CONFIRMED" }];
  confirmedMinor = replacement.amount_minor;
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Vote to close" })).toBeEnabled();
  expect(screen.getByText("Synthetic payment")).toBeInTheDocument();
  expect(screen.getByText("Synthetic replacement")).toBeInTheDocument();
});

it.each(["REPORTED", "DISPUTED", "PENDING_CORRECTION_APPROVAL"])("does not permit closure with %s payments", async (state) => {
  obligationState = "ACCEPTED";
  payments = [{ ...payment, state }];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Vote to close" })).toBeDisabled();
});

it("hides new amendment and closure controls while an amendment is open, and limits withdrawal to its proposer", async () => {
  obligationState = "ACCEPTED";
  versions = [activeVersion, { ...amendment, author_id: "other-member" }];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Approve exact amendment" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Propose amendment" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Withdraw" })).not.toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Vote to close" })).toBeDisabled();
});

it("allows the proposer to withdraw and prevents duplicate amendment approval", async () => {
  versions = [activeVersion, { ...amendment, approvals: [memberId!] }];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Withdraw" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Approve exact amendment" })).not.toBeInTheDocument();
});

it.each(["CLIENT", "PROVIDER"])("shows exact persisted amendment terms and approval for %s after refresh", async (role) => {
  party = role;
  const originalTerm = { stable_term_key: "DELIVERABLE-2", description: "Final delivery", acceptance_criteria: ["Review final work"], due_at: "2027-01-15T12:00:00Z", amount_minor: 1200000, review_days: 2, payment_due_days: 3 };
  const changedTerm = { ...originalTerm, due_at: "2027-01-22T12:00:00Z" };
  versions = [{ ...activeVersion, terms: [originalTerm] }, { ...amendment, terms: [changedTerm], author_id: role === "PROVIDER" ? memberId! : "provider-member", content_hash: "b".repeat(64) }];
  const { rerender } = render(<ExecutionPanel key="proposal" agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Approve exact amendment" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Propose amendment" })).not.toBeInTheDocument();
  const comparison = within(screen.getByRole("region", { name: "Changes awaiting approval" }));
  expect(comparison.getByText(/2027-01-15T12:00:00Z/)).toBeInTheDocument();
  expect(comparison.getByText(/2027-01-22T12:00:00Z/)).toBeInTheDocument();
  expect(comparison.getAllByText("Review final work")).toHaveLength(2);
  if (role === "PROVIDER") expect(screen.getByRole("button", { name: "Withdraw" })).toBeEnabled();
  else expect(screen.queryByRole("button", { name: "Withdraw" })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Approve exact amendment" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/amendments/version-2/approve", "POST", { content_hash: "b".repeat(64), expected_revision: 3 }));
  versions = [versions[0], { ...versions[1], approvals: [memberId!] }];
  rerender(<ExecutionPanel key="one-approval" agreementId="agreement-1" />);
  expect(await screen.findByText("1 of 2 approvals")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Approve exact amendment" })).not.toBeInTheDocument();
  activeVersionId = amendment.id;
  versions = [{ ...versions[0], state: "SUPERSEDED" }, { ...versions[1], state: "ACTIVE", approvals: [memberId!, "other-member"] }, { ...amendment, id: "version-3", version_no: 3, state: "WITHDRAWN", parent_id: amendment.id }];
  rerender(<ExecutionPanel key="activated" agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Propose amendment" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Approve exact amendment" })).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Propose amendment" }));
  expect(screen.getByLabelText("Due date (UTC)")).toHaveValue("2027-01-22T12:00");
  activeVersionId = "version-4";
  versions = [versions[0], { ...versions[1], state: "SUPERSEDED" }, versions[2], { ...versions[1], id: activeVersionId, version_no: 4, parent_id: amendment.id }];
  rerender(<ExecutionPanel key="later-activation" agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Propose amendment" })).toBeEnabled();
  expect(screen.queryByRole("button", { name: "Approve exact amendment" })).not.toBeInTheDocument();
  expect(screen.getByText("Version 2 · amendment · superseded")).toBeInTheDocument();
  expect(screen.getByText("Version 3 · amendment · withdrawn")).toBeInTheDocument();
});

it("requires a resolved active version for amendment and closure", async () => {
  activeVersionId = null;
  obligationState = "ACCEPTED";
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByRole("button", { name: "Vote to close" })).toBeDisabled();
  expect(screen.queryByRole("button", { name: "Propose amendment" })).not.toBeInTheDocument();
});

it.each(["unknown", "missing", "unresolved identity", "loading", "completed Client", "completed Provider"])("fails closed for %s while retaining historical reads", async (scenario) => {
  party = scenario === "unknown" ? "OTHER" : scenario === "missing" ? undefined : scenario === "completed Client" ? "CLIENT" : "PROVIDER";
  if (scenario === "unresolved identity") memberId = undefined;
  if (scenario === "loading") loading = true;
  if (scenario.startsWith("completed")) agreementState = "COMPLETED";
  obligationState = "ACCEPTED";
  payments = [{ ...payment, id: "payment-3" }, disputed, { ...replacement, state: "PENDING_CORRECTION_APPROVAL" }];
  submissions = [{ ...obligation.submissions[0], evidence: [{ id: "evidence-1", filename: "proof.txt", media_type: "text/plain", size_bytes: 10, uploaded_at: "2026-12-02T00:00:00Z" }] }];
  versions = [activeVersion, amendment];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("First draft")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Download proof.txt" })).toBeEnabled();
  expect(screen.getByRole("button", { name: "Open printable report" })).toBeEnabled();
  expect(screen.getByText("Synthetic replacement")).toBeInTheDocument();
  expect(screen.getByText(/Version 2 awaiting approval/)).toBeInTheDocument();
  for (const name of ["Submit work", "Accept work", "Request revision", "Report payment", "Confirm", "Dispute", "Propose correction", "Approve exact correction", "Propose amendment", "Approve exact amendment", "Withdraw", "Vote to close"]) {
    expect(screen.queryByRole("button", { name })).not.toBeInTheDocument();
  }
});

it.each(["PENDING", "REVISION_REQUESTED", "SUBMITTED"])("unknown role exposes no work mutation in %s", async (state) => {
  party = "OTHER";
  obligationState = state;
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Deliver design")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Submit work" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Accept work" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Request revision" })).not.toBeInTheDocument();
});

it.each(["CLIENT", "PROVIDER"])("shows settled history after completion to %s", async (role) => {
  party = role;
  agreementState = "COMPLETED";
  obligationState = "ACCEPTED";
  payments = [disputed, { ...replacement, state: "CONFIRMED" }];
  confirmedMinor = replacement.amount_minor;
  submissions = [{ ...obligation.submissions[0], decision: "ACCEPTED" }];
  render(<ExecutionPanel agreementId="agreement-1" />);
  expect(await screen.findByText("Both parties voted to close this agreement.")).toBeInTheDocument();
  expect(screen.getByText("Synthetic payment")).toBeInTheDocument();
  expect(screen.getByText("Synthetic replacement")).toBeInTheDocument();
  expect(screen.getByText("First draft")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Propose correction" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Report payment" })).not.toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Vote to close" })).not.toBeInTheDocument();
});
