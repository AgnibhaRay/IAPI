"use client";

import { useEffect, useState } from "react";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { compileIndex, fetchQuotes, reviewQuote, type QuoteRow } from "@/lib/api";

export default function QuotesPage() {
  const [origin, setOrigin] = useState("DEL");
  const [dest, setDest] = useState("BOM");
  const [date, setDate] = useState("2026-09-07");
  const [status, setStatus] = useState("ACCEPTED");
  const [rows, setRows] = useState<QuoteRow[]>([]);
  const [err, setErr] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState<string | null>(null);

  function load() {
    setErr(null);
    setLoading(true);
    fetchQuotes(origin, dest, date, status)
      .then((r) => setRows(r.quotes ?? []))
      .catch((e: Error) => {
        setErr(e.message);
        setRows([]);
      })
      .finally(() => setLoading(false));
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [origin, dest, date, status]);

  async function decide(id: string, decision: "ACCEPT" | "REJECT") {
    let reason = "";
    if (decision === "REJECT") {
      const typed = window.prompt("Reject reason (optional)", "officer reject");
      if (typed === null) return;
      reason = typed;
    }
    setBusy(id + decision);
    setErr(null);
    setInfo(null);
    try {
      const res = await reviewQuote(id, decision, reason);
      setInfo(`Quote ${res.from} → ${res.to}. Recompile this date if the index should move.`);
      load();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(null);
    }
  }

  async function recompile() {
    setBusy("compile");
    setErr(null);
    setInfo(null);
    try {
      const res = await compileIndex(date);
      setInfo(`Compiled ${res.date ?? date} from ACCEPTED quotes.`);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(null);
    }
  }

  return (
    <>
      <PageTitle kicker="Officer" title="Quote review" />
      <div className="mb-4 flex flex-wrap items-end gap-3 text-sm">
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
            <option value="">ALL</option>
          </select>
        </label>
        <button
          type="button"
          disabled={busy !== null}
          onClick={recompile}
          className="rounded bg-navy px-3 py-1.5 text-sm font-medium text-white disabled:opacity-60"
        >
          {busy === "compile" ? "Compiling…" : "Recompile this date"}
        </button>
      </div>
      {err ? <Banner kind="error">{err}</Banner> : null}
      {info ? <Banner kind="info">{info}</Banner> : null}
      {loading ? <Banner kind="info">Loading quotes…</Banner> : null}
      <p className="mb-2 text-sm text-muted">
        CPI price is all_in_cpi. OTA convenience fee is stored separately and must not enter the
        index. Accept or reject writes <code className="text-navy">audit_log</code>; compile uses
        ACCEPTED quotes only. Today’s DEL–BOM row is live Playwright (EaseMyTrip listing); other
        dates are the fixture series scaled to those live levels.
      </p>
      <div className="card overflow-x-auto p-0">
        <table className="w-full text-left text-sm">
          <thead className="bg-navy text-white">
            <tr>
              <th className="px-3 py-2">Source</th>
              <th className="px-3 py-2">Airline</th>
              <th className="px-3 py-2">Flight</th>
              <th className="px-3 py-2">CPI ₹</th>
              <th className="px-3 py-2">Fee</th>
              <th className="px-3 py-2">Consumer ₹</th>
              <th className="px-3 py-2">Status</th>
              <th className="px-3 py-2">Review</th>
            </tr>
          </thead>
          <tbody>
            {!loading && rows.length === 0 ? (
              <tr>
                <td className="px-3 py-4 text-muted" colSpan={8}>
                  {status === "REVIEW"
                    ? "REVIEW queue is empty. Seeded fixture quotes are ACCEPTED; reject one here to exercise the officer path."
                    : "No quotes for this filter."}
                </td>
              </tr>
            ) : (
              rows.map((q) => (
                <tr key={q.id} className="border-t border-line">
                  <td className="px-3 py-2">{q.source}</td>
                  <td className="px-3 py-2">{q.airline_iata}</td>
                  <td className="px-3 py-2">{q.flight_key || "—"}</td>
                  <td className="px-3 py-2">{q.all_in_cpi.toFixed(2)}</td>
                  <td className="px-3 py-2">{q.conv_fee.toFixed(0)}</td>
                  <td className="px-3 py-2">{q.all_in_consumer.toFixed(2)}</td>
                  <td className="px-3 py-2">{q.status}</td>
                  <td className="px-3 py-2">
                    <div className="flex flex-wrap gap-1">
                      {q.status !== "ACCEPTED" ? (
                        <button
                          type="button"
                          disabled={busy !== null}
                          onClick={() => decide(q.id, "ACCEPT")}
                          className="rounded bg-teal px-2 py-1 text-xs font-medium text-white disabled:opacity-60"
                        >
                          Accept
                        </button>
                      ) : null}
                      {q.status !== "REJECTED" ? (
                        <button
                          type="button"
                          disabled={busy !== null}
                          onClick={() => decide(q.id, "REJECT")}
                          className="rounded border border-line px-2 py-1 text-xs disabled:opacity-60"
                        >
                          Reject
                        </button>
                      ) : null}
                    </div>
                  </td>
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
