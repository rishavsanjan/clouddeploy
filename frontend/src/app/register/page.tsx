"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useRegister } from "@/hooks/use-auth";

const focusRing =
  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:ring-offset-2 focus-visible:ring-offset-[#0a1020]";

const fieldClass =
  "w-full rounded-lg border border-white/10 bg-[#0a1020] px-4 py-3 text-slate-100 placeholder:text-slate-500 outline-none transition-colors hover:border-white/20 focus:border-sky-400 focus:ring-2 focus:ring-sky-400/30";

const labelClass = "mb-2 block text-sm font-medium text-slate-200";

export default function RegisterPage() {
  const router = useRouter();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const registerMutation = useRegister();

  function handleRegister(e: React.FormEvent) {
    e.preventDefault();

    registerMutation.mutate(
      {
        email,
        password,
      },
      {
        onSuccess: () => {
          router.push("/login");
        },
      }
    );
  }

  return (
    <main className="flex min-h-screen flex-col items-center justify-center bg-[#0a1020] px-5 py-10 text-slate-100 antialiased">

      <Link
        href="/"
        className={`mb-8 flex items-center gap-3 rounded-lg ${focusRing}`}
      >
        <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-sky-400 text-slate-950">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
            <path d="M12 19V5M6 11l6-6 6 6" />
          </svg>
        </span>
        <span className="text-lg font-semibold tracking-tight">CloudDeploy</span>
      </Link>

      <div className="w-full max-w-md rounded-2xl border border-white/10 bg-[#111a30] p-6 shadow-2xl shadow-black/40 sm:p-8">

        <h1 className="text-3xl font-semibold tracking-tight">
          Create Account
        </h1>

        <p className="mt-2 text-slate-400">
          Get started with CloudDeploy.
        </p>

        <form
          onSubmit={handleRegister}
          className="mt-8 space-y-5"
        >

          <div>
            <label htmlFor="register-email" className={labelClass}>
              Email
            </label>

            <input
              id="register-email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className={fieldClass}
              placeholder="developer@example.com"
            />
          </div>

          <div>
            <label htmlFor="register-password" className={labelClass}>
              Password
            </label>

            <input
              id="register-password"
              type="password"
              required
              minLength={8}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className={fieldClass}
              placeholder="Minimum 8 characters"
            />
          </div>

          {registerMutation.isError && (
            <p className="rounded-lg border border-red-500/30 bg-red-500/5 px-4 py-3 text-sm text-red-300">
              {registerMutation.error.message}
            </p>
          )}

          <button
            type="submit"
            disabled={registerMutation.isPending}
            className={`w-full rounded-lg bg-sky-400 py-3 font-semibold text-slate-950 hover:bg-sky-300 disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:bg-sky-400 ${focusRing}`}
          >
            {registerMutation.isPending
              ? "Creating account..."
              : "Create Account"}
          </button>

        </form>

        <p className="mt-6 border-t border-white/10 pt-6 text-center text-sm text-slate-400">
          Already have an account?{" "}
          <Link
            href="/login"
            className={`rounded font-medium text-sky-400 hover:text-sky-300 ${focusRing}`}
          >
            Login
          </Link>
        </p>

      </div>

    </main>
  );
}