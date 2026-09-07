"use client";

import { Heartbeat } from "@/components/Heartbeat";
import Link from "next/link";
import { usePathname } from "next/navigation";

const NAV = [
  { href: "/", label: "Index" },
  { href: "/routes", label: "Routes" },
  { href: "/spread", label: "Airline vs OTA" },
  { href: "/quotes", label: "Quotes" },
  { href: "/live", label: "Live collect" },
  { href: "/sample", label: "Sample" },
  { href: "/architecture", label: "Architecture" },
];

export function Shell({ children }: { children: React.ReactNode }) {
  const path = usePathname();
  return (
    <div className="min-h-screen bg-paper text-slate">
      <header className="bg-navy text-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
          <div>
            <p className="text-[10px] uppercase tracking-[0.18em] text-teal-200">
              MoSPI · Price Statistics Division
            </p>
            <p className="font-serif text-lg font-semibold">IAPI — India Airfare Price Index</p>
          </div>
          <Heartbeat />
        </div>
        <nav className="border-t border-white/10 bg-navy-mid">
          <div className="mx-auto flex max-w-6xl gap-1 overflow-x-auto px-2 py-1">
            {NAV.map((item) => {
              const active = path === item.href;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={`whitespace-nowrap rounded px-3 py-2 text-sm ${
                    active ? "bg-teal text-white" : "text-slate-200 hover:bg-white/10"
                  }`}
                >
                  {item.label}
                </Link>
              );
            })}
          </div>
        </nav>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">{children}</main>
    </div>
  );
}

export function MethodFooter() {
  return (
    <p className="mt-8 border-t border-line pt-3 text-center text-[11px] leading-5 text-muted">
      Jevons elementary, Laspeyres aggregate, DGCA 2025 weights, base 2026-06-01 = 100,
      CPI price excludes OTA convenience fee.
    </p>
  );
}

export function PageTitle({
  kicker,
  title,
  children,
}: {
  kicker?: string;
  title: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
      <div>
        {kicker ? (
          <p className="text-[11px] font-semibold uppercase tracking-wider text-teal">{kicker}</p>
        ) : null}
        <h1 className="font-serif text-2xl text-navy">{title}</h1>
      </div>
      {children}
    </div>
  );
}

export function Banner({
  kind,
  children,
}: {
  kind: "error" | "info" | "empty";
  children: React.ReactNode;
}) {
  const cls =
    kind === "error"
      ? "border-amber/30 bg-orange-50 text-amber"
      : kind === "empty"
        ? "border-line bg-white text-muted"
        : "border-teal/20 bg-teal/5 text-slate";
  return <p className={`rounded border px-3 py-2 text-sm ${cls}`}>{children}</p>;
}
