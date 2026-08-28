"use client";

import { useEffect, useState } from "react";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { fetchMethodology, fetchSample, type Methodology, type SampleInfo } from "@/lib/api";

export default function SamplePage() {
  const [sample, setSample] = useState<SampleInfo | null>(null);
  const [meta, setMeta] = useState<Methodology | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([fetchSample(), fetchMethodology()])
      .then(([s, m]) => {
        setSample(s);
        setMeta(m);
      })
      .catch((e: Error) => setErr(e.message));
  }, []);

  return (
    <>
      <PageTitle kicker="Admin" title="Locked sample v1.0" />
      {err ? <Banner kind="error">{err}</Banner> : null}
      {!err && !sample ? <Banner kind="info">Loading locked sample…</Banner> : null}
      <div className="grid gap-4 md:grid-cols-2">
        <section className="card">
          <h2 className="font-serif text-lg text-navy">Basket</h2>
          <p className="mt-1 text-sm text-muted">
            {sample?.cells ?? "—"} official cells · {sample?.routes.length ?? 0} city-pairs
          </p>
          <ul className="mt-3 columns-2 text-sm">
            {sample?.routes.map((r) => (
              <li key={r}>{r}</li>
            ))}
          </ul>
          <p className="mt-3 text-sm">
            Sources: {sample?.sources.join(", ")}
          </p>
        </section>
        <section className="card">
          <h2 className="font-serif text-lg text-navy">CPI specification</h2>
          <dl className="mt-2 space-y-1 text-sm">
            <Row k="Elementary" v={meta?.elementary} />
            <Row k="Aggregate" v={meta?.aggregate} />
            <Row k="Base" v={meta?.base_date} />
            <Row k="Weight year" v={String(meta?.weight_year ?? "")} />
            <Row k="Domestic lead" v={`${meta?.domestic_lead_days ?? 21} days`} />
            <Row k="International lead" v={`${meta?.international_lead_days ?? 60} days`} />
            <Row k="Carry-forward cap" v={`${meta?.carry_forward_days ?? 7} days`} />
          </dl>
          <p className="mt-3 text-xs text-muted">{meta?.cpi_price}</p>
        </section>
      </div>
      <MethodFooter />
    </>
  );
}

function Row({ k, v }: { k: string; v?: string }) {
  return (
    <div className="flex justify-between gap-4 border-b border-line py-1">
      <dt className="text-muted">{k}</dt>
      <dd className="font-medium text-navy">{v || "—"}</dd>
    </div>
  );
}
