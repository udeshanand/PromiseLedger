import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { Session } from "@supabase/supabase-js";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import AgreementPage from "@/app/agreements/[id]/page";

const fixture = vi.hoisted(() => ({ api: vi.fn(), session: { access_token: "fixture", user: { id: "member-a" } }, agreement: "agreement-a", router: { replace: vi.fn() }, draft: [] as unknown[] }));
vi.mock("next/navigation", () => ({ useParams: () => ({ id: fixture.agreement }), useRouter: () => fixture.router }));
vi.mock("@/components/auth-provider", () => ({ useAuth: () => ({ loading: false, session: fixture.session as Session }) }));
vi.mock("@/lib/promiseledger-api", () => ({ api: (...args: unknown[]) => fixture.api(...args), apiForm: vi.fn(), apiHTML: vi.fn() }));

const quote = '<img src="https://fixture.invalid/beacon"> Synthetic handbook';
const excerpt = `Deliverable: ${quote}`;
const result = { terms: [{ description: quote, acceptance_criteria: [], due_at: null, amount_minor: null, needs_review: true,
  citations: [{ field: "description", start: 0, end: excerpt.length, quote: excerpt }] }], warnings: ["amount_missing", "due_date_missing"] };

beforeEach(() => {
  vi.stubEnv("NODE_ENV", "development");
  fixture.session = { access_token: "fixture", user: { id: "member-a" } };
  fixture.agreement = "agreement-a";
  fixture.draft = [];
  fixture.api.mockReset().mockImplementation((_session, path: string, method) => {
    if (path.endsWith("/ai/preview")) return Promise.resolve({ preview_id: "preview-a", source: { text: excerpt }, model: "qwen2.5:3b" });
    if (path.endsWith("/ai/runs")) return Promise.resolve(result);
    if (path.endsWith("/ai")) return Promise.resolve({ enabled: true });
    if (method === "PUT") return Promise.resolve({ revision: 2 });
    if (path.endsWith("/versions")) return Promise.resolve([{ id: "draft-a", version_no: 1, change_type: "INITIAL", state: "DRAFT", terms: fixture.draft, approvals: [] }]);
    return Promise.resolve({ id: fixture.agreement, title: "Synthetic agreement", state: "DRAFT", revision: 1, party: "CLIENT", created_by: "other" });
  });
});

afterEach(() => vi.unstubAllEnvs());

async function previewText() {
  const source = await screen.findByLabelText("Synthetic TXT excerpt");
  fireEvent.change(source, { target: { value: excerpt } });
  fireEvent.click(screen.getByRole("button", { name: "Preview source" }));
  await screen.findByRole("heading", { name: "Exact source preview" });
  expect(screen.getByLabelText("Exact normalized source text").textContent).toBe(excerpt);
}

it("requires exact preview and explicit extraction, renders inert citations and copies only selected values without saving", async () => {
  const { container } = render(<AgreementPage />);
  await previewText();
  expect(fixture.api.mock.calls.filter(([, path]) => path.endsWith("/ai/runs"))).toHaveLength(0);
  fireEvent.click(screen.getByRole("button", { name: "Extract from this text" }));
  expect(await screen.findByText("Suggestion 1 · Review required")).toBeInTheDocument();
  expect(screen.getByText(excerpt, { selector: "blockquote p" })).toBeInTheDocument();
  expect(container.querySelector("img")).toBeNull();
  expect(fixture.api.mock.calls.find(([, path]) => path.endsWith("/ai/runs"))?.[3]).toEqual({ preview_id: "preview-a", confirm: true, text: excerpt });
  expect(screen.getByRole("button", { name: "Copy selected values" })).toBeDisabled();
  fireEvent.click(screen.getByRole("checkbox", { name: "Select description" }));
  fireEvent.click(screen.getByRole("button", { name: "Copy selected values" }));
  expect(screen.getByLabelText("Description", { exact: true })).toHaveValue(quote);
  expect(screen.getByRole("spinbutton", { name: "Amount (INR)" })).toHaveValue(null);
  expect(fixture.api.mock.calls.filter(([, , method]) => method === "PUT")).toHaveLength(0);
  fireEvent.change(screen.getByLabelText("Stable key"), { target: { value: "handbook" } });
  fireEvent.change(screen.getByRole("spinbutton", { name: "Amount (INR)" }), { target: { value: "12.5" } });
  fireEvent.click(screen.getByRole("button", { name: "Save draft" }));
  await screen.findByText("Draft saved.");
  expect(fixture.api.mock.calls.find(([, , method]) => method === "PUT")?.[3].terms[0]).toMatchObject({ description: quote, amount_minor: 1250 });
});

it("invalidates the preview if the text changes and keeps manual editing available on provider failure", async () => {
  const defaultApi = fixture.api.getMockImplementation()!;
  fixture.api.mockImplementation((...args) => args[1].endsWith("/ai/runs") ? Promise.reject(new Error("Local extraction timed out.")) : defaultApi(...args));
  render(<AgreementPage />);
  await previewText();
  fireEvent.change(screen.getByLabelText("Synthetic TXT excerpt"), { target: { value: "Changed" } });
  expect(screen.queryByRole("button", { name: "Extract from this text" })).toBeNull();
  await previewText();
  fireEvent.click(screen.getByRole("button", { name: "Extract from this text" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Local extraction timed out.");
  expect(screen.getByRole("button", { name: "Save draft" })).toBeEnabled();
  expect(screen.getByLabelText("Synthetic TXT excerpt")).toHaveValue(excerpt);
});

it("clears transient source on account/agreement changes and ignores an old pending result", async () => {
  const original = fixture.api.getMockImplementation()!;
  let finish!: (value: typeof result) => void;
  fixture.api.mockImplementation((...args) => args[1].endsWith("/ai/runs") ? new Promise((resolve) => { finish = resolve; }) : original(...args));
  const { rerender, unmount } = render(<AgreementPage />);
  await previewText();
  fireEvent.click(screen.getByRole("button", { name: "Extract from this text" }));
  const signal = fixture.api.mock.calls.find(([, path]) => path.endsWith("/ai/runs"))?.[5] as AbortSignal;
  fixture.session = { access_token: "fixture-b", user: { id: "member-b" } };
  fixture.agreement = "agreement-b";
  rerender(<AgreementPage />);
  expect(await screen.findByLabelText("Synthetic TXT excerpt")).toHaveValue("");
  expect(signal.aborted).toBe(true);
  await act(async () => { finish(result); });
  expect(screen.queryByText("Suggestion 1 · Review required")).toBeNull();
  unmount();
});

it("shows the unavailable state and keeps the normal manual draft available", async () => {
  const original = fixture.api.getMockImplementation()!;
  fixture.api.mockImplementation((...args) => args[1].endsWith("/ai") ? Promise.resolve({ enabled: false }) : original(...args));
  render(<AgreementPage />);
  await waitFor(() => expect(screen.getByText("Local AI is unavailable. Continue in the draft editor below.")).toBeInTheDocument());
  expect(screen.queryByLabelText("Synthetic TXT excerpt")).toBeNull();
  expect(screen.getByRole("button", { name: "Save draft" })).toBeEnabled();
});
