import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Session } from "@supabase/supabase-js";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api } from "@/lib/promiseledger-api";
import { AIExtractionPanel } from "./ai-extraction-panel";

vi.mock("@/lib/promiseledger-api", () => ({ api: vi.fn(), apiForm: vi.fn() }));

const cloudModels = { gemini: "gemini-fixture-model", openai: "openai-fixture-model" };
const session = (id: string) => ({ access_token: `fixture-${id}`, user: { id } }) as Session;
const a = session("first-party");
const b = session("second-party");
const source = "Deliverable: Prepare the synthetic checklist";
const dummy = "temporary-fixture-credential";
const backend = vi.mocked(api);

function mockWorkspace(initialProvider = "disabled", installed = cloudModels) {
  const settings = new Map([[a.user.id, initialProvider], [b.user.id, "openai"]]);
  const grants = new Map<string, boolean>();
  backend.mockImplementation(async (actor, path, method, body, _, signal) => {
    if (path === "/agreements/example/ai") return { enabled: true, private_workspace: true, cloud_models: installed };
    if (path === "/me/ai/preferences") {
      if (method === "PUT") settings.set(actor.user.id, (body as { provider: string }).provider);
      return { provider: settings.get(actor.user.id) };
    }
    if (path.includes("/ai/consent")) {
      const provider = path.split("=").at(-1)!;
      const key = `${actor.user.id}:${provider}`;
      if (method === "PUT") grants.set(key, (body as { granted: boolean }).granted);
      return { provider, notice_version: 1, self_granted: grants.get(key) ?? false, both_granted: grants.get(key) ?? false };
    }
    if (path.endsWith("/ai/preview")) {
      const { provider, model, text } = body as { provider: string; model: string; text: string };
      return { preview_id: "fixture", expires_at: "2026-12-12T12:00:00Z", provider, model, source: { text } };
    }
    if (path.endsWith("/ai/runs")) {
      if (method !== "POST") return { items: [], next_cursor: "" };
      return new Promise((_, reject) => signal?.addEventListener("abort", () => reject(signal.reason), { once: true }));
    }
    return [];
  });
}

describe("private AI cloud controls", () => {
  beforeEach(() => { backend.mockReset(); });

  it("keeps mode selection, permission, and preview separate from dispatch", async () => {
    mockWorkspace();
    const user = userEvent.setup();
    render(<AIExtractionPanel session={a} agreementId="example" />);
    const mode = await screen.findByLabelText("Processing mode");
    await waitFor(() => expect(mode).toBeEnabled());
    expect(mode).toHaveValue("disabled");
    await user.selectOptions(mode, "cloud");
    const key = await screen.findByLabelText("Google Gemini API key");
    expect(key).toHaveAttribute("type", "password");
    await user.type(key, dummy);
    const allow = await screen.findByRole("button", { name: "Allow Google Gemini for this agreement" });
    await waitFor(() => expect(allow).toBeEnabled());
    await user.click(allow);
    await screen.findByText("Both parties allow this provider.");
    await user.selectOptions(screen.getByLabelText("Source"), "brief");
    await user.type(screen.getByLabelText("Requirements brief"), source);
    await user.click(screen.getByRole("button", { name: "Check provider connection" }));
    await screen.findByText(/key can read model information/);
    const checks = backend.mock.calls.filter((call) => call[1] === "/me/ai/connection");
    expect(checks).toHaveLength(1);
    expect(checks[0][3]).toEqual({ provider: "gemini", model: cloudModels.gemini, api_key: dummy });
    expect(checks[0][6]).toBe("byok");
    await user.click(screen.getByRole("button", { name: "Preview cloud AI input" }));
    expect(await screen.findByLabelText("Exact normalized source text")).toHaveTextContent(source);
    expect(screen.getByRole("heading", { name: "Exact source preview" })).toHaveFocus();
    expect(screen.getByText(/draft suggestions.*Provider billing/)).toHaveTextContent(cloudModels.gemini);
    expect(backend.mock.calls.find((call) => call[1].endsWith("/ai/preview"))?.[3]).not.toHaveProperty("api_key");
    expect(backend.mock.calls.some((call) => call[1].endsWith("/ai/runs") && call[2] === "POST")).toBe(false);
    await user.click(screen.getByRole("button", { name: "Confirm and send to Google Gemini" }));
    const dispatch = backend.mock.calls.find((call) => call[1].endsWith("/ai/runs") && call[2] === "POST");
    expect(dispatch?.[3]).toEqual({
      operation: "generate", text: source, provider: "gemini", model: cloudModels.gemini,
      preview_id: "fixture", confirm: true, api_key: dummy,
    });
    const cancel = screen.getByRole("button", { name: "Cancel AI request" });
    cancel.focus();
    await user.keyboard("{Enter}");
    expect(dispatch?.[5]?.aborted).toBe(true);
    await screen.findByText(/Stopped waiting/);
  });

  it("discards the credential on removal, provider change, account change, logout and page exit", async () => {
    mockWorkspace("openai");
    const user = userEvent.setup();
    const view = render(<AIExtractionPanel session={a} agreementId="example" />);
    const firstKey = await screen.findByLabelText("OpenAI API key");
    await user.type(firstKey, dummy);
    await user.click(screen.getByRole("button", { name: "Clear key" }));
    expect(firstKey).toHaveValue("");
    await user.type(firstKey, dummy);
    await user.selectOptions(screen.getByLabelText("Cloud provider"), "gemini");
    const geminiKey = await screen.findByLabelText("Google Gemini API key");
    expect(geminiKey).toHaveValue("");
    await user.type(geminiKey, dummy);
    view.rerender(<AIExtractionPanel session={b} agreementId="example" />);
    const secondKey = await screen.findByLabelText("OpenAI API key");
    expect(secondKey).toHaveValue("");
    await user.type(secondKey, dummy);
    window.dispatchEvent(new Event("pagehide"));
    expect(secondKey).toHaveValue("");
    await user.type(secondKey, dummy);
    view.rerender(<></>);
    expect(screen.queryByLabelText("OpenAI API key")).toBeNull();
    view.rerender(<AIExtractionPanel session={b} agreementId="example" />);
    expect(await screen.findByLabelText("OpenAI API key")).toHaveValue("");
    expect(backend.mock.calls.every((call) => !JSON.stringify(call[3] ?? null).includes(dummy))).toBe(true);
    expect(window.localStorage.length).toBe(0);
    expect(window.sessionStorage.length).toBe(0);
  });
});
