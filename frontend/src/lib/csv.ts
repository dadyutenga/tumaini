import { getPage } from "@/lib/api";

type Query = Record<string, string | number | boolean | undefined | null>;

/** Downloads every matching page, up to `capPages` hundred-row pages. */
export async function downloadPagedCsv<T>(
  path: string,
  query: Query,
  filename: string,
  header: string[],
  mapRow: (row: T) => unknown[],
  capPages = 20,
) {
  const rows: unknown[][] = [header];
  let page = 1;
  let total = Number.POSITIVE_INFINITY;
  while (rows.length - 1 < total && page <= capPages) {
    const res = await getPage<T>(path, { ...query, page, per_page: 100 });
    total = res.meta.total;
    for (const row of res.data) rows.push(mapRow(row));
    if (res.data.length === 0) break;
    page += 1;
  }
  downloadCsv(filename, rows);
  return { count: rows.length - 1, limited: rows.length - 1 < total };
}

export function downloadCsv(filename: string, rows: unknown[][]) {
  const escape = (value: unknown) => {
    let text = String(value ?? "");
    if (typeof value === "string" && /^[\t\r\n ]*[=+@-]/.test(text)) text = `'${text}`;
    return `"${text.replaceAll('"', '""')}"`;
  };
  const csv = rows.map((row) => row.map(escape).join(",")).join("\r\n");
  const url = URL.createObjectURL(new Blob([csv], { type: "text/csv;charset=utf-8" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 0);
}
