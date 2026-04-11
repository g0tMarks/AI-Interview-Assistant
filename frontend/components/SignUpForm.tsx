//Collect user input across 5 different fields

"use client";

import { useState, FormEvent } from "react";

// #1 **Typescript Types at the top**

type Field = "name" | "email" | "school" | "password" | "confirmPassword";
// This is a union type that will only allow these exact strings 

type FormState = Record<Field, string>;
// Record<K,V> is a TypeScript utility meaning 'an objjject whose keys are type K and Values are type V'. 
// Every field name maps to a string value

// #2 **Components memory (state) - this component has 3 pieces of state**


export default function SignUpForm() {
  const [form, setForm] = useState<FormState>({
    name: "",
    email: "",
    school: "",
    password: "",
    confirmPassword: "",
  });
  // 1 useState<FormState> stores the current value of every form field. Starts empty.
  // Every keystroke updates this. FormState defines the shape this state will always have.


  const [status, setStatus] = useState<"idle" | "loading" | "success" | "error">("idle");
  // 2 The state of this component can only ever be in 1 of these four states.
  // Preventing impossible states.

  const [errors, setErrors] = useState<Partial<Record<Field, string>>>({});
  // 3 Partial <T> makes every key in T optional. 
  // So errors can be an empty obect {}, or just {email: Invalid email}

  // #3 ** Validation** This function runs before any network request. It checks all fields and returns a boolean T/F

  function validate(): boolean {
    const next: Partial<Record<Field, string>> = {};
    // Creates a new errors object from scratch each time. Only fields that fail get added to it.
    // Ensures old errors are cleard if the user fixes them.


    if (!form.name.trim()) next.name = "Name is required.";
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email.trim()))
      next.email = "Please enter a valid email address.";
    if (!form.school.trim()) next.school = "School is required.";
    if (form.password.length < 8)
      next.password = "Password must be at least 8 characters.";
    if (form.password !== form.confirmPassword)
      next.confirmPassword = "Passwords do not match.";

    setErrors(next);
    return Object.keys(next).length === 0;
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (!validate()) return;

    setStatus("loading");
    try {
      const res = await fetch("/api/signup", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name: form.name.trim(),
          email: form.email.trim(),
          school: form.school.trim(),
          password: form.password,
        }),
      });
      const data = await res.json();
      if (res.ok) {
        setStatus("success");
      } else {
        setStatus("error");
        setErrors({ email: data.error ?? "Something went wrong. Please try again." });
      }
    } catch {
      setStatus("error");
      setErrors({ email: "Network error. Please try again." });
    }
  }

  function handleChange(field: Field, value: string) {
    setForm((prev) => ({ ...prev, [field]: value }));
    if (errors[field]) setErrors((prev) => ({ ...prev, [field]: undefined }));
  }

  if (status === "success") {
    return (
      <p className="text-base font-medium" style={{ color: "var(--ink)" }}>
        Account created. Welcome to Microviva.
      </p>
    );
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4">
      <Field
        label="Full name"
        type="text"
        value={form.name}
        placeholder="Jane Smith"
        error={errors.name}
        onChange={(v) => handleChange("name", v)}
      />
      <Field
        label="Email"
        type="email"
        value={form.email}
        placeholder="jane@school.edu"
        error={errors.email}
        onChange={(v) => handleChange("email", v)}
      />
      <Field
        label="School"
        type="text"
        value={form.school}
        placeholder="Riverside High School"
        error={errors.school}
        onChange={(v) => handleChange("school", v)}
      />
      <Field
        label="Password"
        type="password"
        value={form.password}
        placeholder="Min. 8 characters"
        error={errors.password}
        onChange={(v) => handleChange("password", v)}
      />
      <Field
        label="Confirm password"
        type="password"
        value={form.confirmPassword}
        placeholder="Re-enter your password"
        error={errors.confirmPassword}
        onChange={(v) => handleChange("confirmPassword", v)}
      />

      <button
        type="submit"
        disabled={status === "loading"}
        className="w-full px-6 py-3 text-sm font-medium transition-opacity hover:opacity-80 disabled:opacity-50 mt-2"
        style={{ backgroundColor: "var(--ink)", color: "var(--bg)" }}
      >
        {status === "loading" ? "creating account…" : "create account →"}
      </button>
    </form>
  );
}

// ── Small reusable input sub-component ───────────────────────────────────────

function Field({
  label,
  type,
  value,
  placeholder,
  error,
  onChange,
}: {
  label: string;
  type: string;
  value: string;
  placeholder: string;
  error?: string;
  onChange: (v: string) => void;
}) {
  return (
    <div className="flex flex-col gap-1">
      <label className="text-xs font-medium" style={{ color: "var(--muted)" }}>
        {label}
      </label>
      <input
        type={type}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
        className="w-full px-4 py-3 text-sm bg-transparent outline-none"
        style={{
          border: `1px solid ${error ? "#c0392b" : "var(--border)"}`,
          color: "var(--ink)",
        }}
      />
      {error && (
        <p className="text-xs" style={{ color: "#c0392b" }}>
          {error}
        </p>
      )}
    </div>
  );
}
