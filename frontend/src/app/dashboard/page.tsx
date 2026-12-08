"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

import { useApplications } from "@/hooks/use-applications";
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

    useEffect(() => {
        const token = localStorage.getItem("clouddeploy_token");

        if (!token) {
            router.replace("/login");
            return;
        }

        setAuthenticated(true);
    }, [router]);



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