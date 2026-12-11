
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
            <div className="flex min-h-screen items-center justify-center bg-slate-950 text-white">
                Loading dashboard...
            </div>
        );
    }

    if (isError) {
        return (
            <div className="flex min-h-screen flex-col items-center justify-center bg-slate-950 text-white">
                <p>{error.message}</p>

                <button
                    onClick={logout}
                    className="mt-4 rounded-lg bg-blue-600 px-5 py-2"
                >
                    Login Again
                </button>
            </div>
        );
    }

    return (
        <main className="min-h-screen bg-slate-950 text-white">

            {/* Navigation */}
            <nav className="flex items-center justify-between border-b border-slate-800 px-8 py-5">

                <h1 className="text-2xl font-bold">
                    CloudDeploy
                </h1>

                <button
                    onClick={logout}
                    className="rounded-lg border border-slate-700 px-4 py-2 hover:bg-slate-800"
                >
                    Logout
                </button>

            </nav>

            <section className="p-8">

                {/* GitHub Section */}
                <div className="mb-10 rounded-xl border border-slate-800 bg-slate-900 p-6">

                    <div className="flex flex-col justify-between gap-5 sm:flex-row sm:items-center">

                        <div>
                            <h2 className="text-2xl font-bold">
                                GitHub Integration
                            </h2>

                            <p className="mt-2 text-sm text-slate-400">
                                Connect your GitHub account to access your repositories.
                            </p>
                        </div>

                        <button
                            onClick={() => connectGitHub.mutate()}
                            disabled={connectGitHub.isPending}
                            className="rounded-lg bg-white px-5 py-3 font-medium text-black hover:bg-slate-200 disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            {connectGitHub.isPending
                                ? "Connecting..."
                                : "Connect GitHub"}
                        </button>

                    </div>

                    {connectGitHub.isError && (
                        <p className="mt-4 text-sm text-red-400">
                            {connectGitHub.error.message}
                        </p>
                    )}

                    <div className="mt-6 border-t border-slate-800 pt-5">

                        <div className="flex items-center justify-between">

                            <h3 className="font-semibold">
                                Available Repositories
                            </h3>

                            <button
                                onClick={() => refetchRepositories()}
                                disabled={repositoriesLoading}
                                className="text-sm text-blue-400 hover:text-blue-300 disabled:opacity-50"
                            >
                                Refresh
                            </button>

                        </div>

                        {repositoriesLoading && (
                            <p className="mt-4 text-sm text-slate-400">
                                Loading repositories...
                            </p>
                        )}

                        {repositoriesError && (
                            <div className="mt-4 rounded-lg border border-slate-700 p-4">

                                <p className="text-sm text-slate-400">
                                    {repositoriesErrorMessage.message}
                                </p>

                                <p className="mt-2 text-xs text-slate-500">
                                    Connect GitHub or check your installation permissions.
                                </p>

                            </div>
                        )}

                        {!repositoriesLoading && !repositoriesError && repositories.length === 0 && (
                            <p className="mt-4 text-sm text-slate-400">
                                No repositories found in your GitHub installation.
                            </p>
                        )}

                        {repositories.length > 0 && (
                            <div className="mt-5 grid gap-4 md:grid-cols-2 lg:grid-cols-3">

                                {repositories.map((repo) => (
                                    <div
                                        key={repo.id}
                                        className="rounded-lg border border-slate-800 bg-slate-950 p-4"
                                    >

                                        <div className="flex items-start justify-between gap-3">

                                            <h4 className="truncate font-semibold">
                                                {repo.name}
                                            </h4>

                                            <span className={`shrink-0 rounded-full px-2 py-1 text-xs ${
                                                repo.private
                                                    ? "bg-amber-500/10 text-amber-400"
                                                    : "bg-green-500/10 text-green-400"
                                            }`}>
                                                {repo.private ? "Private" : "Public"}
                                            </span>

                                        </div>

                                        <p className="mt-2 truncate text-xs text-slate-500">
                                            {repo.full_name}
                                        </p>

                                        <div className="mt-4 flex items-center justify-between">

                                            <span className="text-xs text-slate-400">
                                                Branch: {repo.default_branch || "Not specified"}
                                            </span>

                                            <a
                                                href={repo.html_url}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                className="text-sm text-blue-400 hover:text-blue-300"
                                            >
                                                View
                                            </a>

                                        </div>

                                    </div>
                                ))}

                            </div>
                        )}

                    </div>

                </div>

                {/* Applications Section */}
                <div className="flex items-center justify-between">

                    <div>
                        <h2 className="text-3xl font-bold">
                            Applications
                        </h2>

                        <p className="mt-2 text-slate-400">
                            Manage your applications.
                        </p>
                    </div>

                    <Link
                        href="/dashboard/applications/new"
                        className="rounded-lg bg-blue-600 px-5 py-3 hover:bg-blue-700"
                    >
                        + New Application
                    </Link>

                </div>

                {/* Application Cards */}
                <div className="mt-10 grid gap-5 md:grid-cols-2 lg:grid-cols-3">

                    {applications.map((app) => (
                        <div
                            key={app.id}
                            className="rounded-xl border border-slate-800 bg-slate-900 p-6"
                        >

                            <h3 className="text-xl font-semibold">
                                {app.name}
                            </h3>

                            <p className="mt-3 truncate text-sm text-slate-400">
                                {app.repository_url}
                            </p>

                            <div className="mt-5 text-sm text-slate-400">
                                Branch: {app.branch}
                            </div>

                            <div className="mt-2 text-sm text-slate-400">
                                Namespace: {app.namespace}
                            </div>

                        </div>
                    ))}

                    {applications.length === 0 && (
                        <div className="col-span-full rounded-xl border border-dashed border-slate-700 p-12 text-center">

                            <p className="text-slate-300">
                                No applications yet.
                            </p>

                            <p className="mt-2 text-sm text-slate-500">
                                Create your first application.
                            </p>

                        </div>
                    )}

                </div>

            </section>

        </main>
    );
}
