import { useState } from "react";
import { Download, RotateCcw, Search } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { DataGrid, Field, PageHeader, Pager } from "@/components/shared/kit";
import { useDebounce } from "@/hooks/useDebounce";
import { errorMessage, useGetPage } from "@/hooks/useApi";
import { downloadPagedCsv } from "@/lib/csv";
import { formatDateTime } from "@/lib/formatters";
import { useI18n } from "@/features/i18n/i18n";
import { fmt } from "@/features/i18n/format";

interface Entry {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string | null;
  user_id: string | null;
  user_name?: string | null;
  before?: unknown;
  after?: unknown;
  created_at: string;
}

function summarize(value: unknown): string {
  if (value === null || value === undefined) return "-";
  if (typeof value !== "object") return String(value);
  const pairs = Object.entries(value as Record<string, unknown>).filter(
    ([, v]) => v !== null && v !== undefined && v !== "",
  );
  if (pairs.length === 0) return "-";
  return pairs
    .slice(0, 5)
    .map(([k, v]) => `${k}: ${typeof v === "object" ? JSON.stringify(v) : String(v)}`)
    .join(" · ");
}

export default function Audit({ embedded = false }: { embedded?: boolean }) {
  const { t } = useI18n();
  const [action, setAction] = useState("");
  const [entityType, setEntityType] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [page, setPage] = useState(1);
  const debouncedAction = useDebounce(action, 300);
  const debouncedEntity = useDebounce(entityType, 300);
  const query = useGetPage<Entry>("/audit-logs", {
    action: debouncedAction,
    entity_type: debouncedEntity,
    from,
    to,
    page,
    per_page: 25,
  });
  const rows = query.data?.data ?? [];
  const hasFilters = Boolean(action || entityType || from || to);

  const [saving, setSaving] = useState(false);
  async function exportCsv() {
    setSaving(true);
    try {
      const result = await downloadPagedCsv<Entry>(
        "/audit-logs",
        { action: debouncedAction, entity_type: debouncedEntity, from, to },
        "audit-log.csv",
        [
          t.common.time,
          t.common.user,
          t.common.action,
          t.admin.record,
          t.admin.recordId,
          t.common.oldValue,
          t.common.newValue,
        ],
        (e) => [
          formatDateTime(e.created_at),
          e.user_name ?? e.user_id ?? t.common.system,
          e.action,
          e.entity_type,
          e.entity_id ?? "",
          summarize(e.before),
          summarize(e.after),
        ],
      );
      if (result.limited) toast.message(fmt(t.admin.downloadLimited, { count: result.count }));
    } catch (e) {
      toast.error(errorMessage(e));
    } finally {
      setSaving(false);
    }
  }

  function clearFilters() {
    setAction("");
    setEntityType("");
    setFrom("");
    setTo("");
    setPage(1);
  }

  return (
    <div className="space-y-4">
      {!embedded && <PageHeader title={t.admin.auditLog} description={t.admin.whoDidWhatAndWhen} />}

      <div className="flex w-full flex-col gap-3 rounded-[var(--od-radius)] border border-[var(--od-border)] bg-[var(--od-surface)] p-3 shadow-[var(--od-shadow)] lg:flex-row lg:flex-wrap lg:items-end">
        <Field label={t.common.action} className="min-w-[11rem] flex-1">
          <div className="relative">
            <Search
              size={14}
              className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--od-ink-muted)]"
            />
            <Input
              aria-label={t.admin.filterByAction}
              className="pl-9 shadow-none"
              placeholder={t.admin.eGSaleCreate}
              value={action}
              onChange={(e) => {
                setAction(e.target.value);
                setPage(1);
              }}
            />
          </div>
        </Field>
        <Field label={t.admin.moduleRecord} className="min-w-[11rem] flex-1">
          <Input
            aria-label={t.admin.filterByModule}
            className="shadow-none"
            placeholder={t.admin.eGSaleSvcProject}
            value={entityType}
            onChange={(e) => {
              setEntityType(e.target.value);
              setPage(1);
            }}
          />
        </Field>
        <div className="grid w-full grid-cols-1 gap-3 sm:grid-cols-2 lg:flex lg:w-auto">
          <Field label={t.common.from} className="lg:w-40">
            <Input
              type="date"
              aria-label={t.common.fromDate}
              className="min-w-0 shadow-none"
              value={from}
              onChange={(e) => {
                setFrom(e.target.value);
                setPage(1);
              }}
            />
          </Field>
          <Field label={t.common.to} className="lg:w-40">
            <Input
              type="date"
              aria-label={t.common.toDate}
              className="min-w-0 shadow-none"
              value={to}
              onChange={(e) => {
                setTo(e.target.value);
                setPage(1);
              }}
            />
          </Field>
        </div>
        <div className="flex items-center justify-end gap-2 lg:ml-auto">
          {hasFilters && (
            <Button variant="ghost" size="sm" className="h-9" onClick={clearFilters}>
              <RotateCcw size={13} /> {t.common.clear}
            </Button>
          )}
          <Button
            variant="outline"
            size="sm"
            className="h-9"
            disabled={saving || rows.length === 0}
            onClick={() => void exportCsv()}
          >
            <Download size={14} /> {saving ? t.admin.preparingDownload : t.common.exportCsv}
          </Button>
        </div>
      </div>

      <DataGrid
        rows={rows}
        loading={query.isLoading}
        rowKey={(e) => e.id}
        empty={t.admin.noActivityRecorded}
        columns={[
          {
            header: t.common.time,
            cell: (e) => (
              <span className="od-tabular text-xs text-[var(--od-ink-secondary)]">
                {formatDateTime(e.created_at)}
              </span>
            ),
          },
          {
            header: t.common.user,
            cell: (e) => (
              <span className="font-medium text-[var(--od-ink)]">
                {e.user_name ?? e.user_id?.slice(0, 8) ?? t.common.system}
              </span>
            ),
          },
          {
            header: t.common.action,
            cell: (e) => (
              <code className="od-mono rounded-md border border-[var(--od-border)] bg-[var(--od-surface-subtle)] px-1.5 py-0.5 text-xs text-[var(--od-ink)]">
                {e.action}
              </code>
            ),
          },
          {
            header: t.admin.record,
            cell: (e) => (
              <span className="text-[var(--od-ink)]">
                {e.entity_type}
                {e.entity_id && (
                  <code className="od-mono ml-1.5 text-xs text-[var(--od-ink-muted)]">
                    #{e.entity_id.slice(0, 8)}
                  </code>
                )}
              </span>
            ),
          },
          {
            header: t.common.oldValue,
            cell: (e) => summarize(e.before),
            className: "max-w-xs whitespace-normal text-xs text-[var(--od-ink-muted)]",
          },
          {
            header: t.common.newValue,
            cell: (e) => summarize(e.after),
            className: "max-w-xs whitespace-normal text-xs text-[var(--od-ink-secondary)]",
          },
        ]}
      />
      <Pager meta={query.data?.meta} onPage={setPage} />
    </div>
  );
}
