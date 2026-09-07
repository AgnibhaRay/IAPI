export const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE ?? "/backend";

export type IndexPoint = {
  date: string;
  value: number;
  n_quotes: number;
  n_carried: number;
  quality_flag?: string;
  coverage_pct?: number;
};

export type IndexSeries = {
  code: string;
  frequency: string;
  base_date: string;
  points: IndexPoint[];
};

export type Methodology = {
  name: string;
  elementary: string;
  aggregate: string;
  base_date: string;
  weight_year: number;
  domestic_lead_days: number;
  international_lead_days: number;
  cpi_price: string;
  carry_forward_days: number;
  sample_tag: string;
  collectors?: string;
};

export type SampleInfo = {
  version_tag: string;
  cells: number;
  routes: string[];
  sources: string[];
};

export type Contribution = {
  route: string;
  market: string;
  elementary: number;
  weight_share: number;
  n_quotes: number;
  n_carried: number;
};

export type QuoteRow = {
  id: string;
  route: string;
  source: string;
  collection_date: string;
  all_in_cpi: number;
  conv_fee: number;
  all_in_consumer: number;
  airline_iata: string;
  flight_key?: string;
  status: string;
};

export type LineageRow = {
  quote_id: string;
  route: string;
  source: string;
  all_in_cpi: number;
  conv_fee: number;
  carried_forward: boolean;
  collection_date: string;
};

function officerHeaders(json = false): HeadersInit {
  const h: Record<string, string> = {};
  if (json) h["Content-Type"] = "application/json";
  const key = process.env.NEXT_PUBLIC_OFFICER_KEY;
  if (key) h["X-Officer-Key"] = key;
  return h;
}

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, { cache: "no-store" });
  if (!res.ok) {
    throw new Error(`${path} ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export type ReviewResult = {
  id: string;
  from: string;
  to: string;
  reason?: string;
};

export async function reviewQuote(id: string, decision: "ACCEPT" | "REJECT", reason = "") {
  const res = await fetch(`${API_BASE}/v1/quotes/${encodeURIComponent(id)}/review`, {
    method: "POST",
    cache: "no-store",
    headers: officerHeaders(true),
    body: JSON.stringify({ decision, reason }),
  });
  const body = await readJSON<ReviewResult & { error?: { code?: string; message?: string } }>(res);
  if (!res.ok) {
    throw new Error(body.error?.message || body.error?.code || `review ${res.status}`);
  }
  return body;
}

export async function compileIndex(date: string) {
  const res = await fetch(`${API_BASE}/v1/admin/compile`, {
    method: "POST",
    cache: "no-store",
    headers: officerHeaders(true),
    body: JSON.stringify({ date }),
  });
  const body = await readJSON<{ status?: string; date?: string; error?: { code?: string; message?: string } }>(res);
  if (!res.ok) {
    throw new Error(body.error?.message || body.error?.code || `compile ${res.status}`);
  }
  return body;
}

export function indicesURL(code: string, frequency: string, from: string, to: string) {
  return `/v1/indices?code=${encodeURIComponent(code)}&frequency=${frequency}&from=${from}&to=${to}`;
}

export const fetchIndices = (code: string, frequency: string, from: string, to: string) =>
  getJSON<IndexSeries>(indicesURL(code, frequency, from, to));

export const fetchMethodology = () => getJSON<Methodology>("/v1/methodology");
export const fetchSample = () => getJSON<SampleInfo>("/v1/sample/current");
export const fetchContributions = (code: string, date: string) =>
  getJSON<{ code: string; date: string; contributions: Contribution[] }>(
    `/v1/indices/${encodeURIComponent(code)}/contributions?date=${date}`,
  );
export const fetchLineage = (code: string, date: string) =>
  getJSON<{ code: string; date: string; quotes: LineageRow[] }>(
    `/v1/indices/${encodeURIComponent(code)}/quotes?date=${date}`,
  );
export const fetchQuotes = (origin: string, dest: string, date: string, status = "ACCEPTED") => {
  const q = new URLSearchParams();
  if (origin) q.set("origin", origin);
  if (dest) q.set("dest", dest);
  if (date) q.set("date", date);
  if (status) q.set("status", status);
  return getJSON<{ quotes: QuoteRow[] }>(`/v1/quotes?${q.toString()}`);
};

export function csvExportHref(month: string) {
  return `${API_BASE}/v1/exports/cpi-airfare.csv?month=${month}`;
}

export type LiveQuote = {
  airline_iata: string;
  flight_key?: string | null;
  is_direct: boolean;
  currency: string;
  base_fare: number;
  taxes: number;
  fuel_surcharge: number;
  airport_fees: number;
  conv_fee: number;
  all_in_cpi: number;
  all_in_consumer: number;
  fare_brand?: string | null;
  warnings?: string[];
};

export type LiveCollect = {
  status?: string;
  job_id?: string;
  cell: { origin: string; dest: string; source: string; cabin: string; require_direct: boolean };
  departure: string;
  source: string;
  mode: string;
  quotes: LiveQuote[];
  http_status?: number | null;
  error?: string | { code?: string; message?: string } | null;
  warnings?: string[];
  note?: string;
  hint?: string;
};

function collectLiveOrigin() {
  const direct = process.env.NEXT_PUBLIC_COLLECT_ORIGIN;
  if (direct && direct.startsWith("http")) {
    return direct.replace(/\/$/, "");
  }
  if (typeof window !== "undefined") {
    const h = window.location.hostname;
    if (h === "localhost" || h === "127.0.0.1") {
      return "http://127.0.0.1:8088";
    }
  }
  return API_BASE;
}

async function readJSON<T>(res: Response): Promise<T> {
  const text = await res.text();
  try {
    return JSON.parse(text) as T;
  } catch {
    const snippet = text.trim().replace(/\s+/g, " ").slice(0, 80);
    throw new Error(
      `Collector returned a non-JSON response (${res.status})${snippet ? `: ${snippet}` : ""}`,
    );
  }
}

function collectErrorMessage(body: LiveCollect | undefined, res: Response): string {
  const e = body?.error;
  if (typeof e === "string" && e) return e;
  if (e && typeof e === "object") {
    return e.message || e.code || "collect failed";
  }
  return `${res.status} ${res.statusText}`.trim();
}

export async function fetchLiveCollect(params: {
  source: string;
  origin: string;
  dest: string;
  mode: "live" | "fixture";
  fallback?: boolean;
  departure?: string;
}): Promise<LiveCollect> {
  const q = new URLSearchParams({
    source: params.source,
    origin: params.origin,
    dest: params.dest,
    mode: params.mode,
  });
  if (params.mode === "live") {
    q.set("fallback", params.fallback === false ? "0" : "1");
  }
  if (params.departure) q.set("departure", params.departure);
  const origin = collectLiveOrigin();
  let res = await fetch(`${origin}/v1/collect/live?${q.toString()}`, {
    cache: "no-store",
    headers: officerHeaders(),
    signal: AbortSignal.timeout(20_000),
  });
  let body = await readJSON<LiveCollect>(res);
  const started = Date.now();
  while (body.status === "RUNNING" && body.job_id && Date.now() - started < 90_000) {
    await new Promise((r) => setTimeout(r, 1500));
    res = await fetch(`${origin}/v1/collect/live?job=${encodeURIComponent(body.job_id)}`, {
      cache: "no-store",
      headers: officerHeaders(),
      signal: AbortSignal.timeout(15_000),
    });
    body = await readJSON<LiveCollect>(res);
  }
  if (body.status === "RUNNING") {
    const err = new Error("live collect timed out") as Error & { payload?: LiveCollect };
    err.payload = body;
    throw err;
  }
  if (body.status === "EXPIRED") {
    const err = new Error("collect job expired — try again") as Error & { payload?: LiveCollect };
    err.payload = body;
    throw err;
  }
  if (!res.ok && body.status !== "RUNNING") {
    const err = new Error(collectErrorMessage(body, res)) as Error & { payload?: LiveCollect };
    err.payload = body;
    throw err;
  }
  if (!Array.isArray(body.quotes)) {
    body.quotes = [];
  }
  return body;
}
