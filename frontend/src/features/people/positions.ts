import type { Translations } from "@/features/i18n/i18n";

/**
 * A person's position is chosen, not typed: Manager or Staff. With a sign-in, the position is
 * also their role. The Admin role is the owner's and is never one of the choices.
 */
export const POSITIONS = [
  { value: "Manager", role: "manager" },
  { value: "Staff", role: "staff" },
] as const;

/** Where a new person starts: the narrowest of the two. */
export const DEFAULT_POSITION: string = "Staff";

export interface RoleOption {
  id: string;
  name: string;
  slug: string;
}

export function isPosition(value?: string | null) {
  return POSITIONS.some((p) => p.value === value);
}

/** The position to start from for someone whose position may be older free text. */
export function positionOf(value?: string | null) {
  return value?.trim().toLowerCase() === "manager" ? "Manager" : "Staff";
}

export function positionLabel(t: Translations, value?: string | null) {
  if (value === "Manager") return t.hr.positionManager;
  if (value === "Staff") return t.hr.positionStaff;
  return value ?? "";
}

/** A role's name, translated for the two built-in roles people are given. */
export function roleLabel(t: Translations, slug?: string | null, name?: string | null) {
  if (slug === "manager") return t.hr.positionManager;
  if (slug === "staff") return t.hr.positionStaff;
  return name ?? "";
}

/** The role a position signs in with. */
export function roleForPosition(roles: RoleOption[] | undefined, position: string) {
  const slug = POSITIONS.find((p) => p.value === position)?.role ?? "staff";
  return roles?.find((r) => r.slug === slug);
}

/**
 * Roles that may be given to an account. The Admin role belongs to the owner, so it is left out,
 * unless `keep` is the role the account already has.
 */
export function assignableRoles<T extends { id: string; slug?: string }>(
  roles: T[] | undefined,
  keep?: string,
) {
  return (roles ?? []).filter((r) => r.slug !== "admin" || r.id === keep);
}
