
"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

import { useCreateApplication } from "@/hooks/use-applications";
import {
  useGitHubRepositories,
  useGitHubBranches,
} from "@/hooks/use-github";

export default function NewApplicationPage() {
  const router = useRouter();

  const [name, setName] = useState("");
  const [repositoryFullName, setRepositoryFullName] = useState("");
  const [branch, setBranch] = useState("");

  const {
    data: githubData,
    isLoading: repositoriesLoading,
    isError: repositoriesError,
    error: repositoriesErrorMessage,
  } = useGitHubRepositories();

  const repositories = githubData?.repositories ?? [];

  const selectedRepository = repositories.find(
    (repo) => repo.full_name === repositoryFullName
  );

  const [owner, repoName] = repositoryFullName.split("/");

  const {
    data: branchData,
    isLoading: branchesLoading,
    isError: branchesError,
    error: branchesErrorMessage,
  } = useGitHubBranches(owner ?? "", repoName ?? "");

  const branches = branchData?.branches ?? [];

  const createMutation = useCreateApplication();

  // Select the default branch when a repository is selected.
  useEffect(() => {
    if (!selectedRepository) {
      setBranch("");
      return;
    }

    setBranch(selectedRepository.default_branch || "");
  }, [repositoryFullName, selectedRepository?.default_branch]);

  // If the default branch is unavailable, select the first available branch.
  useEffect(() => {
    if (branches.length === 0) return;

    const defaultBranchExists = branches.some(
      (item) => item.name === selectedRepository?.default_branch
    );

    if (defaultBranchExists) {
      setBranch(selectedRepository?.default_branch || "");
    } else if (!branches.some((item) => item.name === branch)) {
      setBranch(branches[0].name);
    }
  }, [branches, selectedRepository?.default_branch]);

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (!selectedRepository || !branch) {
      return;
    }

    createMutation.mutate(
      {
        name,
        repository_url: selectedRepository.html_url,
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
          Select a GitHub repository to deploy using CloudDeploy.
        </p>

        <form
          onSubmit={handleSubmit}
          className="mt-8 space-y-6 rounded-xl border border-slate-800 bg-slate-900 p-8"
        >

          {/* Application Name */}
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

          {/* Repository Selection */}
          <div>
            <label className="mb-2 block text-sm">
              GitHub Repository
            </label>

            {repositoriesLoading ? (
              <p className="text-sm text-slate-400">
                Loading repositories...
              </p>
            ) : repositoriesError ? (
              <p className="text-sm text-red-400">
                {repositoriesErrorMessage.message}
              </p>
            ) : repositories.length === 0 ? (
              <p className="text-sm text-slate-400">
                No repositories found. Connect GitHub from your dashboard first.
              </p>
            ) : (
              <select
                required
                value={repositoryFullName}
                onChange={(e) => {
                  setRepositoryFullName(e.target.value);
                  setBranch("");
                }}
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-4 py-3 outline-none focus:border-blue-500"
              >
                <option value="">
                  Select a repository
                </option>

                {repositories.map((repository) => (
                  <option
                    key={repository.id}
                    value={repository.full_name}
                  >
                    {repository.full_name}
                    {repository.private ? " (Private)" : " (Public)"}
                  </option>
                ))}
              </select>
            )}
          </div>

          {/* Selected Repository Information */}
          {selectedRepository && (
            <div className="rounded-lg border border-slate-800 bg-slate-950 p-4">
              <p className="text-sm font-medium">
                {selectedRepository.full_name}
              </p>

              <p className="mt-1 text-xs text-slate-400">
                {selectedRepository.private ? "Private repository" : "Public repository"}
              </p>

              <a
                href={selectedRepository.html_url}
                target="_blank"
                rel="noopener noreferrer"
                className="mt-2 inline-block text-sm text-blue-400 hover:text-blue-300"
              >
                View on GitHub ↗
              </a>
            </div>
          )}

          {/* Branch Selection */}
          <div>
            <label className="mb-2 block text-sm">
              Branch
            </label>

            <select
              required
              value={branch}
              onChange={(e) => setBranch(e.target.value)}
              disabled={!selectedRepository || branchesLoading || branches.length === 0}
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-4 py-3 outline-none focus:border-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
            >
              <option value="">
                {!selectedRepository
                  ? "Select a repository first"
                  : branchesLoading
                  ? "Loading branches..."
                  : "Select a branch"}
              </option>

              {branches.map((item) => (
                <option key={item.name} value={item.name}>
                  {item.name}
                </option>
              ))}
            </select>

            {branchesError && (
              <p className="mt-2 text-sm text-red-400">
                {branchesErrorMessage.message}
              </p>
            )}
          </div>

          {/* Mutation Error */}
          {createMutation.isError && (
            <p className="text-sm text-red-400">
              {createMutation.error.message}
            </p>
          )}

          {/* Submit */}
          <button
            type="submit"
            disabled={
              createMutation.isPending ||
              !name.trim() ||
              !selectedRepository ||
              !branch ||
              branchesLoading ||
              branchesError ||
              branches.length === 0
            }
            className="w-full rounded-lg bg-blue-600 py-3 font-semibold hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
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
