"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { csvExportHref } from "@/lib/api";

type Node = {
  id: string;
  layer: string;
  title: string;
  stack: string;
  blurb: string;
  detail: string;
  href?: { label: string; to: string };
};

const NODES: Node[] = [
  {
    id: "src",
    layer: "1 · Collect",
    title: "Airline & OTA sites",
    stack: "External",
    blurb: "Six locked sources. Public list prices only.",
    detail:
      "IndiGo, Air India, Akasa (airline-direct) and EaseMyTrip, MakeMyTrip, Cleartrip (OTAs). Same CPI cell: economy, one-way, direct, 21-day domestic / 60-day international lead. This is not a booking product.",
  },
  {
    id: "py",
    layer: "1 · Collect",
    title: "Python adapters",
    stack: "Playwright",
    blurb: "HTML stays in Python. One module per source.",
    detail:
      "adapters/collect.py opens the public page, maps the listing to CanonicalQuote JSON, and exits. Go never parses HTML. On Render (512 MB) the live browser is off so the API cannot OOM; fixture replay still returns the same schema.",
    href: { label: "Live collect", to: "/live" },
  },
  {
    id: "json",
    layer: "2 · Boundary",
    title: "Canonical JSON",
    stack: "Contract",
    blurb: "CPI price in, convenience fee aside.",
    detail:
      "all_in_cpi = base + taxes + fuel + airport. OTA convenience fee is stored separately and never enters AAPI-D. The index engine only reads this JSON. If a website blocks us, the contract does not change.",
  },
  {
    id: "go",
    layer: "3 · Store",
    title: "Go API & worker",
    stack: "Go · Render",
    blurb: "Jobs, review, compile. Docker on Render.",
    detail:
      "cmd/api serves /v1/*. cmd/worker seeds, ingests live quotes, and compiles. Officer accept/reject writes audit_log. Compile uses ACCEPTED quotes only. Hosted at iapi-api.onrender.com against Neon.",
    href: { label: "Quote review", to: "/quotes" },
  },
  {
    id: "neon",
    layer: "3 · Store",
    title: "Neon Postgres",
    stack: "Postgres",
    blurb: "Quotes, lineage, compile runs, audit.",
    detail:
      "raw_payloads keep a hash of what was collected. quotes are immutable rows. compile_runs + index_points + quote_lineage reconstruct any published print. audit_log records who accepted a fare and when a compile finished.",
  },
  {
    id: "eng",
    layer: "4 · Compile",
    title: "Index engine",
    stack: "Jevons → Laspeyres",
    blurb: "DGCA weights. Base 1 Jun 2026 = 100.",
    detail:
      "Elementary index is Jevons (geometric mean of price relatives) per city-pair. National aggregate is Laspeyres with DGCA 2025 passenger weights. Carry-forward max 7 days. Coverage below 85% is flagged, not silently filled.",
    href: { label: "Route contributions", to: "/routes" },
  },
  {
    id: "idx",
    layer: "4 · Compile",
    title: "AAPI family",
    stack: "Published series",
    blurb: "D, I, AIR, OTA, SPREAD, monthly M.",
    detail:
      "AAPI-D is domestic combined. AAPI-I is international direct. AIR vs OTA uses the same spec so the spread is fee-aware. AAPI-M is the calendar-month average of daily AAPI-D — the CPI overlay, not a replacement for CPI.",
    href: { label: "National index", to: "/" },
  },
  {
    id: "ui",
    layer: "5 · Access",
    title: "Officer dashboard",
    stack: "Next.js · Vercel",
    blurb: "Charts, quotes, sample. Rewrites /backend.",
    detail:
      "This UI. IAPI_API_ORIGIN points at the Go API. Public series on Index. Officers review quotes and recompile. Sample tab is the locked basket. Architecture is this page.",
  },
  {
    id: "csv",
    layer: "5 · Access",
    title: "CPI CSV",
    stack: "Export",
    blurb: "Ingest file for PSD. We do not write CPI.",
    detail:
      "GET /v1/exports/cpi-airfare.csv. MoSPI can overlay AAPI-M on the official airfare item. IAPI never writes into the CPI database.",
    href: { label: "Download Nov CSV", to: csvExportHref("2026-11") },
  },
];

const ORDER = NODES.map((n) => n.id);

const LAYERS: { name: string; ids: string[] }[] = [
  { name: "Collect", ids: ["src", "py"] },
  { name: "Boundary", ids: ["json"] },
  { name: "Store", ids: ["go", "neon"] },
  { name: "Compile", ids: ["eng", "idx"] },
  { name: "Access", ids: ["ui", "csv"] },
];

function DownArrow() {
  return (
    <div className="flex justify-center py-1 text-teal" aria-hidden>
      ↓
    </div>
  );
}

export function ArchitectureFlow() {
  const [active, setActive] = useState("src");
  const [playing, setPlaying] = useState(false);
  const node = NODES.find((n) => n.id === active) ?? NODES[0];
  const byId = Object.fromEntries(NODES.map((n) => [n.id, n]));

  useEffect(() => {
    if (!playing) return;
    const id = window.setInterval(() => {
      setActive((cur) => {
        const i = ORDER.indexOf(cur);
        return ORDER[(i + 1) % ORDER.length];
      });
    }, 1600);
    return () => window.clearInterval(id);
  }, [playing]);

  function select(id: string) {
    setPlaying(false);
    setActive(id);
  }

  return (
    <div className="grid gap-4 lg:grid-cols-[minmax(0,1.35fr)_minmax(18rem,0.75fr)]">
      <div>
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => setPlaying((p) => !p)}
            className="rounded bg-navy px-3 py-1.5 text-sm text-white hover:bg-navy-mid"
          >
            {playing ? "Pause flow" : "Play the path"}
          </button>
          <p className="text-sm text-muted">Click a box, or play to walk collection → index → dashboard.</p>
        </div>

        <div className="rounded-lg border border-line bg-white p-4">
          {LAYERS.map((layer, li) => (
            <div key={layer.name}>
              {li > 0 ? <DownArrow /> : null}
              <p className="mb-2 text-center text-[10px] font-semibold uppercase tracking-[0.18em] text-teal">
                {layer.name}
              </p>
              <div className={`grid gap-2 ${layer.ids.length > 1 ? "sm:grid-cols-2" : ""}`}>
                {layer.ids.map((id) => {
                  const n = byId[id];
                  if (!n) return null;
                  const on = active === id;
                  return (
                    <button
                      key={id}
                      type="button"
                      onClick={() => select(id)}
                      className={`rounded-lg border px-3 py-3 text-left transition ${
                        on ? "border-teal bg-teal/10 ring-2 ring-teal" : "border-line bg-paper hover:border-navy/40"
                      }`}
                    >
                      <span className="font-serif text-base text-navy">{n.title}</span>
                      <span className="mt-0.5 block text-xs text-muted">{n.stack}</span>
                      <span className="mt-2 block text-sm leading-5 text-slate">{n.blurb}</span>
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </div>
      </div>

      <aside className="card h-fit lg:sticky lg:top-4">
        <p className="text-[11px] font-semibold uppercase tracking-wider text-teal">{node.layer}</p>
        <h2 className="mt-1 font-serif text-xl text-navy">{node.title}</h2>
        <p className="mt-1 text-xs uppercase tracking-wide text-muted">{node.stack}</p>
        <p className="mt-3 text-sm leading-6 text-slate">{node.detail}</p>
        {node.href ? (
          <Link
            href={node.href.to}
            className="mt-4 inline-block rounded bg-navy px-3 py-1.5 text-sm text-white hover:bg-navy-mid"
          >
            {node.href.label}
          </Link>
        ) : null}
      </aside>
    </div>
  );
}
