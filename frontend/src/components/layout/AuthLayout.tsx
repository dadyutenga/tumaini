import { APP_NAME } from "@/lib/constants";
import { useI18n } from "@/features/i18n/i18n";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";

export function AuthLayout({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  const brand = `${APP_NAME} (${t.common.businessManagementSystem})`;
  return (
    <main className="grid min-h-screen place-items-center bg-[var(--od-page)] px-4 py-10">
      <div className="w-full max-w-[420px]">
        <div className="mb-6 flex items-center justify-center">
          <Link
            to="/"
            className="od-wordmark text-center text-[16px] font-semibold text-[var(--od-ink)]"
          >
            {brand}
          </Link>
        </div>
        <section className="od-card p-6 sm:p-8">{children}</section>
      </div>
    </main>
  );
}
