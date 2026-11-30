import { lazy, Suspense, useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { Building2, Plus, ScrollText, ShieldCheck, Upload, UsersRound } from "lucide-react";
import { toast } from "sonner";
import { useQueryClient } from "@tanstack/react-query";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  DataGrid,
  Field,
  FilterBar,
  FormDialog,
  NativeSelect,
  PageHeader,
  StatusBadge,
} from "@/components/shared/kit";
import { useAuth } from "@/features/auth/auth";
import { BusinessUnitsPanel } from "@/features/business/BusinessUnitsPanel";
import { useI18n } from "@/features/i18n/i18n";
import { errorMessage, useGet, useWrite } from "@/hooks/useApi";
import {
  DocumentsSettingsPanel,
  NotificationsSettingsPanel,
  PaymentMethodsPanel,
  SettingsGroups,
} from "@/features/auth/SettingsGroups";
import { fetchFileBlob, session } from "@/lib/api";
import type { Branch } from "@/types";
import { statusLabel } from "@/features/i18n/status";
import { PageLoader } from "@/components/shared/Display";
import { cn } from "@/lib/utils";

const TeamPage = lazy(() => import("@/pages/Team"));
const AuditPage = lazy(() => import("@/pages/Audit"));
const LoginHistoryPage = lazy(() => import("@/pages/LoginHistory"));
const BackupsPage = lazy(() => import("@/pages/Backups"));

interface Business {
  name: string;
  legal_name: string | null;
  tax_number: string | null;
  reg_number: string | null;
  phone: string | null;
  email: string | null;
  address: string | null;
  currency: string;
  timezone: string;
  logo_file?: string | null;
}
interface Tax {
  id: string;
  name: string;
  rate: string;
  is_default: boolean;
  is_active: boolean;
}

export default function Settings() {
  const { can } = useAuth();
  const { t } = useI18n();
  const qc = useQueryClient();
  const manage = can("settings.manage");
  const business = useGet<Business>("/business", undefined, { enabled: manage });
  const branches = useGet<Branch[]>("/branches", undefined, { enabled: manage });
  const taxes = useGet<Tax[]>("/tax-rates", undefined, { enabled: manage });
  const [form, setForm] = useState<Business | null>(null);
  const [logoUrl, setLogoUrl] = useState<string | null>(null);
  const [uploadingLogo, setUploadingLogo] = useState(false);

  useEffect(() => {
    if (business.data) setForm(business.data);
  }, [business.data]);

  useEffect(() => {
    const fileId = business.data?.logo_file;
    if (!fileId) {
      setLogoUrl(null);
      return;
    }
    const ctrl = new AbortController();
    let objUrl: string | null = null;
    fetchFileBlob(`/files/${fileId}`, ctrl.signal)
      .then((res) => {
        objUrl = res.url;
        setLogoUrl(res.url);
      })
      .catch(() => {
        if (!ctrl.signal.aborted) setLogoUrl(null);
      });
    return () => {
      ctrl.abort();
      if (objUrl) URL.revokeObjectURL(objUrl);
    };
  }, [business.data?.logo_file]);

  const save = useWrite<Business, Business>("PUT", "/business", {
    invalidate: ["/business"],
    success: t.settings.businessProfileSaved,
  });

  const [branch, setBranch] = useState<{
    name: string;
    kind: "shop" | "office" | "warehouse";
    address: string;
    phone: string;
  } | null>(null);
  const addBranch = useWrite<unknown, unknown>("POST", "/branches", {
    invalidate: ["/branches"],
    success: t.settings.locationCreated,
    onSuccess: () => setBranch(null),
  });
  const [tax, setTax] = useState<{ name: string; rate: string } | null>(null);
  const addTax = useWrite<unknown, unknown>("POST", "/tax-rates", {
    invalidate: ["/tax-rates"],
    success: t.settings.taxRateAdded,
    onSuccess: () => setTax(null),
  });

  async function onLogoPicked(file: File | undefined) {
    if (!file) return;
    setUploadingLogo(true);
    try {
      const fd = new FormData();
      fd.append("file", file);
      const headers: Record<string, string> = {};
      const tok = session.getToken();
      if (tok) headers.Authorization = `Bearer ${tok}`;
      const res = await fetch("/api/v1/business/logo", {
        method: "POST",
        headers,
        credentials: "include",
        body: fd,
      });
      if (!res.ok) {
        const j = (await res.json().catch(() => null)) as { error?: { message?: string } } | null;
        throw new Error(j?.error?.message ?? t.settings.couldNotUploadLogo);
      }
      toast.success(t.settings.businessLogoUpdated);
      void qc.invalidateQueries({ queryKey: ["/business"] });
    } catch (e) {
      toast.error(errorMessage(e));
    } finally {
      setUploadingLogo(false);
    }
  }

  const [params, setParams] = useSearchParams();
  const sections = useMemo(
    () =>
      [
        { id: "business", group: "workspace", label: t.common.business, show: manage },
        {
          id: "businesses",
          group: "workspace",
          label: t.business.businesses,
          show: manage,
        },
        { id: "branches", group: "workspace", label: t.settings.locations, show: manage },
        { id: "finance", group: "workspace", label: t.settings.financeTax, show: manage },
        {
          id: "documents",
          group: "workspace",
          label: t.common.documents,
          show: manage,
        },
        {
          id: "notifications",
          group: "workspace",
          label: t.common.notifications,
          show: manage,
        },
        {
          id: "system",
          group: "workspace",
          label: t.settings.systemPayroll,
          show: manage,
        },
        {
          id: "team",
          group: "people",
          label: t.nav.routes["/team"],
          show: can("security.user.manage"),
        },
        {
          id: "audit",
          group: "records",
          label: t.nav.routes["/audit"],
          show: can("security.audit.view"),
        },
        {
          id: "logins",
          group: "records",
          label: t.nav.routes["/login-history"],
          show: can("security.audit.view"),
        },
        {
          id: "backups",
          group: "safety",
          label: t.nav.routes["/backups"],
          show: can("security.backup.manage"),
        },
      ].filter((section) => section.show),
    [can, manage, t],
  );
  const groups = useMemo(
    () =>
      [
        { id: "workspace", label: t.settings.workspace, icon: Building2 },
        { id: "people", label: t.settings.peopleAccess, icon: UsersRound },
        { id: "records", label: t.settings.records, icon: ScrollText },
        { id: "safety", label: t.settings.safety, icon: ShieldCheck },
      ]
        .map((group) => ({
          ...group,
          sections: sections.filter((section) => section.group === group.id),
        }))
        .filter((group) => group.sections.length > 0),
    [sections, t],
  );
  const requested = params.get("section");
  const active = sections.some((section) => section.id === requested)
    ? requested!
    : (sections[0]?.id ?? "business");
  const activeGroup = groups.find((group) =>
    group.sections.some((section) => section.id === active),
  );
  // On a narrow screen the group tabs scroll sideways; keep the open one in view.
  const groupTabs = useRef<HTMLDivElement>(null);
  useEffect(() => {
    groupTabs.current
      ?.querySelector('[aria-current="page"]')
      ?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [activeGroup?.id]);
  const openSection = (id: string) => setParams({ section: id }, { replace: true });
  const field = (k: keyof Business) => ({
    value: (form?.[k] as string | null) ?? "",
    disabled: !manage,
    onChange: (e: React.ChangeEvent<HTMLInputElement>) =>
      setForm((f) => (f ? { ...f, [k]: e.target.value } : f)),
  });

  return (
    <div className="space-y-6">
      <PageHeader title={t.settings.title} description={t.settings.subtitle} />
      <Tabs value={active} onValueChange={openSection} className="space-y-6">
        <div className="space-y-4">
          {groups.length > 1 && (
            <nav aria-label={t.settings.title} className="border-b border-[var(--od-border)]">
              <div
                ref={groupTabs}
                className="-mb-px flex gap-1 overflow-x-auto [scrollbar-width:none]"
              >
                {groups.map((group) => {
                  const on = group.id === activeGroup?.id;
                  const Icon = group.icon;
                  return (
                    <button
                      key={group.id}
                      type="button"
                      onClick={() => !on && openSection(group.sections[0].id)}
                      aria-current={on ? "page" : undefined}
                      className={cn(
                        "inline-flex shrink-0 items-center gap-2 whitespace-nowrap border-b-2 px-3 pb-3 pt-1 text-[13px] font-medium transition-colors",
                        on
                          ? "border-[var(--od-accent)] text-[var(--od-ink)]"
                          : "border-transparent text-[var(--od-ink-secondary)] hover:border-[var(--od-border-strong)] hover:text-[var(--od-ink)]",
                      )}
                    >
                      <Icon
                        size={15}
                        aria-hidden
                        className={on ? "text-[var(--od-ink)]" : "text-[var(--od-ink-muted)]"}
                      />
                      {group.label}
                      {group.sections.length > 1 && (
                        <span className="od-tabular rounded-full bg-[var(--od-neutral-soft)] px-1.5 text-[11px] leading-[18px] text-[var(--od-ink-muted)]">
                          {group.sections.length}
                        </span>
                      )}
                    </button>
                  );
                })}
              </div>
            </nav>
          )}
          {/* A group with one section needs no second row, but its tab still labels the panel. */}
          <TabsList
            aria-label={activeGroup?.label}
            className={(activeGroup?.sections.length ?? 0) < 2 ? "hidden" : undefined}
          >
            {activeGroup?.sections.map((section) => (
              <TabsTrigger key={section.id} value={section.id}>
                {section.label}
              </TabsTrigger>
            ))}
          </TabsList>
        </div>
        <div className="min-w-0">
          <TabsContent value="business">
            {form && (
              <form
                className="od-card space-y-5 p-6"
                onSubmit={(e) => {
                  e.preventDefault();
                  save.mutate(form);
                }}
              >
                <div className="flex flex-wrap items-center gap-4 border-b border-[var(--od-border)] pb-5">
                  <div className="flex h-16 w-16 items-center justify-center overflow-hidden rounded-xl border border-[var(--od-border-strong)] bg-[var(--od-surface-subtle)]">
                    {logoUrl ? (
                      <img
                        src={logoUrl}
                        alt={t.settings.businessLogo}
                        className="h-full w-full object-contain"
                      />
                    ) : (
                      <span className="od-mono text-xs font-bold text-[var(--od-ink-muted)]">
                        {t.settings.logo}
                      </span>
                    )}
                  </div>
                  <div className="space-y-1">
                    <p className="od-card-title text-[var(--od-ink)]">{t.settings.businessLogo2}</p>
                    <p className="od-caption">{t.settings.appearsOnPrintedInvoicesQuotations}</p>
                    {manage && (
                      <label className="mt-1 inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-[var(--od-border-strong)] bg-[var(--od-surface)] px-3 py-1.5 text-xs font-medium text-[var(--od-ink)] transition hover:bg-[var(--od-surface-subtle)]">
                        <Upload size={13} />
                        <span>{uploadingLogo ? t.common.uploading : t.settings.uploadLogo}</span>
                        <input
                          type="file"
                          accept="image/png,image/jpeg,image/webp"
                          className="hidden"
                          disabled={uploadingLogo}
                          onChange={(e) => {
                            void onLogoPicked(e.target.files?.[0]);
                            e.target.value = "";
                          }}
                        />
                      </label>
                    )}
                  </div>
                </div>

                <div className="grid gap-3.5 sm:grid-cols-2">
                  <Field label={t.common.businessName} className="sm:col-span-2">
                    <Input required {...field("name")} />
                  </Field>
                  <Field label={t.settings.legalName}>
                    <Input {...field("legal_name")} />
                  </Field>
                  <Field label={t.settings.registrationNumberBrela}>
                    <Input className="od-mono" {...field("reg_number")} />
                  </Field>
                  <Field label={t.settings.taxNumberTinVrn}>
                    <Input className="od-mono" {...field("tax_number")} />
                  </Field>
                  <Field label={t.common.phone}>
                    <Input {...field("phone")} />
                  </Field>
                  <Field label={t.common.email}>
                    <Input type="email" {...field("email")} />
                  </Field>
                  <Field label={t.common.address} className="sm:col-span-2">
                    <Input {...field("address")} />
                  </Field>
                  <Field label={t.settings.currency}>
                    <Input className="od-mono" {...field("currency")} disabled />
                  </Field>
                  <Field label={t.settings.timeZone}>
                    <Input className="od-mono" {...field("timezone")} disabled />
                  </Field>
                </div>
                {manage && (
                  <div className="border-t border-[var(--od-border)] pt-4">
                    <Button type="submit" disabled={save.isPending}>
                      {save.isPending ? t.common.saving : t.settings.saveChanges}
                    </Button>
                  </div>
                )}
              </form>
            )}
          </TabsContent>

          <TabsContent value="businesses">
            <BusinessUnitsPanel profile={business.data} />
          </TabsContent>

          <TabsContent value="branches" className="space-y-4">
            {manage && (
              <FilterBar className="justify-end">
                <Button
                  onClick={() => setBranch({ name: "", kind: "shop", address: "", phone: "" })}
                >
                  <Plus size={16} /> {t.settings.newLocation}
                </Button>
              </FilterBar>
            )}
            <DataGrid
              rows={branches.data}
              loading={branches.isLoading}
              rowKey={(b) => b.id}
              columns={[
                {
                  header: t.common.location,
                  cell: (b) => (
                    <div className="flex items-center gap-2">
                      <span className="font-medium text-[var(--od-ink)]">{b.name}</span>
                      {b.is_main && <Badge variant="secondary">{t.settings.main}</Badge>}
                    </div>
                  ),
                },
                {
                  header: t.common.type,
                  cell: (b) => (
                    <Badge variant="outline" className="capitalize">
                      {b.kind ? statusLabel(t, b.kind) : t.settings.shop}
                    </Badge>
                  ),
                },
                { header: t.common.address, cell: (b) => b.address ?? "-" },
                {
                  header: t.common.phone,
                  cell: (b) => <span className="od-mono text-xs">{b.phone ?? "-"}</span>,
                },
                {
                  header: t.common.status,
                  cell: (b) => <StatusBadge value={b.is_active ? "active" : "inactive"} />,
                },
              ]}
            />
          </TabsContent>

          <TabsContent value="finance" className="space-y-6">
            <div className="space-y-3">
              <div className="flex items-center justify-between gap-2">
                <h3 className="od-section-title">{t.settings.taxRates}</h3>
                {can("settings.manage") && (
                  <Button size="sm" onClick={() => setTax({ name: "", rate: "" })}>
                    <Plus size={15} /> {t.settings.newTaxRate}
                  </Button>
                )}
              </div>
              <DataGrid
                rows={taxes.data}
                loading={taxes.isLoading}
                rowKey={(tx) => tx.id}
                columns={[
                  {
                    header: t.common.name2,
                    cell: (tx) => (
                      <span className="font-medium text-[var(--od-ink)]">{tx.name}</span>
                    ),
                  },
                  {
                    header: t.settings.rate,
                    align: "right",
                    cell: (tx) => <span className="od-tabular font-medium">{tx.rate}%</span>,
                  },
                  {
                    header: t.settings.defaultText,
                    cell: (tx) =>
                      tx.is_default ? (
                        <Badge variant="secondary">{t.settings.defaultText}</Badge>
                      ) : (
                        ""
                      ),
                  },
                  {
                    header: t.common.status,
                    cell: (tx) => <StatusBadge value={tx.is_active ? "active" : "inactive"} />,
                  },
                ]}
              />
            </div>

            <PaymentMethodsPanel />
            <SettingsGroups groups={["tax", "sales"]} />
          </TabsContent>

          <TabsContent value="documents">
            <DocumentsSettingsPanel businessName={form?.name ?? ""} />
          </TabsContent>

          <TabsContent value="notifications">
            <NotificationsSettingsPanel />
          </TabsContent>

          <TabsContent value="system">
            <SettingsGroups groups={["system", "payroll"]} />
          </TabsContent>
          <TabsContent value="team">
            <Suspense fallback={<PageLoader />}>
              <TeamPage embedded />
            </Suspense>
          </TabsContent>
          <TabsContent value="audit">
            <Suspense fallback={<PageLoader />}>
              <AuditPage embedded />
            </Suspense>
          </TabsContent>
          <TabsContent value="logins">
            <Suspense fallback={<PageLoader />}>
              <LoginHistoryPage embedded />
            </Suspense>
          </TabsContent>
          <TabsContent value="backups">
            <Suspense fallback={<PageLoader />}>
              <BackupsPage embedded />
            </Suspense>
          </TabsContent>
        </div>
      </Tabs>

      <FormDialog
        open={branch !== null}
        onOpenChange={(o) => !o && setBranch(null)}
        title={t.settings.newLocation}
        busy={addBranch.isPending}
        onSubmit={() => addBranch.mutate(branch)}
      >
        {branch && (
          <>
            <Field label={t.common.name2}>
              <Input
                required
                value={branch.name}
                onChange={(e) => setBranch({ ...branch, name: e.target.value })}
              />
            </Field>
            <Field label={t.settings.locationType}>
              <NativeSelect
                value={branch.kind}
                onChange={(e) =>
                  setBranch({
                    ...branch,
                    kind: e.target.value as "shop" | "office" | "warehouse",
                  })
                }
              >
                <option value="shop">{t.settings.shopRetail}</option>
                <option value="office">{t.settings.officeServices}</option>
                <option value="warehouse">{t.settings.warehouseStockOnly}</option>
              </NativeSelect>
            </Field>
            <Field label={t.common.address}>
              <Input
                value={branch.address}
                onChange={(e) => setBranch({ ...branch, address: e.target.value })}
              />
            </Field>
            <Field label={t.common.phone}>
              <Input
                value={branch.phone}
                onChange={(e) => setBranch({ ...branch, phone: e.target.value })}
              />
            </Field>
          </>
        )}
      </FormDialog>
      <FormDialog
        open={tax !== null}
        onOpenChange={(o) => !o && setTax(null)}
        title={t.settings.newTaxRate}
        busy={addTax.isPending}
        onSubmit={() => addTax.mutate({ ...tax, is_active: true })}
      >
        {tax && (
          <>
            <Field label={t.common.name2}>
              <Input
                required
                value={tax.name}
                onChange={(e) => setTax({ ...tax, name: e.target.value })}
              />
            </Field>
            <Field label={t.settings.rate2}>
              <Input
                required
                inputMode="decimal"
                className="od-tabular"
                value={tax.rate}
                onChange={(e) => setTax({ ...tax, rate: e.target.value })}
              />
            </Field>
          </>
        )}
      </FormDialog>
    </div>
  );
}
