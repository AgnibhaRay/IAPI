"use client";

import { useEffect, useState } from "react";
import { API_BASE } from "@/lib/api";

const EVERY_MS = 4 * 60 * 1000;

export function Heartbeat() {
  const [ok, setOk] = useState<boolean | null>(null);

  useEffect(() => {
    let cancelled = false;
    const beat = async () => {
      try {
        const res = await fetch(`${API_BASE}/v1/health`, { cache: "no-store" });
        const body = (await res.json()) as { db?: string };
        if (!cancelled) setOk(res.ok && body.db !== "down");
      } catch {
        if (!cancelled) setOk(false);
      }
    };
    void beat();
    const id = setInterval(() => void beat(), EVERY_MS);
    const onVis = () => {
      if (document.visibilityState === "visible") void beat();
    };
    document.addEventListener("visibilitychange", onVis);
    return () => {
      cancelled = true;
      clearInterval(id);
      document.removeEventListener("visibilitychange", onVis);
    };
  }, []);

  const label = ok === null ? "checking" : ok ? "live" : "sleeping";
  const dot = ok === null ? "bg-slate-400" : ok ? "bg-teal-200" : "bg-amber-400";

  return (
    <p className="flex items-center gap-2 text-xs text-slate-300">
      <span className="hidden sm:inline">SIH26056 · augment CPI, do not replace it</span>
      <span className="inline-flex items-center gap-1.5 rounded-full border border-white/15 px-2 py-0.5">
        <span className={`h-1.5 w-1.5 rounded-full ${dot}`} />
        {label}
      </span>
    </p>
  );
}
