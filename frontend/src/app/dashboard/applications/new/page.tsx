"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

import { useCreateApplication } from "@/hooks/use-applications";
import {
  useGitHubRepositories,
  useGitHubBranches,
} from "@/hooks/use-github";

const focusRing =
  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:ring-offset-2 focus-visible:ring-offset-[#0a1020]";

const fieldClass =
  "w-full rounded-lg border border-white/10 bg-[#0a1020] px-4 py-3 text-slate-100 placeholder:text-slate-500 outline-none transition-colors hover:border-white/20 focus:border-sky-400 focus:ring-2 focus:ring-sky-400/30 disabled:cursor-not-allowed disabled:opacity-50";

const labelClass = "mb-2 block text-sm font-medium text-slate-200";

/* ------------------------------------------------------------------ */
/* Custom dropdown (UI only): same value / onChange contract as a      */
/* native <select>, with search, keyboard support and tags.            */
/* ------------------------------------------------------------------ */

type SelectOption = {
  value: string;
  label: string;
  tag?: "Private" | "Public";
};

function Select({
  id,
  value,
  onChange,
  options,
  placeholder,
  disabled = false,
  searchable = false,
  emptyText = "No matches found.",
}: {
  id: string;
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  placeholder: string;
  disabled?: boolean;
  searchable?: boolean;
  emptyText?: string;
}) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const rootRef = useRef<HTMLDivElement>(null);

  const selected = options.find((o) => o.value === value);
  const filtered = options.filter((o) =>
    o.label.toLowerCase().includes(query.trim().toLowerCase())
  );

  function openMenu() {
    if (disabled) return;
    const index = options.findIndex((o) => o.value === value);
    setActive(Math.max(index, 0));
    setOpen(true);
  }

  function closeMenu() {
    setOpen(false);
    setQuery("");
  }

  function choose(next: string) {
    onChange(next);
    closeMenu();
  }

  // Close when clicking outside.
  useEffect(() => {
    if (!open) return;

    function onPointerDown(e: MouseEvent) {
      if (!rootRef.current?.contains(e.target as Node)) closeMenu();
    }

    document.addEventListener("mousedown", onPointerDown);
    return () => document.removeEventListener("mousedown", onPointerDown);
  }, [open]);

  // Keep the highlighted option visible.
  useEffect(() => {
    if (!open) return;
    document
      .getElementById(`${id}-option-${active}`)
      ?.scrollIntoView({ block: "nearest" });
  }, [active, open, id]);

  // Close if the control becomes disabled while open.
  useEffect(() => {
    if (disabled) closeMenu();
  }, [disabled]);

  function onKeyDown(e: React.KeyboardEvent) {
    if (disabled) return;

    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) return openMenu();
      setActive((i) => Math.min(i + 1, filtered.length - 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) return openMenu();
      setActive((i) => Math.max(i - 1, 0));
    } else if (e.key === "Enter" && open) {
      e.preventDefault();
      if (filtered[active]) choose(filtered[active].value);
    } else if (e.key === "Escape" && open) {
      e.preventDefault();
      closeMenu();
    } else if (e.key === "Tab" && open) {
      closeMenu();
    }
  }

  return (
    <div ref={rootRef} className="relative" onKeyDown={onKeyDown}>
      <button
        id={id}
        type="button"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={`${id}-listbox`}
        disabled={disabled}
        onClick={() => (open ? closeMenu() : openMenu())}
        className={`${fieldClass} flex items-center justify-between gap-3 text-left ${
          open ? "border-sky-400 ring-2 ring-sky-400/30" : ""
        }`}
      >
        <span className="flex min-w-0 items-center gap-2">
          <span className={`truncate ${selected ? "" : "text-slate-500"}`}>
            {selected ? selected.label : placeholder}
          </span>
          {selected?.tag && <TagBadge tag={selected.tag} />}
        </span>

        <svg
          viewBox="0 0 20 20"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className={`h-4 w-4 shrink-0 text-slate-400 transition-transform ${
            open ? "rotate-180" : ""
          }`}
        >
          <path d="M5 8l5 5 5-5" />
        </svg>
      </button>

      {open && (
        <div className="absolute z-20 mt-2 w-full overflow-hidden rounded-xl border border-white/10 bg-[#0d1528] shadow-2xl shadow-black/50">
          {searchable && (
            <div className="border-b border-white/10 p-2">
              <input
                autoFocus
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setActive(0);
                }}
                placeholder="Search..."
                aria-label="Search options"
                className="w-full rounded-md bg-white/5 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-500 outline-none focus:ring-2 focus:ring-sky-400/40"
              />
            </div>
          )}

          <ul
            id={`${id}-listbox`}
            role="listbox"
            className="max-h-64 overflow-y-auto p-1.5"
          >
            {filtered.length === 0 && (
              <li className="px-3 py-6 text-center text-sm text-slate-500">
                {emptyText}
              </li>
            )}

            {filtered.map((option, index) => {
              const isSelected = option.value === value;

              return (
                <li
                  key={option.value}
                  id={`${id}-option-${index}`}
                  role="option"
                  aria-selected={isSelected}
                  onMouseEnter={() => setActive(index)}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => choose(option.value)}
                  className={`flex cursor-pointer items-center justify-between gap-3 rounded-lg px-3 py-2.5 text-sm ${
                    index === active ? "bg-white/[0.06]" : ""
                  } ${isSelected ? "text-sky-300" : "text-slate-200"}`}
                >
                  <span className="flex min-w-0 items-center gap-2">
                    <span className="truncate">{option.label}</span>
                    {option.tag && <TagBadge tag={option.tag} />}
                  </span>

                  {isSelected && (
                    <svg
                      viewBox="0 0 20 20"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      aria-hidden="true"
                      className="h-4 w-4 shrink-0"
                    >
                      <path d="M4 10.5l4 4 8-9" />
                    </svg>
                  )}
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </div>
  );
}

function TagBadge({ tag }: { tag: "Private" | "Public" }) {
  return (
    <span
      className={`shrink-0 rounded-full px-2 py-0.5 text-xs ${
        tag === "Private"
          ? "bg-amber-500/10 text-amber-400"
          : "bg-green-500/10 text-green-400"
      }`}
    >
      {tag}
    </span>
  );
}

/* ------------------------------------------------------------------ */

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
    <main className="min-h-screen bg-[#0a1020] px-5 py-10 text-slate-100 antialiased sm:px-8">
      <div className="mx-auto max-w-2xl">

        <Link
          href="/dashboard"
          className={`inline-block rounded text-sm text-slate-400 hover:text-white ${focusRing}`}
        >
          ← Back to Dashboard
        </Link>

        <h1 className="mt-8 text-3xl font-semibold tracking-tight">
          Create Application
        </h1>

        <p className="mt-2 text-slate-400">
          Select a GitHub repository to deploy using CloudDeploy.
        </p>

        <form
          onSubmit={handleSubmit}
          className="mt-8 space-y-6 rounded-2xl border border-white/10 bg-[#111a30] p-6 sm:p-8"
        >

          {/* Application Name */}
          <div>
            <label htmlFor="app-name" className={labelClass}>
              Application Name
            </label>

            <input
              id="app-name"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="My Ecommerce App"
              className={fieldClass}
            />
          </div>

          {/* Repository Selection */}
          <div>
            <label htmlFor="app-repository" className={labelClass}>
              GitHub Repository
            </label>

            {repositoriesLoading ? (
              <div className="flex items-center gap-3 rounded-lg border border-white/10 bg-[#0a1020] px-4 py-3 text-sm text-slate-400">
                <span className="h-4 w-4 animate-spin rounded-full border-2 border-slate-700 border-t-sky-400 motion-reduce:animate-none" />
                Loading repositories...
              </div>
            ) : repositoriesError ? (
              <p className="rounded-lg border border-red-500/30 bg-red-500/5 px-4 py-3 text-sm text-red-300">
                {repositoriesErrorMessage.message}
              </p>
            ) : repositories.length === 0 ? (
              <p className="rounded-lg border border-dashed border-white/15 px-4 py-6 text-center text-sm text-slate-400">
                No repositories found. Connect GitHub from your dashboard first.
              </p>
            ) : (
              <Select
                id="app-repository"
                value={repositoryFullName}
                onChange={(next) => {
                  setRepositoryFullName(next);
                  setBranch("");
                }}
                placeholder="Select a repository"
                searchable
                emptyText="No repositories match your search."
                options={repositories.map((repository) => ({
                  value: repository.full_name,
                  label: repository.full_name,
                  tag: repository.private ? "Private" : "Public",
                }))}
              />
            )}
          </div>

          {/* Selected Repository Information */}
          {selectedRepository && (
            <div className="flex items-center justify-between gap-4 rounded-xl border border-sky-400/25 bg-sky-400/5 p-4">
              <div className="min-w-0">
                <p className="truncate text-sm font-medium">
                  {selectedRepository.full_name}
                </p>

                <span
                  className={`mt-2 inline-block rounded-full px-2 py-0.5 text-xs ${
                    selectedRepository.private
                      ? "bg-amber-500/10 text-amber-400"
                      : "bg-green-500/10 text-green-400"
                  }`}
                >
                  {selectedRepository.private ? "Private repository" : "Public repository"}
                </span>
              </div>

              <a
                href={selectedRepository.html_url}
                target="_blank"
                rel="noopener noreferrer"
                className={`shrink-0 rounded text-sm text-sky-400 hover:text-sky-300 ${focusRing}`}
              >
                View on GitHub ↗
              </a>
            </div>
          )}

          {/* Branch Selection */}
          <div>
            <label htmlFor="app-branch" className={labelClass}>
              Branch
            </label>

            <Select
              id="app-branch"
              value={branch}
              onChange={(next) => setBranch(next)}
              disabled={!selectedRepository || branchesLoading || branches.length === 0}
              placeholder={
                !selectedRepository
                  ? "Select a repository first"
                  : branchesLoading
                  ? "Loading branches..."
                  : "Select a branch"
              }
              searchable={branches.length > 8}
              emptyText="No branches match your search."
              options={branches.map((item) => ({
                value: item.name,
                label: item.name,
              }))}
            />

            {branchesError && (
              <p className="mt-2 text-sm text-red-400">
                {branchesErrorMessage.message}
              </p>
            )}
          </div>

          {/* Mutation Error */}
          {createMutation.isError && (
            <p className="rounded-lg border border-red-500/30 bg-red-500/5 px-4 py-3 text-sm text-red-300">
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
            className={`w-full rounded-lg bg-sky-400 py-3 font-semibold text-slate-950 hover:bg-sky-300 disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:bg-sky-400 ${focusRing}`}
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