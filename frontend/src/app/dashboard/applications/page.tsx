"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

import { useCreateApplication } from "@/hooks/use-applications";

export default function NewApplicationPage() {
  const router = useRouter();

  const [name, setName] = useState("");
  const [repositoryURL, setRepositoryURL] = useState("");
  const [branch, setBranch] = useState("main");

  const createMutation = useCreateApplication();

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();

    createMutation.mutate(
      {
        name,
        repository_url: repositoryURL,
        branch,
      },
      {
        onSuccess: () => {
          router.push("/dashboard");
        },
      }
    );
  }

  return (
    <main className="min-h-screen bg-slate-950 px-6 py-10 text-white">

      <div className="mx-auto max-w-2xl">

        <Link
          href="/dashboard"
          className="text-sm text-slate-400 hover:text-white"
        >
          ← Back to Dashboard
        </Link>

        <h1 className="mt-8 text-3xl font-bold">
          Create Application
        </h1>

        <p className="mt-2 text-slate-400">
          Connect your GitHub repository to CloudDeploy.
        </p>

        <form
          onSubmit={handleSubmit}
          className="mt-8 space-y-6 rounded-xl border border-slate-800 bg-slate-900 p-8"
        >

          <div>
            <label className="mb-2 block text-sm">
              Application Name
            </label>

            <input
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="My Ecommerce App"
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-4 py-3 outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="mb-2 block text-sm">
              GitHub Repository URL
            </label>

            <input
              type="url"
              required
              value={repositoryURL}
              onChange={(e) => setRepositoryURL(e.target.value)}
              placeholder="https://github.com/username/repository"
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-4 py-3 outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="mb-2 block text-sm">
              Branch
            </label>

            <input
              required
              value={branch}
              onChange={(e) => setBranch(e.target.value)}
              placeholder="main"
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-4 py-3 outline-none focus:border-blue-500"
            />
          </div>

          {createMutation.isError && (
            <p className="text-sm text-red-400">
              {createMutation.error.message}
            </p>
          )}

          <button
            type="submit"
            disabled={createMutation.isPending}
            className="w-full rounded-lg bg-blue-600 py-3 font-semibold hover:bg-blue-700 disabled:opacity-50"
          >
            {createMutation.isPending
              ? "Creating..."
              : "Create Application"}
          </button>

        </form>

      </div>

    </main>
  );
}