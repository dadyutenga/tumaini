/**
 * A temporary password that is easy to read out and type: three groups of four letters and
 * digits, without look-alikes such as 0 and o or 1 and l. The person replaces it at first sign-in.
 */
export function temporaryPassword() {
  const chars = "abcdefghjkmnpqrstuvwxyz23456789";
  const bytes = crypto.getRandomValues(new Uint8Array(12));
  const text = Array.from(bytes, (b) => chars[b % chars.length]).join("");
  return `${text.slice(0, 4)}-${text.slice(4, 8)}-${text.slice(8)}`;
}
