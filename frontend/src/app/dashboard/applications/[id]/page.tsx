
"use client";

import { useApplicationServices } from "@/hooks/use-service";
import { useParams } from "next/navigation";

export default function ApplicationDetailsPage() {
  const params = useParams();
  const applicationId = params.id as string;

  const {
    data,
    isLoading,
    isError,
    error,
    refetch,
  } = useApplicationServices(applicationId);

  if (isLoading) {
    return (
      <div className="p-8">
        <p className="text-gray-500">Loading services...</p>
      </div>
    );
  }

  if (isError) {
    return (
      <div className="p-8">
        <p className="text-red-500">
          {(error as Error).message || "Failed to load services"}
        </p>

        <button
          onClick={() => refetch()}
          className="mt-4 rounded-lg bg-black px-4 py-2 text-white"
        >
          Retry
        </button>
      </div>
    );
  }

  const services = data?.services ?? [];

  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="mx-auto max-w-6xl">

        <div className="mb-8">
          <p className="text-sm text-gray-500">
            Dashboard / Applications / Details
          </p>

          <h1 className="mt-2 text-3xl font-bold text-gray-900">
            Application Services
          </h1>

          <p className="mt-2 text-sm text-gray-500">
            Application ID: {applicationId}
          </p>
        </div>

        <div className="mb-6 flex items-center justify-between">
          <div>
            <h2 className="text-xl font-semibold text-gray-900">
              Configured Services
            </h2>

            <p className="mt-1 text-sm text-gray-500">
              {data?.count ?? 0} services configured
            </p>
          </div>
        </div>

        {services.length === 0 ? (
          <div className="rounded-xl border border-dashed bg-white p-10 text-center">
            <h3 className="font-semibold text-gray-800">
              No services configured
            </h3>

            <p className="mt-2 text-sm text-gray-500">
              Add a clouddeploy.yaml file and synchronize your configuration.
            </p>
          </div>
        ) : (
          <div className="grid gap-5 md:grid-cols-2">
            {services.map((service) => (
              <div
                key={service.id}
                className="rounded-xl border bg-white p-6 shadow-sm"
              >
                <div className="mb-5 flex items-center justify-between">
                  <h3 className="text-lg font-semibold text-gray-900">
                    {service.name}
                  </h3>

                  <span className="rounded-full bg-green-100 px-3 py-1 text-xs font-medium text-green-700">
                    Configured
                  </span>
                </div>

                <div className="space-y-4 text-sm">
                  <div>
                    <p className="text-gray-500">Build Context</p>
                    <p className="mt-1 break-all font-medium text-gray-800">
                      {service.context_path}
                    </p>
                  </div>

                  <div>
                    <p className="text-gray-500">Dockerfile</p>
                    <p className="mt-1 break-all font-medium text-gray-800">
                      {service.dockerfile_path}
                    </p>
                  </div>

                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <p className="text-gray-500">Port</p>
                      <p className="mt-1 font-medium text-gray-800">
                        {service.port ?? "Not exposed"}
                      </p>
                    </div>

                    <div>
                      <p className="text-gray-500">Replicas</p>
                      <p className="mt-1 font-medium text-gray-800">
                        {service.replicas}
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}

      </div>
    </main>
  );
}
