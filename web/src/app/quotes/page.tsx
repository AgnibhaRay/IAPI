"use client";

import { useEffect, useState } from "react";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { fetchQuotes, type QuoteRow } from "@/lib/api";

export default function QuotesPage() {
  const [origin, setOrigin] = useState("DEL");
  const [dest, setDest] = useState("BOM");
  const [date, setDate] = useState("2026-11-08");
  const [status, setStatus] = useState("ACCEPTED");
  const [rows, setRows] = useState<QuoteRow[]>([]);
  const [err, setErr] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setErr(null);
    setLoading(true);
    fetchQuotes(origin, dest, date, status)
      .then((r) => setRows(r.quotes ?? []))
      .catch((e: Error) => {
        setErr(e.message);
        setRows([]);
      })
      .finally(() => setLoading(false));
  }, [origin, dest, date, status]);

  return (
    <>
      <PageTitle kicker="Officer" title="Accepted quotes" />
      <div className="mb-4 flex flex-wrap gap-3 text-sm">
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
        <label>
          Date{" "}
          <input
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
            className="rounded border border-line px-2 py-1"
          />
        </label>
        <label>
          Status{" "}
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            className="rounded border border-line px-2 py-1"
          >
            <option value="ACCEPTED">ACCEPTED</option>
            <option value="REVIEW">REVIEW</option>
            <option value="REJECTED">REJECTED</option>
          </select>
        </label>
      </div>
      {err ? <Banner kind="error">{err}</Banner> : null}
      {loading ? <Banner kind="info">Loading quotes…</Banner> : null}
      <p className="mb-2 text-sm text-muted">
        CPI price is all_in_cpi. OTA convenience fee is stored separately and must not enter the
        index. Fixture quotes power the compiled series;{" "}
        <a className="text-teal underline" href="/live">
          live collect
        </a>{" "}
        is a separate prototype adapter and is not on the compile path.
      </p>
      <div className="card overflow-x-auto p-0">
        <table className="w-full text-left text-sm">
          <thead className="bg-navy text-white">
            <tr>
              <th className="px-3 py-2">Source</th>
              <th className="px-3 py-2">Airline</th>
              <th className="px-3 py-2">CPI ₹</th>
              <th className="px-3 py-2">Fee</th>
              <th className="px-3 py-2">Consumer ₹</th>
              <th className="px-3 py-2">Status</th>
            </tr>
          </thead>
          <tbody>
            {!loading && rows.length === 0 ? (
              <tr>
                <td className="px-3 py-4 text-muted" colSpan={6}>
                  {status === "REVIEW"
                    ? "REVIEW queue is empty (no live adapters in v1)."
                    : "No quotes for this filter."}
                </td>
              </tr>
            ) : (
              rows.map((q) => (
                <tr key={q.id} className="border-t border-line">
                  <td className="px-3 py-2">{q.source}</td>
                  <td className="px-3 py-2">{q.airline_iata}</td>
                  <td className="px-3 py-2">{q.all_in_cpi.toFixed(2)}</td>
                  <td className="px-3 py-2">{q.conv_fee.toFixed(0)}</td>
                  <td className="px-3 py-2">{q.all_in_consumer.toFixed(2)}</td>
                  <td className="px-3 py-2">{q.status}</td>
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
