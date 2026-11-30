import { Plus, RefreshCw, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Field, NativeSelect } from "@/components/shared/kit";
import { CopyButton } from "@/components/shared/Display";
import { useI18n } from "@/features/i18n/i18n";
import { fmt } from "@/features/i18n/format";
import { temporaryPassword } from "@/lib/temporaryPassword";
import { POSITIONS, isPosition, positionLabel } from "./positions";

/** What a new sign-in returns. */
export interface LoginOut {
  phone?: string | null;
  email?: string | null;
}

/** A person who can now sign in, and what to send them. */
export interface SignedIn {
  name: string;
  login: string;
  role: string;
  password: string;
}

/**
 * Manager or Staff. A position that is neither (older records kept free text) stays a choice, so
 * editing someone does not change it by accident.
 */
export function PositionSelect({
  value,
  onChange,
}: {
  value: string;
  onChange: (value: string) => void;
}) {
  const { t } = useI18n();
  return (
    <NativeSelect required value={value} onChange={(e) => onChange(e.target.value)}>
      {value && !isPosition(value) && <option value={value}>{value}</option>}
      {POSITIONS.map((p) => (
        <option key={p.value} value={p.value}>
          {positionLabel(t, p.value)}
        </option>
      ))}
    </NativeSelect>
  );
}

/** The temporary password, shown so it can be read out, with a button for another one. */
export function TemporaryPasswordField({
  value,
  onChange,
  className = "col-span-2",
}: {
  value: string;
  onChange: (value: string) => void;
  className?: string;
}) {
  const { t } = useI18n();
  return (
    <Field label={t.common.temporaryPassword} className={className}>
      <div className="flex gap-2">
        <Input
          required
          minLength={8}
          autoComplete="off"
          spellCheck={false}
          className="od-mono"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
        <Button type="button" variant="outline" onClick={() => onChange(temporaryPassword())}>
          <RefreshCw size={14} aria-hidden /> {t.hr.newPassword}
        </Button>
      </div>
    </Field>
  );
}

/** Shown once someone can sign in: the details to send them, ready to copy. */
export function SignInReady({
  person,
  onClose,
  onAddAnother,
}: {
  person: SignedIn | null;
  onClose: () => void;
  onAddAnother?: () => void;
}) {
  const { t } = useI18n();
  const message = person
    ? fmt(t.hr.signInMessage, {
        name: person.name,
        url: window.location.origin,
        login: person.login,
        password: person.password,
      })
    : "";
  return (
    <Dialog open={person !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <ShieldCheck size={18} className="text-[var(--od-good)]" aria-hidden />
            {person ? fmt(t.hr.canNowSignIn, { name: person.name }) : ""}
          </DialogTitle>
          <DialogDescription>{t.hr.shareThisTemporaryPasswordSecurely}</DialogDescription>
        </DialogHeader>
        {person && (
          <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2.5 rounded-xl border border-[var(--od-border)] bg-[var(--od-surface-subtle)] p-4 text-[13px]">
            <dt className="text-[var(--od-ink-muted)]">{t.hr.signInWith}</dt>
            <dd className="od-mono text-[var(--od-ink)]">{person.login}</dd>
            <dt className="text-[var(--od-ink-muted)]">{t.common.role}</dt>
            <dd className="text-[var(--od-ink)]">{person.role}</dd>
            <dt className="text-[var(--od-ink-muted)]">{t.hr.temporaryPassword}</dt>
            <dd className="od-mono font-semibold text-[var(--od-ink)]">{person.password}</dd>
          </dl>
        )}
        <DialogFooter className="gap-2 sm:justify-between">
          <CopyButton text={message} label={t.hr.copySignInDetails} />
          <div className="flex flex-wrap justify-end gap-2">
            {onAddAnother && (
              <Button variant="outline" onClick={onAddAnother}>
                <Plus size={14} aria-hidden /> {t.hr.addAnother}
              </Button>
            )}
            <Button onClick={onClose}>{t.common.done}</Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
