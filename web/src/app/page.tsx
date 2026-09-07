"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { IndexChart, fmt } from "@/components/IndexChart";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import {
  csvExportHref,
  fetchIndices,
  fetchMethodology,
  fetchQuotes,
  type IndexPoint,
  type Methodology,
  type QuoteRow,
} from "@/lib/api";

const FROM = "2026-06-01";
const TO = "2026-11-15";
const LIVE_ORIGIN = "DEL";
const LIVE_DEST = "BOM";

const SOURCE_META: Record<string, { label: string; kind: "Airline" | "OTA" }> = {
  indigo: { label: "IndiGo", kind: "Airline" },
  airindia: { label: "Air India", kind: "Airline" },
  akasa: { label: "Akasa", kind: "Airline" },
  easemytrip: { label: "EaseMyTrip", kind: "OTA" },
  makemytrip: { label: "MakeMyTrip", kind: "OTA" },
  cleartrip: { label: "Cleartrip", kind: "OTA" },
};

const SOURCE_ORDER = ["indigo", "airindia", "akasa", "easemytrip", "makemytrip", "cleartrip"];

function todayIST() {
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Kolkata" }).format(new Date());
}

function formatDay(iso: string) {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(Date.UTC(y, m - 1, d)).toLocaleDateString("en-IN", {
    weekday: "short",
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  });
}

function inr(n: number) {
  return n.toLocaleString("en-IN", { maximumFractionDigits: 0 });
}

export default function HomePage() {
  const [d, setD] = useState<IndexPoint[]>([]);
  const [intl, setIntl] = useState<IndexPoint[]>([]);
  const [monthly, setMonthly] = useState<IndexPoint[]>([]);
  const [spread, setSpread] = useState<IndexPoint[]>([]);
  const [meta, setMeta] = useState<Methodology | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [today] = useState(todayIST);
  const [quotes, setQuotes] = useState<QuoteRow[]>([]);
  const [quotesErr, setQuotesErr] = useState<string | null>(null);
  const [quotesLoading, setQuotesLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      fetchIndices("AAPI-D", "DAILY", FROM, TO),
      fetchIndices("AAPI-I", "DAILY", FROM, TO),
      fetchIndices("AAPI-M", "MONTHLY", FROM, TO),
      fetchIndices("AAPI-SPREAD", "DAILY", FROM, TO),
      fetchMethodology(),
    ])
      .then(([a, b, c, s, m]) => {
        setD(a.points ?? []);
        setIntl(b.points ?? []);
        setMonthly(c.points ?? []);
        setSpread(s.points ?? []);
        setMeta(m);
      })
      .catch((e: Error) => setErr(e.message))
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    fetchQuotes(LIVE_ORIGIN, LIVE_DEST, today, "ACCEPTED")
      .then((r) => setQuotes(r.quotes ?? []))
      .catch((e: Error) => setQuotesErr(e.message))
      .finally(() => setQuotesLoading(false));
  }, [today]);

  const last = d[d.length - 1];
  const lastM = monthly[monthly.length - 1];
  const lastI = intl[intl.length - 1];
  const lastS = spread[spread.length - 1];
  const diwali = d.find((p) => p.date === "2026-11-08");

  const chart = useMemo(() => {
    const map = new Map<string, Record<string, string | number>>();
    for (const p of d) map.set(p.date, { date: p.date.slice(5), AAPI_D: p.value });
    for (const p of intl) {
      const row = map.get(p.date) ?? { date: p.date.slice(5) };
      row.AAPI_I = p.value;
      map.set(p.date, row);
    }
    return [...map.values()];
  }, [d, intl]);

  return (
    <>
      <PageTitle kicker="Public series" title="National airfare price index">
        <a
          className="rounded bg-navy px-3 py-2 text-sm text-white hover:bg-navy-mid"
          href={csvExportHref("2026-11")}
        >
          Download CPI CSV · Nov 2026
        </a>
      </PageTitle>

      {err ? (
        <Banner kind="error">
          Cannot reach the API ({err}). Start Go on :8088: <code>go run ./cmd/api</code>
        </Banner>
      ) : null}
      {loading ? <Banner kind="info">Loading published series…</Banner> : null}

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="AAPI-D latest" value={fmt(last?.value)} hint={last?.date} />
        <Stat label="AAPI-I latest" value={fmt(lastI?.value)} hint="international" />
        <Stat label="AAPI-M latest month" value={fmt(lastM?.value)} hint={lastM?.date?.slice(0, 7)} />
        <Stat label="Diwali 8 Nov" value={fmt(diwali?.value)} hint="festival spike vs base 100" />
      </div>

      <LiveTodayPrices date={today} quotes={quotes} loading={quotesLoading} error={quotesErr} />

      <section className="card mt-6">
        <h2 className="mb-1 font-serif text-lg text-navy">Daily AAPI-D and AAPI-I</h2>
        <p className="mb-3 text-sm text-muted">
          Combined airline-direct and OTA. Index = 100 on {meta?.base_date ?? "2026-06-01"}.
        </p>
        <IndexChart
          data={chart}
          series={[
            { key: "AAPI_D", name: "AAPI-D", color: "#0F766E" },
            { key: "AAPI_I", name: "AAPI-I", color: "#0F2744" },
          ]}
        />
      </section>

      <section className="card mt-6 overflow-x-auto p-0">
        <h2 className="px-4 pt-4 font-serif text-lg text-navy">AAPI-M monthly</h2>
        <table className="mt-2 w-full text-left text-sm">
          <thead className="bg-navy text-white">
            <tr>
              <th className="px-3 py-2">Period</th>
              <th className="px-3 py-2">Index</th>
              <th className="px-3 py-2">Quotes</th>
              <th className="px-3 py-2">Quality</th>
            </tr>
          </thead>
          <tbody>
            {monthly.map((p) => (
              <tr key={p.date} className="border-t border-line">
                <td className="px-3 py-2">{p.date.slice(0, 7)}</td>
                <td className="px-3 py-2 font-medium text-navy">{p.value.toFixed(2)}</td>
                <td className="px-3 py-2">{p.n_quotes}</td>
                <td className="px-3 py-2">{p.quality_flag ?? "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <p className="mt-4 text-sm text-slate">
        This is a <strong>price index</strong> for MoSPI, not a fare finder. Spreads and quote
        lineage live under Routes / Quotes. Latest AAPI-SPREAD: {fmt(lastS?.value)} (100 = OTA
        moving with airline-direct).
      </p>
      <MethodFooter />
    </>
  );
}

function LiveTodayPrices({
  date,
  quotes,
  loading,
  error,
}: {
  date: string;
  quotes: QuoteRow[];
  loading: boolean;
  error: string | null;
}) {
  const best = SOURCE_ORDER.map((code) => {
    const rows = quotes.filter((q) => q.source === code);
    if (rows.length === 0) return null;
    return rows.reduce((a, b) => (a.all_in_cpi <= b.all_in_cpi ? a : b));
  }).filter((q): q is QuoteRow => q !== null);

  const cheapest = best.reduce<QuoteRow | null>((acc, q) => {
    if (!acc || q.all_in_cpi < acc.all_in_cpi) return q;
    return acc;
  }, null);

  const quotesHref = `/quotes?origin=${LIVE_ORIGIN}&dest=${LIVE_DEST}&date=${date}`;

  return (
    <section className="card mt-6">
      <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-[11px] font-semibold uppercase tracking-wider text-teal">Live today</p>
          <h2 className="font-serif text-lg text-navy">
            {LIVE_ORIGIN}–{LIVE_DEST} fares · {formatDay(date)}
          </h2>
          <p className="mt-1 text-sm text-muted">
            Playwright listing (EaseMyTrip), same CPI price the index compiles. OTA convenience
            fee is shown but excluded from AAPI-D.
          </p>
        </div>
        <div className="flex flex-wrap gap-2 text-sm">
          <Link className="rounded bg-navy px-3 py-1.5 text-white hover:bg-navy-mid" href={quotesHref}>
            Open quotes
          </Link>
          <Link className="rounded border border-line px-3 py-1.5 text-navy hover:bg-paper" href="/live">
            Live collect
          </Link>
        </div>
      </div>

      {error ? <Banner kind="error">Live quotes unavailable ({error}).</Banner> : null}
      {loading ? <Banner kind="info">Loading today’s fares…</Banner> : null}
      {!loading && !error && quotes.length === 0 ? (
        <Banner kind="empty">No accepted quotes for {LIVE_ORIGIN}–{LIVE_DEST} on {date}.</Banner>
      ) : null}

      {best.length > 0 ? (
        <>
          {cheapest ? (
            <p className="mb-3 text-sm text-slate">
              Lowest CPI fare{" "}
              <span className="font-medium text-navy">₹{inr(cheapest.all_in_cpi)}</span>
              {cheapest.flight_key ? ` · ${cheapest.flight_key}` : ""} ·{" "}
              {SOURCE_META[cheapest.source]?.label ?? cheapest.source}
            </p>
          ) : null}
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {best.map((q) => {
              const meta = SOURCE_META[q.source] ?? { label: q.source, kind: "OTA" as const };
              const lowest = cheapest?.id === q.id;
              return (
                <article
                  key={q.source}
                  className={`rounded-lg border px-3 py-3 ${
                    lowest ? "border-teal bg-teal/5" : "border-line bg-paper"
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <p className="font-medium text-navy">{meta.label}</p>
                    <span className="text-[11px] uppercase tracking-wide text-muted">{meta.kind}</span>
                  </div>
                  <p className="mt-1 font-serif text-2xl text-navy">₹{inr(q.all_in_cpi)}</p>
                  <p className="text-xs text-muted">
                    {q.airline_iata}
                    {q.flight_key ? ` ${q.flight_key}` : ""} · CPI fare
                  </p>
                  <p className="mt-1 text-xs text-slate">
                    {q.conv_fee > 0
                      ? `OTA fee ₹${inr(q.conv_fee)} · traveller ₹${inr(q.all_in_consumer)}`
                      : "Airline-direct · no convenience fee"}
                  </p>
                </article>
              );
            })}
          </div>
        </>
      ) : null}
    </section>
  );
}

function Stat({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <div className="card">
      <p className="text-[11px] uppercase tracking-wide text-muted">{label}</p>
      <p className="font-serif text-3xl text-navy">{value}</p>
      {hint ? <p className="text-xs text-muted">{hint}</p> : null}
    </div>
  );
}
