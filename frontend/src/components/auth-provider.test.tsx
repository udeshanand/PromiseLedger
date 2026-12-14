import { act, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AuthProvider, useAuth } from "./auth-provider";
import { getSupabaseBrowserClient } from "@/lib/supabase-browser-client";

vi.mock("@/lib/supabase-browser-client", () => ({ getSupabaseBrowserClient: vi.fn() }));

const session = { access_token: "test-token", user: { id: "user-1", email: "user@example.test" } };

function StateView() {
  const auth = useAuth();
  return <div><span>{auth.loading ? "loading" : auth.session?.access_token ?? "signed-out"}</span><button onClick={() => void auth.signOut()}>Sign out</button></div>;
}

describe("AuthProvider", () => {
  afterEach(() => vi.clearAllMocks());

  it("restores a session and handles sign out", async () => {
    const unsubscribe = vi.fn();
    const signOut = vi.fn().mockResolvedValue({ error: null });
    vi.mocked(getSupabaseBrowserClient).mockReturnValue({
      auth: {
        onAuthStateChange: vi.fn(() => ({ data: { subscription: { unsubscribe } } })),
        getSession: vi.fn().mockResolvedValue({ data: { session }, error: null }),
        signOut,
      },
    } as never);
    const { unmount } = render(<AuthProvider><StateView /></AuthProvider>);
    await screen.findByText("test-token");
    await act(async () => { screen.getByRole("button", { name: "Sign out" }).click(); });
    expect(signOut).toHaveBeenCalledOnce();
    await screen.findByText("signed-out");
    unmount();
    expect(unsubscribe).toHaveBeenCalledOnce();
  });

  it("keeps a newer auth event if session restoration resolves later", async () => {
    let notify: ((_event: string, nextSession: typeof session | null) => void) | undefined;
    let resolveSession: ((value: { data: { session: typeof session | null }; error: null }) => void) | undefined;
    vi.mocked(getSupabaseBrowserClient).mockReturnValue({
      auth: {
        onAuthStateChange: vi.fn((callback: typeof notify) => { notify = callback; return { data: { subscription: { unsubscribe: vi.fn() } } }; }),
        getSession: vi.fn(() => new Promise((resolve) => { resolveSession = resolve; })),
        signOut: vi.fn().mockResolvedValue({ error: null }),
      },
    } as never);
    render(<AuthProvider><StateView /></AuthProvider>);
    await waitFor(() => expect(notify).toBeDefined());
    act(() => notify?.("SIGNED_IN", session));
    await screen.findByText("test-token");
    await act(async () => { resolveSession?.({ data: { session: null }, error: null }); });
    expect(screen.getByText("test-token")).toBeInTheDocument();
  });
});
