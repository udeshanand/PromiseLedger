import { beforeEach, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import DashboardPage from "./page";

const push = vi.fn();
const replace = vi.fn();
const api = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ push, replace }) }));
vi.mock("@/components/auth-provider", () => ({ useAuth: () => ({ loading: false, configured: true, session: { access_token: "synthetic-token", user: { id: "synthetic-user" } } }) }));
vi.mock("@/lib/promiseledger-api", () => ({ api: (...args: unknown[]) => api(...args) }));

beforeEach(() => {
  vi.clearAllMocks();
  process.env.NEXT_PUBLIC_API_URL = "http://localhost:8080";
  vi.stubGlobal("fetch", vi.fn().mockImplementation(() => Promise.resolve(new Response(JSON.stringify({ id: "synthetic-user", display_name: "" }), { status: 200 }))));
  api.mockImplementation((_session, _path, method) => method === "POST" ? Promise.resolve({ id: "synthetic-agreement" }) : Promise.resolve([]));
});

it("loads the empty state and creates a persisted agreement through the API", async () => {
  const user = userEvent.setup();
  render(<DashboardPage />);
  expect(await screen.findByText(/No agreements yet/)).toBeInTheDocument();
  await user.type(screen.getByLabelText("Agreement title"), "Synthetic project");
  await user.selectOptions(screen.getByLabelText("Your role in this agreement"), "PROVIDER");
  await user.click(screen.getByRole("button", { name: "Create draft" }));
  await waitFor(() => expect(api).toHaveBeenCalledWith(expect.anything(), "/agreements", "POST", { title: "Synthetic project", party: "PROVIDER" }));
  await waitFor(() => expect(push).toHaveBeenCalledWith("/agreements/synthetic-agreement"));
});
