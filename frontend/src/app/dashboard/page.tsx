"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

import { useApplications } from "@/hooks/use-applications";
import {
    useConnectGitHub,
    useGitHubRepositories,
} from "@/hooks/use-github";

import { useQueryClient } from "@tanstack/react-query";

const focusRing =
    "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:ring-offset-2 focus-visible:ring-offset-[#0a1020]";

export default function Dashboard() {
    const router = useRouter();
    const queryClient = useQueryClient();

    const [authenticated, setAuthenticated] = useState(false);

    const {
        data: applications = [],
        isLoading,
        isError,
        error,
    } = useApplications(authenticated);

    const connectGitHub = useConnectGitHub();

    const {
        data: githubData,
        isLoading: repositoriesLoading,
        isError: repositoriesError,
        error: repositoriesErrorMessage,
        refetch: refetchRepositories,
    } = useGitHubRepositories(authenticated);

    const repositories = githubData?.repositories ?? [];

    useEffect(() => {
        const token = localStorage.getItem("clouddeploy_token");

        if (!token) {
            router.replace("/login");
            return;
        }

        setAuthenticated(true);
    }, [router]);

    // Refresh repository information after returning from GitHub.
    useEffect(() => {
        const params = new URLSearchParams(window.location.search);

        if (params.get("github") === "connected") {
            queryClient.invalidateQueries({
                queryKey: ["github", "repositories"],
            });

            window.history.replaceState(
                {},
                "",
                "/dashboard"
            );
        }
    }, [queryClient]);

    function logout() {
        localStorage.removeItem("clouddeploy_token");
        queryClient.clear();
        router.replace("/login");
    }

    if (!authenticated || isLoading) {
        return (
            <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-[#0a1020] text-slate-300">
                <div className="h-8 w-8 animate-spin rounded-full border-2 border-slate-700 border-t-sky-400 motion-reduce:animate-none" />
                Loading dashboard...
            </div>
        );
    }

    if (isError) {
        return (
            <div className="flex min-h-screen items-center justify-center bg-[#0a1020] px-5 text-white">
                <div className="w-full max-w-sm rounded-2xl border border-red-500/30 bg-red-500/5 p-8 text-center">
                    <p className="text-red-200">{error.message}</p>

                    <button
                        onClick={logout}
                        className={`mt-6 rounded-lg bg-sky-400 px-5 py-2.5 font-medium text-slate-950 hover:bg-sky-300 ${focusRing}`}
                    >
                        Login Again
                    </button>
                </div>
            </div>
        );
    }

    return (
        <main className="min-h-screen bg-[#0a1020] text-slate-100 antialiased">

            {/* Navigation */}
            <nav className="sticky top-0 z-10 border-b border-white/10 bg-[#0a1020]/85 backdrop-blur">
                <div className="mx-auto flex max-w-7xl items-center justify-between px-5 py-4 sm:px-8">
                    <div className="flex items-center gap-3">
                        <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-sky-400 text-slate-950">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5" aria-hidden="true">
                                <path d="M12 19V5M6 11l6-6 6 6" />
                            </svg>
                        </span>
                        <h1 className="text-lg font-semibold tracking-tight">
                            CloudDeploy
                        </h1>
                    </div>

                    <button
                        onClick={logout}
                        className={`rounded-lg px-4 py-2 text-sm text-slate-400 hover:bg-white/5 hover:text-white ${focusRing}`}
                    >
                        Logout
                    </button>
                </div>
            </nav>

            <div className="mx-auto grid max-w-7xl gap-10 px-5 py-10 sm:px-8 lg:grid-cols-[minmax(0,1fr)_24rem]">

                {/* Applications Section */}
                <section>
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <div>
                            <h2 className="text-3xl font-semibold tracking-tight">
                                Applications
                            </h2>
                            <p className="mt-1 text-slate-400">
                                Manage your applications.
                            </p>
                        </div>

                        <Link
                            href="/dashboard/applications/new"
                            className={`rounded-lg bg-sky-400 px-5 py-2.5 text-sm font-semibold text-slate-950 hover:bg-sky-300 ${focusRing}`}
                        >
                            + New Application
                        </Link>
                    </div>

                    {/* Application Cards */}
                    <div className="mt-8 grid gap-4 xl:grid-cols-2">
                        {applications.map((app) => (
                            <div
                                key={app.id}
                                className="min-w-0 rounded-2xl border border-white/10 bg-[#111a30] p-5 transition-colors hover:border-sky-400/50"
                            >
                                <h3 className="truncate text-lg font-semibold">
                                    {app.name}
                                </h3>
                                <p className="mt-1 truncate text-sm text-slate-400">
                                    {app.repository_url}
                                </p>

                                <dl className="mt-5 grid grid-cols-2 gap-3 border-t border-white/10 pt-4 text-sm">
                                    <div className="min-w-0">
                                        <dt className="text-slate-500">Branch</dt>
                                        <dd className="mt-1 truncate font-mono text-slate-200">{app.branch}</dd>
                                    </div>
                                    <div className="min-w-0">
                                        <dt className="text-slate-500">Namespace</dt>
                                        <dd className="mt-1 truncate font-mono text-slate-200">{app.namespace}</dd>
                                    </div>
                                </dl>
                            </div>
                        ))}

                        {applications.length === 0 && (
                            <div className="col-span-full rounded-2xl border border-dashed border-white/15 px-6 py-16 text-center">
                                <p className="text-lg font-medium">
                                    No applications yet.
                                </p>
                                <p className="mt-2 text-sm text-slate-400">
                                    Create your first application.
                                </p>
                            </div>
                        )}
                    </div>
                </section>

                {/* GitHub Section */}
                <aside className="h-fit min-w-0 rounded-2xl border border-white/10 bg-[#111a30]">
                    <div className="p-5">
                        <h2 className="text-lg font-semibold">
                            GitHub Integration
                        </h2>
                        <p className="mt-1 text-sm text-slate-400">
                            Connect your GitHub account to access your repositories.
                        </p>

                        <button
                            onClick={() => connectGitHub.mutate()}
                            disabled={connectGitHub.isPending}
                            className={`mt-4 w-full rounded-lg bg-white px-5 py-2.5 text-sm font-semibold text-slate-950 hover:bg-slate-200 disabled:cursor-not-allowed disabled:opacity-50 ${focusRing}`}
                        >
                            {connectGitHub.isPending
                                ? "Connecting..."
                                : "Connect GitHub"}
                        </button>

                        {connectGitHub.isError && (
                            <p className="mt-3 text-sm text-red-400">
                                {connectGitHub.error.message}
                            </p>
                        )}
                    </div>

                    <div className="border-t border-white/10">
                        <div className="flex items-center justify-between px-5 py-3">
                            <h3 className="text-sm font-semibold">
                                Available Repositories
                            </h3>
                            <button
                                onClick={() => refetchRepositories()}
                                disabled={repositoriesLoading}
                                className={`rounded px-2 py-1 text-sm text-sky-400 hover:text-sky-300 disabled:opacity-50 ${focusRing}`}
                            >
                                Refresh
                            </button>
                        </div>

                        {repositoriesLoading && (
                            <p className="px-5 pb-5 text-sm text-slate-400">
                                Loading repositories...
                            </p>
                        )}

                        {repositoriesError && (
                            <div className="mx-5 mb-5 rounded-lg border border-amber-400/25 bg-amber-400/5 p-4">
                                <p className="text-sm text-amber-200">
                                    {repositoriesErrorMessage.message}
                                </p>
                                <p className="mt-2 text-xs text-slate-400">
                                    Connect GitHub or check your installation permissions.
                                </p>
                            </div>
                        )}

                        {!repositoriesLoading && !repositoriesError && repositories.length === 0 && (
                            <p className="px-5 pb-5 text-sm text-slate-400">
                                No repositories found in your GitHub installation.
                            </p>
                        )}

                        {repositories.length > 0 && (
                            <ul className="max-h-[32rem] divide-y divide-white/10 overflow-y-auto border-t border-white/10">
                                {repositories.map((repo) => (
                                    <li key={repo.id} className="px-5 py-4 hover:bg-white/[0.03]">
                                        <div className="flex items-center justify-between gap-3">
                                            <h4 className="truncate text-sm font-semibold">
                                                {repo.name}
                                            </h4>
                                            <span className={`shrink-0 rounded-full px-2 py-0.5 text-xs ${
                                                repo.private
                                                    ? "bg-amber-500/10 text-amber-400"
                                                    : "bg-green-500/10 text-green-400"
                                            }`}>
                                                {repo.private ? "Private" : "Public"}
                                            </span>
                                        </div>

                                        <p className="mt-1 truncate text-xs text-slate-500">
                                            {repo.full_name}
                                        </p>

                                        <div className="mt-2 flex items-center justify-between gap-3">
                                            <span className="truncate text-xs text-slate-400">
                                                Branch: {repo.default_branch || "Not specified"}
                                            </span>
                                            <a
                                                href={repo.html_url}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                className={`rounded text-sm text-sky-400 hover:text-sky-300 ${focusRing}`}
                                            >
                                                View
                                            </a>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </aside>

            </div>
        </main>
    );
}