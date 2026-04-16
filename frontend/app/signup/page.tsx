import Nav from "@/components/Nav";
import SignUpForm from "@/components/SignUpForm";
import { Metadata } from "next";

export const metadata = {
    title: "Sign up - Microviva",
    description: "Sign up for Microviva to get started.",
};

export default function SignUpPage() {
    return (
      <>
        <Nav />
        <main className="min-h-[calc(100vh-64px)] flex items-center justify-center px-6 py-24">
          <div className="w-full max-w-md">
            <div
              className="p-8 rounded-2xl flex flex-col gap-6"
              style={{ border: "1px solid var(--border)", background: "#fff" }}
            >
              <div>
                <h1
                  className="text-3xl font-light mb-2"
                  style={{ letterSpacing: "-0.02em" }}
                >
                  Create your account
                </h1>
                <p className="text-sm" style={{ color: "var(--muted)" }}>
                  Get started with Microviva.
                </p>
              </div>
              <SignUpForm />  
            </div>
          </div>
        </main>
      </>
    );
  }