const focusRing =
  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:ring-offset-2 focus-visible:ring-offset-[#0a1020]";

const pipeline = [
  { label: "Repository connected", detail: "acme/storefront · main", state: "done" },
  { label: "Image built", detail: "storefront:3f9c2a1", state: "done" },
  { label: "Deployed to Kubernetes", detail: "namespace: production", state: "done" },
  { label: "Monitoring", detail: "3 of 3 pods healthy", state: "live" },
];

const features = [
  {
    title: "Connect your repository",
    body: "Link your GitHub account and pick the repository and branch you want to ship.",
  },
  {
    title: "Deploy to Kubernetes",
    body: "Each application gets its own namespace, created and updated from your branch.",
  },
  {
    title: "Monitor from one place",
    body: "See every application and its status together instead of switching between tools.",
  },
];

export default function Home() {
  return (
    <main className="min-h-screen bg-[#0a1020] text-slate-100 antialiased">

      {/* Navigation */}
      <nav className="border-b border-white/10">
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

          <div className="flex items-center gap-2 sm:gap-3">
            <button className={`rounded-lg px-4 py-2 text-sm text-slate-300 hover:bg-white/5 hover:text-white ${focusRing}`}>
              Login
            </button>

            <button className={`rounded-lg bg-sky-400 px-4 py-2 text-sm font-semibold text-slate-950 hover:bg-sky-300 ${focusRing}`}>
              Get Started
            </button>
          </div>
        </div>
      </nav>

      {/* Hero */}
      <section className="mx-auto grid max-w-7xl items-center gap-14 px-5 py-16 sm:px-8 lg:min-h-[78vh] lg:grid-cols-[1.1fr_0.9fr] lg:py-20">

        <div>
          <h2 className="max-w-2xl text-4xl font-semibold leading-[1.1] tracking-tight sm:text-5xl lg:text-6xl">
            Deploy and Monitor Your Applications Effortlessly.
          </h2>

          <p className="mt-6 max-w-xl text-lg leading-relaxed text-slate-400">
            Connect your GitHub repository, deploy applications
            to Kubernetes, and monitor everything from one platform.
          </p>

          <div className="mt-9 flex flex-wrap items-center gap-3">
            <button className={`rounded-lg bg-sky-400 px-7 py-3 font-semibold text-slate-950 hover:bg-sky-300 ${focusRing}`}>
              Start Deploying
            </button>

            <button className={`rounded-lg border border-white/15 px-7 py-3 font-medium text-slate-200 hover:bg-white/5 ${focusRing}`}>
              Login
            </button>
          </div>
        </div>

        {/* Deployment preview */}
        <div className="relative">
          <div
            aria-hidden="true"
            className="absolute -inset-6 -z-10 rounded-[2rem] bg-sky-400/10 blur-3xl"
          />

          <div className="overflow-hidden rounded-2xl border border-white/10 bg-[#111a30] shadow-2xl shadow-black/40">
            <div className="flex items-center justify-between border-b border-white/10 px-5 py-4">
              <div className="min-w-0">
                <p className="truncate font-semibold">storefront</p>
                <p className="truncate text-sm text-slate-400">github.com/acme/storefront</p>
              </div>

              <span className="inline-flex shrink-0 items-center gap-2 rounded-full bg-green-500/10 px-3 py-1 text-xs text-green-400">
                <span className="h-1.5 w-1.5 rounded-full bg-green-400" />
                Healthy
              </span>
            </div>

            <ol className="divide-y divide-white/10">
              {pipeline.map((step) => (
                <li key={step.label} className="flex items-center gap-4 px-5 py-4">
                  <span
                    className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-full ${
                      step.state === "live"
                        ? "bg-sky-400 text-slate-950"
                        : "bg-sky-400/10 text-sky-400"
                    }`}
                  >
                    <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" className="h-3.5 w-3.5" aria-hidden="true">
                      <path d="M4 10.5l4 4 8-9" />
                    </svg>
                  </span>

                  <div className="min-w-0">
                    <p className="text-sm font-medium">{step.label}</p>
                    <p className="truncate font-mono text-xs text-slate-400">{step.detail}</p>
                  </div>
                </li>
              ))}
            </ol>
          </div>

          <p className="mt-3 text-center text-xs text-slate-500">
            Example deployment
          </p>
        </div>

      </section>

      {/* How it works */}
      <section className="border-t border-white/10">
        <div className="mx-auto grid max-w-7xl gap-10 px-5 py-16 sm:px-8 md:grid-cols-3">
          {features.map((feature) => (
            <div key={feature.title}>
              <h3 className="text-lg font-semibold">{feature.title}</h3>
              <p className="mt-2 leading-relaxed text-slate-400">{feature.body}</p>
            </div>
          ))}
        </div>
      </section>

    </main>
  );
}