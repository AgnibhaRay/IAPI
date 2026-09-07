"use client";

import { useEffect, useMemo, useState } from "react";
import { IndexChart, fmt } from "@/components/IndexChart";
import { MarketWatch, type WatchSeries } from "@/components/MarketWatch";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { csvExportHref, fetchIndices, fetchMethodology, type IndexPoint, type Methodology } from "@/lib/api";

const FROM = "2026-06-01";
const TO = "2026-11-15";

function todayIST() {
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Kolkata" }).format(new Date());
}

export default function HomePage() {
  const [d, setD] = useState<IndexPoint[]>([]);
  const [intl, setIntl] = useState<IndexPoint[]>([]);
  const [air, setAir] = useState<IndexPoint[]>([]);
  const [ota, setOta] = useState<IndexPoint[]>([]);
  const [monthly, setMonthly] = useState<IndexPoint[]>([]);
  const [spread, setSpread] = useState<IndexPoint[]>([]);
  const [meta, setMeta] = useState<Methodology | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [today] = useState(todayIST);

  useEffect(() => {
    Promise.all([
      fetchIndices("AAPI-D", "DAILY", FROM, TO),
      fetchIndices("AAPI-I", "DAILY", FROM, TO),
      fetchIndices("AAPI-AIR", "DAILY", FROM, TO),
      fetchIndices("AAPI-OTA", "DAILY", FROM, TO),
      fetchIndices("AAPI-M", "MONTHLY", FROM, TO),
      fetchIndices("AAPI-SPREAD", "DAILY", FROM, TO),
      fetchMethodology(),
    ])
      .then(([a, b, airS, otaS, c, s, m]) => {
        setD(a.points ?? []);
        setIntl(b.points ?? []);
        setAir(airS.points ?? []);
        setOta(otaS.points ?? []);
        setMonthly(c.points ?? []);
        setSpread(s.points ?? []);
        setMeta(m);
      })
      .catch((e: Error) => setErr(e.message))
      .finally(() => setLoading(false));
  }, []);

  const lastS = spread[spread.length - 1];
  const diwali = d.find((p) => p.date === "2026-11-08");

  const watch: WatchSeries[] = useMemo(
    () => [
      { code: "AAPI-D", name: "Domestic airfare price index", hint: "All sources, DGCA-weighted", points: d },
      { code: "AAPI-I", name: "International", hint: "Direct international", points: intl },
      { code: "AAPI-AIR", name: "Airline-direct", hint: "Airline websites only", points: air },
      { code: "AAPI-OTA", name: "OTA", hint: "Online travel agents", points: ota },
      { code: "AAPI-SPREAD", name: "OTA vs airline", hint: "100 = moving together", points: spread },
      { code: "AAPI-M", name: "Monthly overlay", hint: "Calendar-month AAPI-D", points: monthly, monthly: true },
    ],
    [d, intl, air, ota, spread, monthly],
  );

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

      <MarketWatch today={today} series={watch} />

      <section className="card mt-6">
        <h2 className="mb-1 font-serif text-lg text-navy">Daily AAPI-D and AAPI-I</h2>
        <p className="mb-3 text-sm text-muted">
          Combined airline-direct and OTA. Index = 100 on {meta?.base_date ?? "2026-06-01"}.
          {diwali ? ` Diwali 8 Nov printed ${fmt(diwali.value)}.` : ""}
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
