"use client";

import { useEffect, useMemo, useState } from "react";
import { IndexChart, fmt } from "@/components/IndexChart";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { parseCpiCsv, type CpiRow } from "@/lib/csv";
import { fetchIndices, type IndexPoint } from "@/lib/api";

const FROM = "2026-06-01";
const TO = "2026-11-30";
const DEMO = "/demo/mospi-cpi-airfare-illustrative.csv";

export default function ComparePage() {
  const [monthly, setMonthly] = useState<IndexPoint[]>([]);
  const [cpi, setCpi] = useState<CpiRow[]>([]);
  const [err, setErr] = useState<string | null>(null);
  const [cpiLabel, setCpiLabel] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      fetchIndices("AAPI-M", "MONTHLY", FROM, TO),
      fetch(DEMO, { cache: "no-store" }).then((r) => r.text()),
    ])
      .then(([series, csv]) => {
        setMonthly(series.points ?? []);
        setCpi(parseCpiCsv(csv));
        setCpiLabel("Illustrative monthly CPI airfare (synthetic)");
      })
      .catch((e: Error) => setErr(e.message))
      .finally(() => setLoading(false));
  }, []);

  async function loadDemo() {
    setErr(null);
    const res = await fetch(DEMO, { cache: "no-store" });
    const text = await res.text();
    setCpi(parseCpiCsv(text));
    setCpiLabel("Illustrative monthly CPI airfare (synthetic)");
  }

  function onFile(file: File | null) {
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => {
      try {
        setCpi(parseCpiCsv(String(reader.result ?? "")));
        setCpiLabel(file.name);
        setErr(null);
      } catch (e) {
        setErr(e instanceof Error ? e.message : "Could not parse CSV");
      }
    };
    reader.readAsText(file);
  }

  const chart = useMemo(() => {
    const map = new Map<string, Record<string, string | number>>();
    for (const p of monthly) {
      const key = p.date.slice(0, 7);
      map.set(key, { date: key, IAPI: p.value });
    }
    for (const row of cpi) {
      const rec = map.get(row.period) ?? { date: row.period };
      rec.CPI = row.index;
      map.set(row.period, rec);
    }
    return [...map.values()].sort((a, b) => String(a.date).localeCompare(String(b.date)));
  }, [monthly, cpi]);

  const lastI = monthly[monthly.length - 1];
  const lastC = cpi[cpi.length - 1];

  return (
    <>
      <PageTitle kicker="Public" title="IAPI vs CPI airfare">
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => void loadDemo()}
            className="rounded bg-navy px-3 py-2 text-sm text-white hover:bg-navy-mid"
          >
            Load illustrative CPI
          </button>
          <label className="cursor-pointer rounded border border-line bg-white px-3 py-2 text-sm text-navy">
            Upload MoSPI CSV
            <input
              type="file"
              accept=".csv,text/csv"
              className="hidden"
              onChange={(e) => onFile(e.target.files?.[0] ?? null)}
            />
          </label>
        </div>
      </PageTitle>

      <p className="mb-4 text-sm text-muted">
        Overlay monthly AAPI-M on a CPI-shaped series. Upload a CSV with{" "}
        <code>period,index</code> columns (YYYY-MM). The bundled file is synthetic for the
        demo — not an official MoSPI print.
      </p>

      {err ? <Banner kind="error">{err}</Banner> : null}
      {loading ? <Banner kind="info">Loading AAPI-M…</Banner> : null}

      <div className="mb-4 grid gap-3 sm:grid-cols-2">
        <div className="card">
          <p className="text-[11px] uppercase tracking-wide text-muted">AAPI-M latest</p>
          <p className="font-serif text-3xl text-navy">{fmt(lastI?.value)}</p>
          <p className="text-xs text-muted">{lastI?.date?.slice(0, 7)}</p>
        </div>
        <div className="card">
          <p className="text-[11px] uppercase tracking-wide text-muted">
            {cpiLabel ?? "CPI overlay"}
          </p>
          <p className="font-serif text-3xl text-navy">{fmt(lastC?.index)}</p>
          <p className="text-xs text-muted">{lastC?.period ?? "Load or upload a series"}</p>
        </div>
      </div>

      <section className="card">
        <IndexChart
          data={chart}
          series={[
            { key: "IAPI", name: "AAPI-M", color: "#0F766E" },
            { key: "CPI", name: "CPI airfare", color: "#0F2744" },
          ]}
        />
      </section>
      <MethodFooter />
    </>
  );
}
