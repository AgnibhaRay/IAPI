export type CpiRow = { period: string; index: number };

function monthKey(raw: string): string | null {
  const s = raw.trim().replace(/"/g, "");
  const m = s.match(/^(\d{4})-(\d{2})/);
  return m ? `${m[1]}-${m[2]}` : null;
}

export function parseCpiCsv(text: string): CpiRow[] {
  const lines = text.replace(/^\uFEFF/, "").trim().split(/\r?\n/);
  if (lines.length < 2) return [];
  const header = lines[0].split(",").map((h) => h.trim().toLowerCase().replace(/"/g, ""));
  const periodIdx = header.findIndex((h) => ["period", "month", "date"].includes(h));
  const indexIdx = header.findIndex((h) => ["index", "value", "cpi"].includes(h));
  if (periodIdx < 0 || indexIdx < 0) {
    throw new Error("CSV needs period/month/date and index/value/cpi columns");
  }
  const out: CpiRow[] = [];
  for (const line of lines.slice(1)) {
    if (!line.trim()) continue;
    const cols = line.split(",");
    const period = monthKey(cols[periodIdx] ?? "");
    const index = Number(cols[indexIdx]);
    if (period && Number.isFinite(index)) out.push({ period, index });
  }
  return out;
}
