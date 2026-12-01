// What must never reach Sentry, in page and request URLs, span names and attributes, breadcrumbs
// and error messages:
// - the token in a client's approval link, and in the public API calls that page makes: it is all
//   that guards the link;
// - query strings: search boxes and filters put customers' names and phone numbers there.
const tokenPaths = [
  /(\/approve\/)[^/?#\s"']+/gi,
  /(\/api\/v1\/public\/[^/?#\s"']+\/)[^/?#\s"']+/gi,
];
const queryString = /(\/[^\s"'?#]*)\?[^\s"'#]+/g;

export function redactUrls(text: string): string {
  return tokenPaths
    .reduce((out, pattern) => out.replace(pattern, "$1:token"), text)
    .replace(queryString, "$1?[Filtered]");
}

/** Applies redactUrls to every string of an event, span, log or breadcrumb, in place. */
export function scrubUrls<T>(item: T): T {
  scrub(item, new WeakSet(), 0);
  return item;
}

function scrub(value: unknown, seen: WeakSet<object>, depth: number): void {
  if (value === null || typeof value !== "object" || seen.has(value) || depth > 16) return;
  seen.add(value);
  const record = value as Record<string, unknown>;
  for (const key of Object.keys(record)) {
    // The SDK's own bookkeeping: never sent, and it holds live objects.
    if (key === "sdkProcessingMetadata") continue;
    const child = record[key];
    if (typeof child === "string") {
      const redacted = redactUrls(child);
      if (redacted !== child) record[key] = redacted;
    } else {
      scrub(child, seen, depth + 1);
    }
  }
}
