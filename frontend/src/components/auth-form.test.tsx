import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { AuthForm } from "./auth-form";

describe("AuthForm",()=>{
  it("validates email and password before invoking auth",()=>{
    const onSubmit=vi.fn().mockResolvedValue(undefined);render(<AuthForm mode="login" onSubmit={onSubmit}/>);
    fireEvent.change(screen.getByLabelText("Email address"),{target:{value:"not-an-email"}});fireEvent.change(screen.getByLabelText("Password"),{target:{value:"short"}});fireEvent.click(screen.getByRole("button",{name:"Sign in"}));
    expect(screen.getByRole("alert")).toHaveTextContent("valid email");expect(onSubmit).not.toHaveBeenCalled();
  });

  it("normalizes email and submits credentials",async()=>{
    const user=userEvent.setup();const onSubmit=vi.fn().mockResolvedValue(undefined);render(<AuthForm mode="register" onSubmit={onSubmit}/>);
    await user.type(screen.getByLabelText("Email address")," User@Example.COM ");await user.type(screen.getByLabelText("Password"),"a-strong-password");await user.click(screen.getByRole("button",{name:"Create account"}));
    await waitFor(()=>expect(onSubmit).toHaveBeenCalledWith({email:"user@example.com",password:"a-strong-password"}));
  });
});
