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

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, { cache: "no-store" });
  if (!res.ok) {
    throw new Error(`${path} ${res.status}`);
  }
  return res.json() as Promise<T>;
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

export const METHOD_FOOTER =
  "Jevons elementary, Laspeyres aggregate, DGCA 2025 weights, base 2026-06-01 = 100, CPI price excludes OTA convenience fee.";
