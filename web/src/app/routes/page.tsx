"use client";

import { useEffect, useState } from "react";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { fetchContributions, fetchLineage, type Contribution, type LineageRow } from "@/lib/api";

export default function RoutesPage() {
  const [date, setDate] = useState("2026-11-08");
  const [rows, setRows] = useState<Contribution[]>([]);
  const [active, setActive] = useState<string | null>(null);
  const [lineage, setLineage] = useState<LineageRow[]>([]);
  const [err, setErr] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setErr(null);
    setLoading(true);
    Promise.all([fetchContributions("AAPI-D", date), fetchLineage("AAPI-D", date)])
      .then(([c, l]) => {
        setRows(c.contributions ?? []);
        setLineage(l.quotes ?? []);
      })
      .catch((e: Error) => {
        setErr(e.message);
        setRows([]);
        setLineage([]);
      })
      .finally(() => setLoading(false));
  }, [date]);

  const filtered = active ? lineage.filter((q) => q.route === active) : lineage;

  return (
    <>
      <PageTitle kicker="Officer" title="Route contributions">
        <label className="text-sm text-muted">
          Date{" "}
          <input
            type="date"
            value={date}
            onChange={(e) => {
              setDate(e.target.value);
              setActive(null);
            }}
            className="ml-1 rounded border border-line px-2 py-1 text-slate"
          />
        </label>
      </PageTitle>
      {err ? <Banner kind="error">{err}</Banner> : null}
      <p className="mb-3 text-sm text-muted">
        Elementary Jevons per city-pair, weighted into AAPI-D. Tile colour scales with the
        elementary index. Click a route to filter lineage quotes.
      </p>

      {loading ? <Banner kind="info">Loading contributions…</Banner> : null}
      {!loading && rows.length === 0 ? (
        <Banner kind="empty">No contributions for this date. Try a day in June–November 2026.</Banner>
      ) : null}

      <div className="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
        {rows.map((r) => (
          <button
            key={r.route}
            type="button"
            onClick={() => setActive(r.route === active ? null : r.route)}
            className={`rounded border px-3 py-2 text-left text-sm ${
              active === r.route ? "border-navy ring-1 ring-navy" : "border-line"
            }`}
            style={{ background: heatBg(r.elementary) }}
          >
            <p className="font-medium text-navy">{r.route}</p>
            <p className="text-xs text-slate">{r.elementary.toFixed(1)} · {(r.weight_share * 100).toFixed(1)}%</p>
          </button>
        ))}
      </div>

      <div className="overflow-x-auto card p-0">
        <table className="w-full text-left text-sm">
          <thead className="bg-navy text-white">
            <tr>
              <th className="px-3 py-2">Route</th>
              <th className="px-3 py-2">Market</th>
              <th className="px-3 py-2">Weight</th>
              <th className="px-3 py-2">Elementary</th>
              <th className="px-3 py-2">Quotes</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => {
              const w = r.weight_share * 100;
              return (
                <tr
                  key={r.route}
                  onClick={() => setActive(r.route === active ? null : r.route)}
                  className={`cursor-pointer border-t border-line hover:bg-teal/5 ${
                    active === r.route ? "bg-teal/10" : ""
                  }`}
                >
                  <td className="px-3 py-2 font-medium text-navy">{r.route}</td>
                  <td className="px-3 py-2">{r.market}</td>
                  <td className="px-3 py-2">
                    <div className="flex items-center gap-2">
                      <span className="inline-block h-2 bg-teal" style={{ width: `${w * 2}px` }} />
                      {w.toFixed(1)}%
                    </div>
                  </td>
                  <td className="px-3 py-2">{r.elementary.toFixed(2)}</td>
                  <td className="px-3 py-2">
                    {r.n_quotes}
                    {r.n_carried ? ` (${r.n_carried} carried)` : ""}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      <h2 className="mt-6 font-serif text-lg text-navy">
        Lineage {active ? `· ${active}` : "· all routes in AAPI-D"}
      </h2>
      <div className="card mt-2 overflow-x-auto p-0">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-100 text-navy">
            <tr>
              <th className="px-3 py-2">Route</th>
              <th className="px-3 py-2">Source</th>
              <th className="px-3 py-2">CPI ₹</th>
              <th className="px-3 py-2">OTA fee</th>
              <th className="px-3 py-2">Carried</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td className="px-3 py-4 text-muted" colSpan={5}>
                  No lineage quotes for this selection.
                </td>
              </tr>
            ) : (
              filtered.map((q) => (
                <tr key={q.quote_id} className="border-t border-line">
                  <td className="px-3 py-2">{q.route}</td>
                  <td className="px-3 py-2">{q.source}</td>
                  <td className="px-3 py-2">{q.all_in_cpi.toFixed(2)}</td>
                  <td className="px-3 py-2">{q.conv_fee.toFixed(0)}</td>
                  <td className="px-3 py-2">{q.carried_forward ? "yes" : "no"}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
      <MethodFooter />
    </>
  );
}

function heatBg(v: number): string {
  const t = Math.min(1, Math.max(0, (v - 95) / 60));
  return `rgba(194, 65, 12, ${0.08 + t * 0.5})`;
}
