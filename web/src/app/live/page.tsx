"use client";

import { useState } from "react";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { fetchLiveCollect, type LiveCollect, type LiveQuote } from "@/lib/api";

const SOURCES = [
  { code: "easemytrip", label: "EaseMyTrip (OTA)" },
  { code: "makemytrip", label: "MakeMyTrip (OTA)" },
  { code: "cleartrip", label: "Cleartrip (OTA)" },
  { code: "indigo", label: "IndiGo (airline)" },
  { code: "airindia", label: "Air India (airline)" },
  { code: "akasa", label: "Akasa (airline)" },
];

export default function LivePage() {
  const [source, setSource] = useState("easemytrip");
  const [origin, setOrigin] = useState("DEL");
  const [dest, setDest] = useState("BOM");
  const [data, setData] = useState<LiveCollect | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);
  const [loading, setLoading] = useState<"live" | "fixture" | null>(null);

  async function run(mode: "live" | "fixture", fallback = false) {
    setErr(null);
    setInfo(null);
    setLoading(mode);
    try {
      const body = await fetchLiveCollect({
        source,
        origin,
        dest,
        mode,
        fallback: mode === "live" ? true : fallback,
      });
      setData(body);
      const warns = body.warnings ?? [];
      if (warns.some((w) => w.includes("LIVE_SKIPPED"))) {
        setInfo(
          "Live browser was not started on this host (512 MB RAM cap). Showing the golden fixture for the same CanonicalQuote contract.",
        );
      } else if (warns.some((w) => w.startsWith("FALLBACK_FIXTURE"))) {
        setInfo("Live source did not return fares. Showing the golden fixture for this cell.");
      }
      if (body.error && !body.quotes?.length) {
        setErr(typeof body.error === "string" ? body.error : body.error.message || "collect failed");
      }
    } catch (e) {
      const ex = e as Error & { payload?: LiveCollect };
      setData(ex.payload ?? null);
      setErr(ex.message);
    } finally {
      setLoading(null);
    }
  }

  const live = data?.mode === "live";

  return (
    <>
      <PageTitle kicker="Prototype collector" title="Live source adapter">
        {data?.mode ? (
          <span
            className={`rounded px-2 py-1 text-xs font-semibold uppercase tracking-wide ${
              live ? "bg-teal text-white" : "bg-navy/10 text-navy"
            }`}
          >
            {data.mode}
          </span>
        ) : null}
      </PageTitle>
      <p className="mb-4 max-w-3xl text-sm leading-6 text-slate">
        Playwright opens EaseMyTrip the way a traveller does, Python maps the listing to
        the same <code className="text-navy">CanonicalQuote</code> JSON the index engine
        already compiles, then Go stops. CPI price is base + taxes + fuel + airport. OTA
        convenience fee is stored separately. On the free Render host (512&nbsp;MB), live
        Chromium is skipped so it cannot OOM the API — Fetch still returns the golden
        fixture for this cell. Run the collector locally for a real public-page pull.
        Production at MoSPI replaces this collector with airline/GDS APIs behind the same
        contract.
      </p>
      <div className="mb-4 flex flex-wrap items-end gap-3 text-sm">
        <label>
          Source{" "}
          <select
            value={source}
            onChange={(e) => setSource(e.target.value)}
            className="rounded border border-line px-2 py-1"
          >
            {SOURCES.map((s) => (
              <option key={s.code} value={s.code}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Origin{" "}
          <input
            value={origin}
            onChange={(e) => setOrigin(e.target.value.toUpperCase())}
            maxLength={3}
            className="w-16 rounded border border-line px-2 py-1 uppercase"
          />
        </label>
        <label>
          Dest{" "}
          <input
            value={dest}
            onChange={(e) => setDest(e.target.value.toUpperCase())}
            maxLength={3}
            className="w-16 rounded border border-line px-2 py-1 uppercase"
          />
        </label>
        <button
          type="button"
          disabled={loading !== null}
          onClick={() => run("live")}
          className="rounded bg-teal px-3 py-1.5 text-sm font-medium text-white disabled:opacity-60"
        >
          {loading === "live" ? "Collecting live…" : "Collect live"}
        </button>
        <button
          type="button"
          disabled={loading !== null}
          onClick={() => run("fixture")}
          className="rounded border border-line px-3 py-1.5 text-sm disabled:opacity-60"
        >
          {loading === "fixture" ? "Loading fixture…" : "Replay fixture"}
        </button>
      </div>
      <p className="mb-4 text-xs text-muted">
        Locked cell: economy, one-way, non-stop, 21-day Tuesday departure. EaseMyTrip is the live
        prototype collector. Replay fixture if the airline site blocks the cloud IP. The compiled
        index is still fixture-seeded so a blocked collect cannot kill the charts.
      </p>
      {loading ? (
        <Banner kind="info">
          {loading === "live"
            ? "Collecting. If the cloud host is short on RAM, the golden fixture is returned immediately."
            : "Parsing the golden fixture for this source."}
        </Banner>
      ) : null}
      {info ? <Banner kind="info">{info}</Banner> : null}
      {err ? <Banner kind="error">{typeof err === "string" ? err : JSON.stringify(err)}</Banner> : null}
      {data?.departure ? (
        <p className="mb-2 text-sm text-muted">
          Departure {data.departure} · {data.cell.origin}–{data.cell.dest} · {data.source}
          {data.warnings?.length ? ` · ${data.warnings.join(" · ")}` : ""}
        </p>
      ) : null}
      {data?.quotes?.length ? (
        <div className="card overflow-x-auto p-0">
          <table className="w-full text-left text-sm">
            <thead className="bg-navy text-white">
              <tr>
                <th className="px-3 py-2">Airline</th>
                <th className="px-3 py-2">Flight</th>
                <th className="px-3 py-2">CPI ₹</th>
                <th className="px-3 py-2">Fee</th>
                <th className="px-3 py-2">Consumer ₹</th>
                <th className="px-3 py-2">Split</th>
              </tr>
            </thead>
            <tbody>
              {data.quotes.map((q, i) => (
                <QuoteRow key={`${q.airline_iata}-${q.flight_key}-${i}`} q={q} />
              ))}
            </tbody>
          </table>
        </div>
      ) : !loading && !err ? (
        <Banner kind="empty">
          Run <strong>Collect live</strong> on EaseMyTrip for the SIH demo cell (DEL–BOM). If
          the site blocks the collector, Replay fixture still shows the canonical quote
          contract.
        </Banner>
      ) : null}
      <MethodFooter />
    </>
  );
}

function inr(n: unknown, digits = 2): string {
  const x = typeof n === "number" ? n : Number(n);
  return Number.isFinite(x) ? x.toFixed(digits) : "—";
}

function QuoteRow({ q }: { q: LiveQuote }) {
  return (
    <tr className="border-t border-line">
      <td className="px-3 py-2 font-medium">{q.airline_iata}</td>
      <td className="px-3 py-2">{q.flight_key || "—"}</td>
      <td className="px-3 py-2">{inr(q.all_in_cpi)}</td>
      <td className="px-3 py-2">{inr(q.conv_fee, 0)}</td>
      <td className="px-3 py-2">{inr(q.all_in_consumer)}</td>
      <td className="px-3 py-2 text-xs text-muted">
        {inr(q.base_fare, 0)} + {inr(q.taxes, 0)} + {inr(q.fuel_surcharge, 0)} + {inr(q.airport_fees, 0)}
      </td>
    </tr>
  );
}
