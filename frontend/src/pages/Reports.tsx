import { useMemo, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import {
  Activity,
  AlertTriangle,
  Archive,
  ArrowLeft,
  ArrowLeftRight,
  ArrowUpRight,
  BadgeDollarSign,
  Banknote,
  BarChart3,
  Boxes,
  Briefcase,
  Building2,
  CreditCard,
  Download,
  FolderKanban,
  HandCoins,
  Landmark,
  LayoutGrid,
  LineChart,
  MapPin,
  Minus,
  Package,
  PenTool,
  Percent,
  PieChart,
  Printer,
  Receipt,
  Scale,
  ShoppingBag,
  Truck,
  User,
  Users,
  Wallet,
  type LucideIcon,
} from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { BarChartView, IncomeExpenseChart, LineChartView } from "@/components/shared/Charts";
import { ChartCard, StatCard } from "@/components/shared/Display";
import { DataGrid, Field, NativeSelect, PageHeader, SegmentedChips } from "@/components/shared/kit";
import { useAuth } from "@/features/auth/auth";
import { useBusiness } from "@/features/business/useBusiness";
import { errorMessage, useGet } from "@/hooks/useApi";
import { download } from "@/lib/api";
import { formatMoney, toNumber } from "@/lib/formatters";
import { useI18n } from "@/features/i18n/i18n";
import { fmt } from "@/features/i18n/format";
import type { Translations } from "@/features/i18n/i18n";

interface Catalogue {
  path: string;
  label: string;
  group: string;
  permission: ("reports.operations.view" | "reports.business.view")[];
  dated?: boolean;
  amountKeys: string[];
  labelKey?: string;
  chartType?: "bar" | "line";
}

const OPS: Catalogue["permission"] = ["reports.operations.view", "reports.business.view"];
const BIZ: Catalogue["permission"] = ["reports.business.view"];

const catalogueFor = (t: Translations): Catalogue[] => [
  {
    group: t.common.sales,
    label: t.reports.salesSummary,
    path: "/reports/sales/summary",
    permission: OPS,
    dated: true,
    amountKeys: ["net_sales", "gross_sales", "total"],
    chartType: "line",
  },
  {
    group: t.common.sales,
    label: t.reports.byProduct,
    path: "/reports/sales/by-product",
    permission: OPS,
    dated: true,
    amountKeys: ["net_sales", "gross_sales", "total", "qty"],
  },
  {
    group: t.common.sales,
    label: t.reports.byCategory,
    path: "/reports/sales/by-category",
    permission: OPS,
    dated: true,
    amountKeys: ["net_sales", "gross_sales", "total"],
  },
  {
    group: t.common.sales,
    label: t.reports.byCashier,
    path: "/reports/sales/by-cashier",
    permission: OPS,
    dated: true,
    amountKeys: ["net_sales", "gross_sales", "total"],
  },
  {
    group: t.common.sales,
    label: t.reports.byCustomer,
    path: "/reports/sales/by-customer",
    permission: OPS,
    dated: true,
    amountKeys: ["net_sales", "gross_sales", "total"],
  },
  {
    group: t.common.sales,
    label: t.reports.byPaymentMethod,
    path: "/reports/sales/by-payment-method",
    permission: OPS,
    dated: true,
    amountKeys: ["net", "amount_in"],
  },
  {
    group: t.reports.groupProfitLoss,
    label: t.reports.profitAndLoss,
    path: "/reports/profit-loss",
    permission: BIZ,
    dated: true,
    amountKeys: ["amount"],
    labelKey: "name",
  },
  {
    group: t.reports.cashFlowFinance,
    label: t.reports.cashFlow,
    path: "/reports/cash-flow",
    permission: BIZ,
    dated: true,
    amountKeys: ["closing", "money_in", "net"],
    chartType: "line",
  },
  {
    group: t.reports.cashFlowFinance,
    label: t.reports.balanceSheet,
    path: "/reports/balance-sheet",
    permission: BIZ,
    amountKeys: ["amount"],
    labelKey: "name",
  },
  {
    group: t.reports.cashFlowFinance,
    label: t.common.tax,
    path: "/reports/tax",
    permission: BIZ,
    dated: true,
    amountKeys: ["net_tax", "output_tax", "taxable_sales"],
    chartType: "line",
  },
  {
    group: t.reports.groupProjects,
    label: t.reports.projectProfit,
    path: "/reports/projects",
    permission: OPS,
    dated: true,
    amountKeys: ["profit", "total_price", "paid"],
    labelKey: "client_name",
  },
  {
    group: t.reports.groupProjects,
    label: t.common.designJobs,
    path: "/reports/design-jobs",
    permission: OPS,
    dated: true,
    amountKeys: ["profit", "income", "jobs"],
    labelKey: "designer",
  },
  {
    group: t.common.expenses,
    label: t.common.expenses,
    path: "/reports/expenses",
    permission: BIZ,
    dated: true,
    amountKeys: ["amount", "paid"],
  },
  {
    group: t.common.stock,
    label: t.reports.stockOnHand,
    path: "/reports/inventory/on-hand",
    permission: OPS,
    amountKeys: ["value", "qty_on_hand"],
    labelKey: "product",
  },
  {
    group: t.common.stock,
    label: t.reports.stockValuation,
    path: "/reports/inventory/valuation",
    permission: BIZ,
    amountKeys: ["value", "qty_on_hand"],
  },
  {
    group: t.common.stock,
    label: t.common.movements,
    path: "/reports/inventory/movements",
    permission: OPS,
    dated: true,
    amountKeys: ["value", "qty"],
    chartType: "line",
  },
  {
    group: t.common.stock,
    label: t.common.lowStock,
    path: "/reports/inventory/low-stock",
    permission: OPS,
    amountKeys: ["suggested_qty", "qty_on_hand"],
    labelKey: "product",
  },
  {
    group: t.common.stock,
    label: t.reports.deadStock,
    path: "/reports/inventory/dead-stock",
    permission: OPS,
    amountKeys: ["value", "qty_on_hand"],
    labelKey: "product",
  },
  {
    group: t.common.stock,
    label: t.reports.lossesAndAdjustments,
    path: "/reports/inventory/losses",
    permission: OPS,
    dated: true,
    amountKeys: ["value", "qty"],
    labelKey: "product",
  },
  {
    group: t.common.stock,
    label: t.reports.purchases,
    path: "/reports/purchases",
    permission: OPS,
    dated: true,
    amountKeys: ["total", "amount", "qty"],
  },
  {
    group: t.common.debts,
    label: t.reports.customerDebts,
    path: "/reports/customer-debt",
    permission: OPS,
    amountKeys: ["balance", "overdue"],
    labelKey: "customer",
  },
  {
    group: t.common.debts,
    label: t.reports.supplierDebts,
    path: "/reports/supplier-debt",
    permission: OPS,
    amountKeys: ["balance", "overdue"],
    labelKey: "supplier",
  },
  {
    group: t.reports.groupStaff,
    label: t.reports.payrollSummary,
    path: "/reports/payroll/summary",
    permission: BIZ,
    dated: true,
    amountKeys: ["net", "gross", "paid"],
    labelKey: "run",
  },
  {
    group: t.reports.groupStaff,
    label: t.common.deductions,
    path: "/reports/payroll/deductions",
    permission: BIZ,
    dated: true,
    amountKeys: ["amount"],
    labelKey: "label",
  },
  {
    group: t.reports.groupStaff,
    label: t.reports.staffAdvancesLoans,
    path: "/reports/payroll/loans",
    permission: BIZ,
    amountKeys: ["balance", "principal"],
    labelKey: "employee",
  },
  {
    group: t.reports.groupStaff,
    label: t.reports.staffPerformance,
    path: "/reports/staff-performance",
    permission: BIZ,
    dated: true,
    amountKeys: ["net_sales", "commission", "sales_count"],
    labelKey: "employee",
  },
  {
    group: t.reports.groupStaff,
    label: t.reports.locationComparison,
    path: "/reports/branches",
    permission: BIZ,
    dated: true,
    amountKeys: ["net_profit", "net_sales", "sales", "total"],
  },
];

interface Table {
  title: string;
  subtitle?: string;
  columns: { key: string; label: string }[];
  rows: Record<string, unknown>[];
  totals?: Record<string, unknown>;
  businesses?: {
    shop: { income: string; cost_of_goods: string; profit: string };
    services: { income: string; direct_costs: string; profit: string };
    shared: { other_income: string; operating_expenses: string };
    total: { income: string; expenses: string; net_profit: string };
  };
  previous?: {
    net_profit?: string;
    income?: string;
    expenses?: string;
    from?: string;
    to?: string;
  };
  change?: { net_profit?: string; net_profit_pct?: string | null };
}

const moneyKey =
  /(sales|amount|total|cost|profit|balance|value|price|tax|discount|returns|net|gross|due|paid|expense|current|overdue|d\d+_\d+|over_\d+)/i;
const countKey = /(count|invoices|qty|quantity|days|level|units)/i;

interface Brief {
  profit?: { net_profit: string; change_pct?: string | null };
  cash?: { total: string };
  stock?: { low_stock_count: number | string; value?: string };
  outstanding?: {
    customers_owe?: string;
    clients_owe?: string;
    we_owe_suppliers?: string;
    we_owe_contractors?: string;
    salaries_due?: string;
  };
  income_vs_expenses?: { date: string; income: string; expenses: string }[];
  projects_by_stage?: { stage: string; count: number; late: number }[];
  overdue_tasks?: { id: string; title: string }[];
  renewals_due?: { id: string; item: string; client_name: string; days_left: number }[];
  pending_approvals?: { count: number };
}

function recordPath(report: string, row: Record<string, unknown>) {
  if (row.__total) return null;
  const id = typeof row.id === "string" ? row.id : null;
  const product = typeof row.product_id === "string" ? row.product_id : null;
  const employee = typeof row.employee_id === "string" ? row.employee_id : null;
  if (report === "/reports/projects" && id) return `/projects/${id}`;
  if (report === "/reports/customer-debt" && id) return `/customers/${id}`;
  if (report === "/reports/staff-performance" && id) return `/employees/${id}`;
  if (report === "/reports/payroll/loans" && employee) return `/employees/${employee}`;
  if (
    (report === "/reports/inventory/on-hand" ||
      report === "/reports/inventory/low-stock" ||
      report === "/reports/inventory/dead-stock" ||
      report === "/reports/inventory/losses") &&
    product
  ) {
    return `/products/${product}`;
  }
  return null;
}

function cell(key: string, value: unknown) {
  if (value === null || value === undefined || value === "") return "-";
  const text = String(value);
  if (typeof value === "string" && /^-?\d+(\.\d+)?$/.test(text)) {
    if (countKey.test(key)) return String(toNumber(text));
    if (moneyKey.test(key) && !/margin|pct|percent/i.test(key)) return formatMoney(text);
  }
  return text;
}

const REPORT_ICON: Record<string, LucideIcon> = {
  "/reports/sales/summary": LineChart,
  "/reports/sales/by-product": Package,
  "/reports/sales/by-category": LayoutGrid,
  "/reports/sales/by-cashier": User,
  "/reports/sales/by-customer": Users,
  "/reports/sales/by-payment-method": CreditCard,
  "/reports/profit-loss": PieChart,
  "/reports/cash-flow": ArrowLeftRight,
  "/reports/balance-sheet": Scale,
  "/reports/tax": Percent,
  "/reports/projects": FolderKanban,
  "/reports/design-jobs": PenTool,
  "/reports/expenses": Receipt,
  "/reports/inventory/on-hand": Boxes,
  "/reports/inventory/valuation": BadgeDollarSign,
  "/reports/inventory/movements": Activity,
  "/reports/inventory/low-stock": AlertTriangle,
  "/reports/inventory/dead-stock": Archive,
  "/reports/inventory/losses": Minus,
  "/reports/purchases": Truck,
  "/reports/customer-debt": HandCoins,
  "/reports/supplier-debt": Building2,
  "/reports/payroll/summary": Banknote,
  "/reports/payroll/deductions": Minus,
  "/reports/payroll/loans": Landmark,
  "/reports/staff-performance": Activity,
  "/reports/branches": MapPin,
};

function groupLook(group: string, t: Translations) {
  if (group === t.common.sales)
    return {
      purpose: t.reports.purposeSales,
      tone: "var(--od-series-2)",
      Icon: ShoppingBag,
      bars: [5, 8, 6, 10, 9, 13, 11, 15],
    };
  if (group === t.reports.groupProfitLoss)
    return {
      purpose: t.reports.purposeProfit,
      tone: "var(--od-series-1)",
      Icon: PieChart,
      bars: [9, 7, 11, 8, 12, 10, 14],
    };
  if (group === t.reports.cashFlowFinance)
    return {
      purpose: t.reports.purposeCash,
      tone: "var(--od-series-5)",
      Icon: Wallet,
      bars: [6, 9, 8, 7, 11, 10, 13, 12],
    };
  if (group === t.common.expenses)
    return {
      purpose: t.reports.purposeExpenses,
      tone: "var(--od-series-4)",
      Icon: Receipt,
      bars: [4, 6, 8, 7, 10, 9, 12],
    };
  if (group === t.common.stock)
    return {
      purpose: t.reports.purposeStock,
      tone: "var(--od-series-8)",
      Icon: Boxes,
      bars: [14, 13, 11, 10, 8, 7, 6, 5],
    };
  if (group === t.common.debts)
    return {
      purpose: t.reports.purposeDebts,
      tone: "var(--od-series-3)",
      Icon: HandCoins,
      bars: [12, 10, 11, 8, 9, 6, 7],
    };
  if (group === t.reports.groupProjects)
    return {
      purpose: t.reports.purposeProjects,
      tone: "var(--od-series-6)",
      Icon: Briefcase,
      bars: [3, 6, 5, 9, 8, 12, 10],
    };
  if (group === t.reports.groupStaff)
    return {
      purpose: t.reports.purposeStaff,
      tone: "var(--od-series-7)",
      Icon: Users,
      bars: [4, 7, 6, 9, 8, 11, 13],
    };
  return {
    purpose: "",
    tone: "var(--od-accent)",
    Icon: BarChart3,
    bars: [6, 8, 7, 10, 9],
  };
}

function GroupSpark({ bars, tone }: { bars: number[]; tone: string }) {
  const max = Math.max(...bars, 1);
  const w = bars.length * 14;
  return (
    <svg viewBox={`0 0 ${w} 36`} className="h-9 w-full" aria-hidden>
      {bars.map((bar, i) => {
        const h = Math.max(4, (bar / max) * 32);
        return (
          <rect
            key={i}
            x={i * 14 + 2}
            y={34 - h}
            width={8}
            height={h}
            rx={2}
            fill={tone}
            opacity={0.35 + (i / bars.length) * 0.55}
          />
        );
      })}
    </svg>
  );
}

function Briefing({ onOpen, canBrief }: { onOpen: (path: string) => void; canBrief: boolean }) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const { selected } = useBusiness();
  const business = selected === "A" ? "shop" : selected === "B" ? "services" : "all";
  const dash = useGet<Brief>("/dashboard", { period: "month", business }, { enabled: canBrief });
  const d = dash.data;

  const owed = toNumber(d?.outstanding?.customers_owe) + toNumber(d?.outstanding?.clients_owe);
  const owe =
    toNumber(d?.outstanding?.we_owe_suppliers) +
    toNumber(d?.outstanding?.we_owe_contractors) +
    toNumber(d?.outstanding?.salaries_due);
  const profit = d?.profit?.net_profit;
  const profitChange = d?.profit?.change_pct;

  const actions: { key: string; text: string; go: () => void }[] = [];
  const approvals = d?.pending_approvals?.count ?? 0;
  if (approvals > 0) {
    actions.push({
      key: "approvals",
      text: fmt(t.reports.approvalsWaiting, { count: approvals }),
      go: () => navigate("/approvals"),
    });
  }
  const lateTasks = d?.overdue_tasks?.length ?? 0;
  if (lateTasks > 0) {
    actions.push({
      key: "tasks",
      text: fmt(t.reports.overdueTasks, { count: lateTasks }),
      go: () => navigate("/service-tasks"),
    });
  }
  const renewals = d?.renewals_due?.length ?? 0;
  if (renewals > 0) {
    actions.push({
      key: "renewals",
      text: fmt(t.reports.renewalsDue, { count: renewals }),
      go: () => navigate("/renewals"),
    });
  }
  const low = toNumber(d?.stock?.low_stock_count);
  if (low > 0) {
    actions.push({
      key: "stock",
      text: fmt(t.reports.lowStockNow, { count: low }),
      go: () => onOpen("/reports/inventory/low-stock"),
    });
  }
  if (owed > 0) {
    actions.push({
      key: "customers",
      text: fmt(t.reports.customersOwe, { amount: formatMoney(owed) }),
      go: () => onOpen("/reports/customer-debt"),
    });
  }
  const supplierDue = toNumber(d?.outstanding?.we_owe_suppliers);
  if (supplierDue > 0) {
    actions.push({
      key: "suppliers",
      text: fmt(t.reports.suppliersOwe, { amount: formatMoney(supplierDue) }),
      go: () => onOpen("/reports/supplier-debt"),
    });
  }
  const salaries = toNumber(d?.outstanding?.salaries_due);
  if (salaries > 0) {
    actions.push({
      key: "pay",
      text: fmt(t.reports.salariesDue, { amount: formatMoney(salaries) }),
      go: () => onOpen("/reports/payroll/summary"),
    });
  }

  const chart = (d?.income_vs_expenses ?? []).map((pt) => ({
    date: pt.date,
    name: pt.date.slice(5),
    income: toNumber(pt.income),
    expenses: toNumber(pt.expenses),
  }));
  const stages = d?.projects_by_stage ?? [];
  const maxStage = Math.max(1, ...stages.map((s) => Number(s.count) || 0));

  if (!canBrief) return null;

  return (
    <div className="space-y-4">
      <div>
        <h2 className="od-card-title text-[var(--od-ink)]">{t.reports.briefing}</h2>
        <p className="od-caption mt-1">{t.reports.briefingLead}</p>
      </div>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          label={t.common.netProfit}
          value={profit ? formatMoney(profit) : "—"}
          trend={
            profitChange
              ? `${toNumber(profitChange) > 0 ? "+" : ""}${toNumber(profitChange).toFixed(1)}%`
              : undefined
          }
          tone={profit && toNumber(profit) < 0 ? "bad" : "good"}
        />
        <StatCard label={t.reports.cashNow} value={formatMoney(d?.cash?.total ?? "0")} />
        <StatCard
          label={t.reports.owedToYou}
          value={formatMoney(owed)}
          tone={owed > 0 ? "bad" : "neutral"}
        />
        <StatCard
          label={t.reports.youOwe}
          value={formatMoney(owe)}
          tone={owe > 0 ? "bad" : "neutral"}
        />
      </div>
      {d?.stock?.value !== undefined && (
        <p className="text-[13px] text-[var(--od-ink-secondary)]">
          {t.reports.stockTiedUp}: <span className="od-tabular">{formatMoney(d.stock.value)}</span>
          {low > 0 ? ` · ${fmt(t.reports.lowStockNow, { count: low })}` : ""}
        </p>
      )}
      <div className="grid gap-4 lg:grid-cols-5">
        <section className="od-card p-4 lg:col-span-2">
          <h3 className="od-card-title text-[var(--od-ink)]">{t.reports.needsAttention}</h3>
          {actions.length === 0 ? (
            <p className="mt-3 text-[13px] text-[var(--od-ink-muted)]">
              {t.reports.nothingWaiting}
            </p>
          ) : (
            <ul className="mt-3 space-y-1">
              {actions.map((a) => (
                <li key={a.key}>
                  <button
                    type="button"
                    onClick={a.go}
                    className="flex w-full items-center justify-between gap-3 rounded-lg px-2 py-2 text-left text-[13px] text-[var(--od-ink)] transition hover:bg-[var(--od-surface-subtle)]"
                  >
                    <span>{a.text}</span>
                    <ArrowUpRight size={14} className="shrink-0 text-[var(--od-ink-muted)]" />
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
        <section className="od-card p-4 lg:col-span-3">
          <h3 className="od-card-title mb-2 text-[var(--od-ink)]">{t.reports.followTheMoney}</h3>
          {chart.length > 0 ? (
            <IncomeExpenseChart data={chart} />
          ) : (
            <p className="text-[13px] text-[var(--od-ink-muted)]">
              {t.reports.noAmountsToChartFor}
            </p>
          )}
        </section>
      </div>
      {stages.length > 0 && (
        <section className="od-card p-4">
          <h3 className="od-card-title text-[var(--od-ink)]">{t.reports.stageOfWork}</h3>
          <ul className="mt-3 space-y-2">
            {stages.map((s) => (
              <li key={s.stage}>
                <div className="mb-1 flex items-center justify-between text-[13px]">
                  <span className="text-[var(--od-ink)]">{s.stage}</span>
                  <span className="od-tabular text-[var(--od-ink-muted)]">
                    {s.count}
                    {Number(s.late) > 0 ? ` · ${fmt(t.reports.lateStages, { count: s.late })}` : ""}
                  </span>
                </div>
                <div className="h-1.5 overflow-hidden rounded-full bg-[var(--od-surface-subtle)]">
                  <div
                    className="h-full rounded-full bg-[var(--od-accent)]"
                    style={{ width: `${Math.max(8, (Number(s.count) / maxStage) * 100)}%` }}
                  />
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

export default function Reports() {
  const { t, locale } = useI18n();
  const { can, canAny } = useAuth();
  const canBrief = canAny("dashboard.business.view", "dashboard.operations.view");
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const available = useMemo(
    () => catalogueFor(t).filter((r) => canAny(...r.permission)),
    [canAny, t],
  );
  const selectedPath = params.get("path") ?? "";
  const current = available.find((r) => r.path === selectedPath) ?? null;

  const month = new Date();
  const first = new Date(month.getFullYear(), month.getMonth(), 1).toLocaleDateString("en-CA");
  const [from, setFrom] = useState(first);
  const [to, setTo] = useState(new Date().toLocaleDateString("en-CA"));
  const [business, setBusiness] = useState<"all" | "shop" | "services">("all");
  const [compare, setCompare] = useState(true);

  const isPL = current?.path === "/reports/profit-loss";
  const query = current?.dated
    ? {
        from,
        to,
        ...(isPL ? { business, compare: compare ? "previous" : undefined } : {}),
      }
    : undefined;

  const report = useGet<Table>(current?.path ?? "", query, { enabled: !!current });
  const groups = [...new Set(available.map((r) => r.group))];

  const openReport = (p: string) => setParams({ path: p });
  const closeReport = () => setParams({});

  const save = (format: string) =>
    download(current!.path, { ...query, format }, `${current!.label}.${format}`).catch((e) =>
      toast.error(errorMessage(e)),
    );

  // The API names its columns in English; show our wording for the ones we know in other languages.
  const columns = useMemo(() => {
    const names = t.reports.columns as Record<string, string>;
    return (report.data?.columns ?? []).map((c) => ({
      ...c,
      label:
        locale !== "en" && Object.prototype.hasOwnProperty.call(names, c.key)
          ? names[c.key]
          : c.label,
    }));
  }, [report.data?.columns, t, locale]);
  const rows = useMemo(() => report.data?.rows ?? [], [report.data?.rows]);

  const chartConfig = useMemo(() => {
    if (!current || !report.data) {
      return { kind: "bar" as const, data: [] as { name: string; value: number }[], subtitle: "" };
    }
    // Profit & Loss: chart Business A, Business B, Operating expenses, and Net profit (plus previous when comparing).
    if (isPL && report.data.businesses) {
      const b = report.data.businesses;
      const items = [
        { name: t.reports.shopIncome, value: toNumber(b.shop.income) },
        { name: t.reports.servicesIncome, value: toNumber(b.services.income) },
        { name: t.reports.operatingExp, value: toNumber(b.shared.operating_expenses) },
        { name: t.common.netProfit, value: toNumber(b.total.net_profit) },
      ];
      if (compare && report.data.previous?.net_profit !== undefined) {
        items.push({
          name: t.reports.prevNetProfit,
          value: toNumber(report.data.previous.net_profit),
        });
      }
      const hasAny = items.some((i) => i.value !== 0);
      return {
        kind: "bar" as const,
        data: hasAny ? items : [],
        subtitle:
          compare && report.data.previous?.net_profit !== undefined
            ? fmt(t.reports.previousNetProfit, {
                net_profit: formatMoney(report.data.previous.net_profit),
              })
            : t.reports.shopServicesExpensesAndNet,
      };
    }

    if (columns.length < 2 || rows.length === 0) {
      return { kind: "bar" as const, data: [] as { name: string; value: number }[], subtitle: "" };
    }

    const colKeys = new Set(columns.map((c) => c.key));
    const labelCol =
      current.labelKey && colKeys.has(current.labelKey) ? current.labelKey : columns[0].key;

    // Pick the first explicit amount key still present in columns (respecting backend stripCost).
    let amountCol = columns.find((c) => current.amountKeys.includes(c.key) && c.key !== labelCol);
    if (!amountCol) {
      // Fallback: prefer money-like numeric columns over id/count columns.
      const numericCols = columns.filter(
        (c) =>
          c.key !== labelCol &&
          !/(_id|^id$)/i.test(c.key) &&
          rows.some((r) => {
            const v = r[c.key];
            return typeof v === "number" || (typeof v === "string" && /^-?\d+(\.\d+)?$/.test(v));
          }),
      );
      amountCol =
        numericCols.find((c) => moneyKey.test(c.key) && !countKey.test(c.key)) ?? numericCols[0];
    }
    if (!amountCol) {
      return { kind: "bar" as const, data: [] as { name: string; value: number }[], subtitle: "" };
    }

    const looksLikeDates =
      current.chartType === "line" ||
      /^(date|day|month|period)/i.test(labelCol) ||
      rows.every((r) => /^\d{4}-\d{2}/.test(String(r[labelCol] ?? "")));

    const mapped = rows.map((r) => {
      const rawLabel = String(r[labelCol] ?? "-");
      return {
        name: looksLikeDates ? rawLabel.slice(0, 10) : rawLabel.slice(0, 22),
        value: toNumber(r[amountCol.key]),
      };
    });

    if (mapped.every((pt) => pt.value === 0)) {
      return { kind: "bar" as const, data: [] as { name: string; value: number }[], subtitle: "" };
    }

    if (looksLikeDates) {
      return {
        kind: "line" as const,
        data: mapped,
        subtitle: amountCol.label,
      };
    }

    const top10 = [...mapped].sort((a, b) => Math.abs(b.value) - Math.abs(a.value)).slice(0, 10);
    return {
      kind: "bar" as const,
      data: top10,
      subtitle:
        rows.length > 10
          ? fmt(t.reports.top10By, { label: amountCol.label })
          : fmt(t.reports.by, { label: amountCol.label }),
    };
  }, [columns, compare, current, isPL, report.data, rows, t]);

  if (available.length === 0) {
    return <PageHeader title={t.common.reports} description={t.reports.youDoNotHaveAccess} />;
  }

  // SRS Section 10: Reports Home with grouped cards.
  if (!current) {
    return (
      <div className="space-y-6">
        <PageHeader title={t.common.reports} description={t.reports.briefingLead} />
        <Briefing onOpen={openReport} canBrief={canBrief} />
        <div>
          <h2 className="od-card-title mb-3 text-[var(--od-ink)]">{t.reports.reportsLibrary}</h2>
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {groups.map((g) => {
              const items = available.filter((r) => r.group === g);
              const look = groupLook(g, t);
              const Mark = look.Icon;
              return (
                <section key={g} className="od-card overflow-hidden">
                  <div
                    className="border-b border-[var(--od-border)] px-4 pb-3 pt-4"
                    style={{
                      background: `linear-gradient(180deg, color-mix(in srgb, ${look.tone} 14%, transparent), transparent)`,
                    }}
                  >
                    <div className="mb-2 flex items-center justify-between gap-2">
                      <h3 className="od-card-title flex items-center gap-2 text-[var(--od-ink)]">
                        <span
                          className="grid h-8 w-8 place-items-center rounded-lg text-[var(--od-ink)]"
                          style={{
                            background: `color-mix(in srgb, ${look.tone} 22%, var(--od-surface))`,
                            color: look.tone,
                          }}
                        >
                          <Mark size={16} />
                        </span>
                        {g}
                      </h3>
                      <Badge variant="secondary" className="od-tabular text-[11px]">
                        {items.length}
                      </Badge>
                    </div>
                    {look.purpose && (
                      <p className="mb-2 text-[12px] leading-snug text-[var(--od-ink-muted)]">
                        {look.purpose}
                      </p>
                    )}
                    <GroupSpark bars={look.bars} tone={look.tone} />
                  </div>
                  <ul className="grid gap-1 p-3 sm:grid-cols-2">
                    {items.map((r) => {
                      const Icon = REPORT_ICON[r.path] ?? BarChart3;
                      return (
                        <li key={r.path}>
                          <button
                            type="button"
                            onClick={() => openReport(r.path)}
                            className="flex h-full w-full items-center gap-2 rounded-lg px-2 py-2 text-left text-[13px] text-[var(--od-ink)] transition hover:bg-[var(--od-surface-subtle)]"
                          >
                            <span
                              className="grid h-7 w-7 shrink-0 place-items-center rounded-md"
                              style={{
                                background: `color-mix(in srgb, ${look.tone} 16%, var(--od-surface-subtle))`,
                                color: look.tone,
                              }}
                            >
                              <Icon size={14} />
                            </span>
                            <span className="min-w-0 truncate">{r.label}</span>
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                </section>
              );
            })}
          </div>
        </div>
      </div>
    );
  }

  const netPct = report.data?.change?.net_profit_pct
    ? toNumber(report.data.change.net_profit_pct)
    : null;

  return (
    <div className="space-y-6">
      <PageHeader
        title={current.label}
        description={report.data?.subtitle ?? t.reports.filterReviewPrintOrExport}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="outline" size="sm" onClick={closeReport}>
              <ArrowLeft size={14} /> {t.reports.allReports}
            </Button>
            <Button variant="outline" size="sm" onClick={() => window.print()}>
              <Printer size={14} /> {t.common.print}
            </Button>
            {can("reports.export") &&
              ["csv", "xlsx", "pdf"].map((f) => (
                <Button key={f} variant="outline" size="sm" onClick={() => save(f)}>
                  <Download size={14} /> {f.toUpperCase()}
                </Button>
              ))}
          </div>
        }
      />

      <div className="od-card flex flex-wrap items-end gap-3 p-4">
        <Field label={t.reports.report} className="min-w-[14rem]">
          <NativeSelect value={current.path} onChange={(e) => openReport(e.target.value)}>
            {groups.map((g) => (
              <optgroup key={g} label={g}>
                {available
                  .filter((r) => r.group === g)
                  .map((r) => (
                    <option key={r.path} value={r.path}>
                      {r.label}
                    </option>
                  ))}
              </optgroup>
            ))}
          </NativeSelect>
        </Field>
        {current.dated && (
          <>
            <Field label={t.common.from}>
              <Input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
            </Field>
            <Field label={t.common.to}>
              <Input type="date" value={to} onChange={(e) => setTo(e.target.value)} />
            </Field>
          </>
        )}
        {isPL && (
          <>
            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-medium text-[var(--od-ink-secondary)]">
                {t.common.business}
              </span>
              <SegmentedChips
                ariaLabel={t.reports.filterBusiness}
                value={business}
                onChange={(v) => setBusiness(v as typeof business)}
                options={[
                  { value: "all", label: t.reports.both },
                  { value: "shop", label: t.reports.shopA },
                  { value: "services", label: t.reports.servicesB },
                ]}
              />
            </div>
            <label className="flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-[var(--od-border)] bg-[var(--od-surface-subtle)] px-3 text-sm text-[var(--od-ink)]">
              <input
                type="checkbox"
                checked={compare}
                onChange={(e) => setCompare(e.target.checked)}
              />
              {t.reports.comparePreviousPeriod}
            </label>
          </>
        )}
      </div>

      {/* SRS Section 10: Business A vs Business B vs Total P&L summary cards */}
      {isPL && report.data?.businesses && (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard
            label={t.reports.shopBusinessA}
            value={formatMoney(report.data.businesses.shop.profit)}
            trend={fmt(t.reports.salesCogs, {
              income: formatMoney(report.data.businesses.shop.income),
              cost_of_goods: formatMoney(report.data.businesses.shop.cost_of_goods),
            })}
            tone={toNumber(report.data.businesses.shop.profit) >= 0 ? "good" : "bad"}
          />
          <StatCard
            label={t.reports.servicesBusinessB}
            value={formatMoney(report.data.businesses.services.profit)}
            trend={fmt(t.reports.incomeCosts, {
              income: formatMoney(report.data.businesses.services.income),
              direct_costs: formatMoney(report.data.businesses.services.direct_costs),
            })}
            tone={toNumber(report.data.businesses.services.profit) >= 0 ? "good" : "bad"}
          />
          <StatCard
            label={t.reports.operatingExpenses}
            value={formatMoney(report.data.businesses.shared.operating_expenses)}
            trend={fmt(t.reports.otherIncome, {
              other_income: formatMoney(report.data.businesses.shared.other_income),
            })}
          />
          <StatCard
            label={t.common.netProfit}
            value={formatMoney(report.data.businesses.total.net_profit)}
            trend={
              report.data.previous
                ? fmt(t.reports.previous, {
                    net_profit: formatMoney(report.data.previous.net_profit),
                    value:
                      netPct !== null ? ` (${netPct > 0 ? "+" : ""}${netPct.toFixed(1)}%)` : "",
                  })
                : undefined
            }
            tone={
              netPct !== null
                ? netPct >= 0
                  ? "good"
                  : "bad"
                : toNumber(report.data.businesses.total.net_profit) >= 0
                  ? "good"
                  : "bad"
            }
          />
        </div>
      )}

      {!report.isLoading &&
        (chartConfig.data.length > 0 ? (
          <ChartCard
            title={fmt(t.reports.chart, { label: current.label })}
            description={chartConfig.subtitle}
          >
            {chartConfig.kind === "line" ? (
              <LineChartView data={chartConfig.data} label={current.label} />
            ) : (
              <BarChartView data={chartConfig.data} label={current.label} />
            )}
          </ChartCard>
        ) : (
          <div className="od-card p-4 text-sm text-[var(--od-ink-muted)]">
            {t.reports.noAmountsToChartFor}
          </div>
        ))}

      <DataGrid
        rows={
          rows.length && report.data?.totals
            ? [...rows, { ...report.data.totals, __total: true }]
            : rows
        }
        loading={report.isLoading}
        rowKey={(r) => String(r.id ?? r.product_id ?? JSON.stringify(r))}
        onRowClick={(r) => {
          const to = recordPath(current.path, r);
          if (to) navigate(to);
        }}
        empty={t.reports.noDataForThisReport}
        columns={columns.map((c, i) => ({
          header: c.label,
          align: i === 0 ? undefined : ("right" as const),
          cell: (r: Record<string, unknown>) => {
            const value =
              i === 0 && r.__total ? (r.label ?? t.common.total) : cell(c.key, r[c.key]);
            return r.__total ? (
              <strong className="od-tabular font-semibold text-[var(--od-ink)]">
                {value as string}
              </strong>
            ) : (
              <span className={i === 0 ? "text-[var(--od-ink)]" : "od-tabular"}>
                {value as string}
              </span>
            );
          },
        }))}
      />
    </div>
  );
}
