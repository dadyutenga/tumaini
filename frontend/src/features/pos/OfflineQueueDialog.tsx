import { useState } from "react";
import { RefreshCw, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { ConfirmDialog } from "@/components/shared/Display";
import { useI18n } from "@/features/i18n/i18n";
import { formatDateTime, formatMoney } from "@/lib/formatters";
import { cn } from "@/lib/utils";
import type { OfflineSale } from "./offline";

/** The sales on this device that have not been sent yet, and why. */
export function OfflineQueueDialog({
  open,
  onOpenChange,
  queue,
  online,
  syncing,
  onSend,
  onRemove,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  queue: OfflineSale[];
  online: boolean;
  syncing: boolean;
  onSend: () => void;
  onRemove: (key: string) => void;
}) {
  const { t } = useI18n();
  const [removing, setRemoving] = useState<string | null>(null);
  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{t.pos.queueTitle}</DialogTitle>
            <DialogDescription>{t.pos.queueHint}</DialogDescription>
          </DialogHeader>
          <ul className="max-h-[50vh] divide-y divide-[var(--od-border)] overflow-y-auto rounded-xl border border-[var(--od-border)]">
            {queue.map((sale) => (
              <li key={sale.idempotencyKey} className="flex items-start gap-3 px-4 py-3">
                <div className="min-w-0 flex-1 space-y-0.5">
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <span className="text-[13px] text-[var(--od-ink-secondary)]">
                      {formatDateTime(sale.createdAt)}
                    </span>
                    <span className="od-tabular text-[14px] font-semibold text-[var(--od-ink)]">
                      {formatMoney(sale.total)}
                    </span>
                  </div>
                  <p
                    className={cn(
                      "text-[12px]",
                      sale.state === "refused"
                        ? "font-medium text-[var(--od-bad)]"
                        : sale.state === "day_closed"
                          ? "text-[var(--od-warning)]"
                          : "text-[var(--od-ink-muted)]",
                    )}
                  >
                    {sale.state === "refused"
                      ? `${t.pos.refused}: ${sale.message ?? ""}`
                      : sale.state === "day_closed"
                        ? t.pos.dayClosedWaiting
                        : t.pos.waitingToSend}
                  </p>
                </div>
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  aria-label={t.common.delete}
                  className="h-8 w-8 shrink-0 text-[var(--od-bad)] hover:text-[var(--od-bad)]"
                  onClick={() => setRemoving(sale.idempotencyKey)}
                >
                  <Trash2 size={14} aria-hidden />
                </Button>
              </li>
            ))}
          </ul>
          <DialogFooter>
            <Button variant="outline" onClick={() => onOpenChange(false)}>
              {t.common.close}
            </Button>
            <Button disabled={!online || syncing || queue.length === 0} onClick={onSend}>
              <RefreshCw size={14} aria-hidden className={syncing ? "animate-spin" : undefined} />{" "}
              {t.pos.sendNow}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <ConfirmDialog
        open={removing !== null}
        onOpenChange={(o) => !o && setRemoving(null)}
        title={t.pos.removeQueuedTitle}
        description={t.pos.removeQueuedHint}
        confirmLabel={t.common.delete}
        destructive
        onConfirm={() => {
          if (removing) onRemove(removing);
          setRemoving(null);
        }}
      />
    </>
  );
}
