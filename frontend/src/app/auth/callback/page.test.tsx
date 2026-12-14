import { StrictMode } from "react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import AuthCallbackPage from "./page";

const auth = vi.hoisted(() => ({
  replace: vi.fn(), exchangeCodeForSession: vi.fn(), updateUser: vi.fn(), signOut: vi.fn(),
}));
vi.mock("next/navigation", () => ({ useRouter: () => auth }));
vi.mock("@/lib/supabase-browser-client", () => ({ getSupabaseBrowserClient: () => ({ auth }) }));

describe("authentication callback", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    window.history.replaceState(null, "", "/auth/callback");
  });

  it("exchanges a confirmation code once under StrictMode", async () => {
    auth.exchangeCodeForSession.mockResolvedValue({ data: { session: {} }, error: null });
    window.history.replaceState(null, "", "/auth/callback?code=synthetic-confirmation");
    render(<StrictMode><AuthCallbackPage /></StrictMode>);
    await waitFor(() => expect(auth.replace).toHaveBeenCalledWith("/dashboard"));
    expect(auth.exchangeCodeForSession).toHaveBeenCalledExactlyOnceWith("synthetic-confirmation");
    expect(window.location.search).toBe("");
  });

  it("allows password reset only after a verified recovery exchange", async () => {
    auth.exchangeCodeForSession.mockResolvedValue({ data: { session: {}, redirectType: "recovery" }, error: null });
    auth.updateUser.mockResolvedValue({ error: null });
    auth.signOut.mockResolvedValue({ error: null });
    window.history.replaceState(null, "", "/auth/callback?code=synthetic-recovery");
    render(<AuthCallbackPage />);
    fireEvent.change(await screen.findByLabelText("New password"), { target: { value: "synthetic-password" } });
    fireEvent.click(screen.getByRole("button", { name: "Update password" }));
    await waitFor(() => expect(auth.replace).toHaveBeenCalledWith("/login"));
    expect(auth.updateUser).toHaveBeenCalledWith({ password: "synthetic-password" });
    expect(auth.signOut).toHaveBeenCalledWith({ scope: "local" });
  });

  it("rejects an expired or invalid exchange without entering recovery", async () => {
    auth.exchangeCodeForSession.mockResolvedValue({ data: { session: null }, error: new Error("expired") });
    window.history.replaceState(null, "", "/auth/callback?code=synthetic-expired");
    render(<AuthCallbackPage />);
    expect(await screen.findByRole("status")).toBeDefined();
    await screen.findByText(/authentication link is invalid or expired/);
    expect(screen.queryByLabelText("New password")).toBeNull();
    expect(auth.replace).not.toHaveBeenCalled();
  });
});
