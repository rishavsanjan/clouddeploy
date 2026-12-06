export default function Home() {
  return (
    <main className="min-h-screen bg-slate-950 text-white">

      <nav className="flex items-center justify-between px-10 py-6">

        <h1 className="text-2xl font-bold">
          CloudDeploy
        </h1>

        <div className="flex gap-4">
          <button className="rounded-lg border border-slate-700 px-5 py-2">
            Login
          </button>

          <button className="rounded-lg bg-blue-600 px-5 py-2">
            Get Started
          </button>
        </div>

      </nav>

      <section className="flex min-h-[80vh] flex-col items-center justify-center px-6 text-center">

        <h2 className="max-w-3xl text-5xl font-bold leading-tight">
          Deploy and Monitor Your Applications
          <span className="text-blue-500">
            {" "}Effortlessly.
          </span>
        </h2>

        <p className="mt-6 max-w-xl text-lg text-slate-400">
          Connect your GitHub repository, deploy applications
          to Kubernetes, and monitor everything from one platform.
        </p>

        <button className="mt-8 rounded-lg bg-blue-600 px-8 py-3 font-semibold hover:bg-blue-700">
          Start Deploying
        </button>

      </section>

    </main>
  );
}