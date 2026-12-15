export type APIKeyExpiryState = "none" | "valid" | "expiring" | "expired";

const EXPIRING_WINDOW_MS = 7 * 24 * 60 * 60 * 1000;

// Converts a datetime-local value (browser local time, no offset) to the RFC3339
// instant the API stores. Empty or unparseable input yields undefined.
export function dateTimeLocalToISO(value: string | undefined): string | undefined {
  const trimmed = value?.trim();
  if (!trimmed) return undefined;
  const date = new Date(trimmed);
  if (Number.isNaN(date.getTime())) return undefined;
  return date.toISOString();
}

// Converts a stored instant back to the datetime-local form the input expects.
// The same browser timezone renders the same wall-clock value it submitted.
export function isoToDateTimeLocal(value: string | undefined): string {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const pad = (part: number) => String(part).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function apiKeyExpiryState(value: string | undefined, now = Date.now()): APIKeyExpiryState {
  if (!value) return "none";
  const expiresAt = new Date(value).getTime();
  if (Number.isNaN(expiresAt)) return "none";
  if (expiresAt <= now) return "expired";
  if (expiresAt - now <= EXPIRING_WINDOW_MS) return "expiring";
  return "valid";
}
