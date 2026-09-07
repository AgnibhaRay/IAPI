"use client";

import { useEffect, useState } from "react";
import type { IndexPoint } from "@/lib/api";

export type WatchSeries = {
  code: string;
  name: string;
  hint: string;
  points: IndexPoint[];
  monthly?: boolean;
};

function asOnIST(d: Date) {
  const parts = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Asia/Kolkata",
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).formatToParts(d);
  const get = (t: string) => parts.find((p) => p.type === t)?.value ?? "";
  return `${get("day")}-${get("month")}-${get("year")} ${get("hour")}:${get("minute")}:${get("second")} IST`;
}

function AsOnClock() {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = window.setInterval(() => setNow(new Date()), 1000);
    return () => window.clearInterval(id);
  }, []);
  return (
    <time className="tabular-nums text-slate-300" dateTime={now.toISOString()}>
      As on {asOnIST(now)}
    </time>
  );
}

function around(points: IndexPoint[], date: string) {
  let i = -1;
  for (let k = 0; k < points.length; k++) {
    if (points[k].date <= date) i = k;
    else break;
  }
  if (i < 0) return { cur: undefined as IndexPoint | undefined, prev: undefined as IndexPoint | undefined, i: -1 };
  return { cur: points[i], prev: i > 0 ? points[i - 1] : undefined, i };
}

function band(points: IndexPoint[], end: number, n = 30) {
  const slice = points.slice(Math.max(0, end - n + 1), end + 1);
  if (slice.length === 0) return { high: undefined as number | undefined, low: undefined as number | undefined };
  let high = slice[0].value;
  let low = slice[0].value;
  for (const p of slice) {
    if (p.value > high) high = p.value;
    if (p.value < low) low = p.value;
  }
  return { high, low };
}

function snap(series: WatchSeries, today: string) {
  const date = series.monthly ? `${today.slice(0, 7)}-01` : today;
  const { cur, prev, i } = around(series.points, date);
  const change = cur && prev ? cur.value - prev.value : undefined;
  const pct = change !== undefined && prev && prev.value !== 0 ? (change / prev.value) * 100 : undefined;
  const { high, low } = i >= 0 ? band(series.points, i) : { high: undefined, low: undefined };
  return { cur, prev, change, pct, high, low };
}

function fmt(n: number | undefined, d = 2) {
  if (n === undefined || Number.isNaN(n)) return "—";
  return n.toLocaleString("en-IN", { minimumFractionDigits: d, maximumFractionDigits: d });
}

function signed(n: number, d = 2) {
  const mag = Math.abs(n).toFixed(d);
  if (n > 0) return `+${mag}`;
  if (n < 0) return `-${mag}`;
  return mag;
}

function Change({ change, pct }: { change?: number; pct?: number }) {
  if (change === undefined || pct === undefined) {
    return <span className="text-sm text-slate-400">—</span>;
  }
  const up = change > 0;
  const flat = change === 0;
  const cls = flat ? "text-slate-300" : up ? "text-[#3DDC84]" : "text-[#FF6B6B]";
  const arrow = flat ? "" : up ? "▲ " : "▼ ";
  return (
    <p className={`tabular-nums text-sm font-medium ${cls}`}>
      {arrow}
      {signed(change)} ({signed(pct)}%)
    </p>
  );
}

function Stat({ label, value, meaning }: { label: string; value: string; meaning: string }) {
  return (
    <div className="rounded bg-white/5 px-2.5 py-2">
      <dt className="text-[10px] font-semibold uppercase tracking-wide text-slate-400">{label}</dt>
      <dd className="mt-0.5 font-serif text-lg tabular-nums text-white">{value}</dd>
      <dd className="mt-1 text-[11px] leading-4 text-slate-400">{meaning}</dd>
    </div>
  );
}

export function MarketWatch({ today, series }: { today: string; series: WatchSeries[] }) {
  const hero = series[0];
  const rest = series.slice(1);
  if (!hero) return null;
  const h = snap(hero, today);

  return (
    <section className="overflow-hidden rounded-lg border border-navy/20 bg-navy text-white shadow-sm">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-white/10 px-4 py-2 text-[11px] uppercase tracking-wider">
        <span className="font-semibold text-teal-200">Market watch · indices</span>
        <AsOnClock />
      </div>

      <div className="grid gap-0 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
        <div className="px-4 py-5">
          <p className="text-[11px] font-semibold uppercase tracking-[0.16em] text-teal-200">{hero.code}</p>
          <p className="mt-0.5 text-sm text-slate-300">{hero.name}</p>
          <p className="mt-3 text-[10px] font-semibold uppercase tracking-wide text-slate-400">
            Today’s index · last
          </p>
          <p className="mt-1 font-serif text-5xl tabular-nums leading-none tracking-tight">{fmt(h.cur?.value)}</p>
          <div className="mt-2">
            <Change change={h.change} pct={h.pct} />
          </div>
          <p className="mt-1 text-xs text-slate-400">
            Change vs previous close
            {h.cur?.date ? ` · published ${h.cur.date}` : ""}
          </p>
          <dl className="mt-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
            <Stat
              label="Open"
              value={fmt(h.prev?.value)}
              meaning="Previous day’s print. No intraday open — the day starts from yesterday’s index."
            />
            <Stat
              label="High"
              value={fmt(h.high)}
              meaning="Highest daily print in the last 30 days, including today."
            />
            <Stat
              label="Low"
              value={fmt(h.low)}
              meaning="Lowest daily print in the last 30 days, including today."
            />
            <Stat
              label="Prev. close"
              value={fmt(h.prev?.value)}
              meaning="Yesterday’s published index. The ▲/▼ above is today minus this."
            />
          </dl>
        </div>

        <div className="border-t border-white/10 lg:border-l lg:border-t-0">
          {rest.map((s) => {
            const q = snap(s, today);
            const up = (q.change ?? 0) > 0;
            const down = (q.change ?? 0) < 0;
            return (
              <div
                key={s.code}
                className="flex items-baseline justify-between gap-3 border-b border-white/10 px-4 py-3 last:border-b-0"
              >
                <div className="min-w-0">
                  <p className="font-medium tracking-wide">{s.code}</p>
                  <p className="truncate text-[11px] text-slate-400">{s.hint}</p>
                </div>
                <div className="text-right">
                  <p
                    className={`tabular-nums text-lg font-semibold ${
                      down ? "text-[#FF6B6B]" : up ? "text-[#3DDC84]" : "text-white"
                    }`}
                  >
                    {fmt(q.cur?.value)}
                  </p>
                  <Change change={q.change} pct={q.pct} />
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}
