import { Briefcase, Layers, Store } from "lucide-react";
import { useAuth } from "@/features/auth/auth";
import { useI18n } from "@/features/i18n/i18n";
import { cn } from "@/lib/utils";
import type { BusinessChoice } from "@/types";
import { useBusiness } from "./useBusiness";

/** Chooses which business the shared pages show. Hidden from people who have only one. */
export function BusinessSwitcher({
  className,
  compact = false,
}: {
  className?: string;
  compact?: boolean;
}) {
  const { t } = useI18n();
  const { units, selected, setBusiness } = useBusiness();
  const { can, me, setBranchId } = useAuth();
  if (me?.is_owner || units.length < 2) return null;
  const choose = (choice: BusinessChoice) => {
    setBusiness(choice);
    // A branch belongs to one business, so showing both means looking at every branch.
    if (choice === "all" && (can("dashboard.business.view") || can("settings.manage")))
      setBranchId("all");
  };
  const options: { value: BusinessChoice; label: string; icon: typeof Store }[] = [
    { value: "A", label: t.common.shop, icon: Store },
    { value: "B", label: t.common.services, icon: Briefcase },
    { value: "all", label: t.common.all, icon: Layers },
  ];
  return (
    <div
      role="radiogroup"
      aria-label={t.business.switcher}
      className={cn(
        "grid gap-0.5 rounded-[var(--od-radius-sm)] bg-[var(--od-neutral-soft)] p-0.5",
        compact ? "grid-cols-1" : "grid-cols-3",
        className,
      )}
    >
      {options.map((opt) => {
        const Icon = opt.icon;
        const on = opt.value === selected;
        return (
          <button
            key={opt.value}
            type="button"
            role="radio"
            aria-checked={on}
            aria-label={opt.label}
            title={opt.label}
            onClick={() => choose(opt.value)}
            className={cn(
              "od-chip inline-flex w-full min-w-0 items-center justify-center gap-1 truncate px-1 font-medium",
              compact && "px-0",
            )}
          >
            {compact ? (
              <Icon size={14} aria-hidden />
            ) : (
              <span className="truncate">{opt.label}</span>
            )}
          </button>
        );
      })}
    </div>
  );
}
