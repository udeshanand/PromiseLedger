import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Navigation } from "./app-navigation";
import { useAuth } from "./auth-provider";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));
vi.mock("./auth-provider", () => ({ useAuth: vi.fn() }));

describe("Navigation", () => {
  it("keeps the user on the page when sign out fails", async () => {
    const signOut = vi.fn().mockRejectedValue(new Error("network unavailable"));
    vi.mocked(useAuth).mockReturnValue({ user: { id: "user-1" }, signOut } as never);
    render(<Navigation />);

    await userEvent.setup().click(screen.getByRole("button", { name: "Sign out" }));

    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("You are still signed in. Try again."));
    expect(signOut).toHaveBeenCalledOnce();
    expect(replace).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Sign out" })).toBeEnabled();
  });
});
