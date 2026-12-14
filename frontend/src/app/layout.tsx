import type { Metadata } from "next";
import { AuthProvider } from "@/components/auth-provider";
import { Navigation } from "@/components/app-navigation";
import "./globals.css";

export const metadata: Metadata = {
  title: "PromiseLedger — Shared agreements, clearer commitments",
  description: "A shared workspace to agree on terms, track commitments, and keep an auditable record.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body><AuthProvider><Navigation />{children}<footer className="site-footer">PromiseLedger is a demonstration project. It does not move money or replace professional legal advice.</footer></AuthProvider></body></html>;
}
