import { createIsomorphicFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";

export const AUTH_COOKIE = "hp_auth";
export const LEGACY_AUTH_COOKIE = "pb_auth";
export const TIMEZONE_COOKIE = "hp_tz";

const TIMEZONE_COOKIE_MAX_AGE_SECONDS = 60 * 60 * 24 * 365; // 1 year
const CLOCK_SKEW_SECONDS = 30;

function secureAttr(): string {
  return typeof window !== "undefined" && window.location.protocol === "https:" ? "; Secure" : "";
}

function decodeJwtPayload(token: string): { exp?: number; iat?: number } | null {
  try {
    const parts = token.split(".");
    if (parts.length < 2) return null;
    const payloadPart = parts[1];
    if (!payloadPart) return null;
    const base64 = payloadPart.replace(/-/g, "+").replace(/_/g, "/");
    const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, "=");
    const payload = JSON.parse(atob(padded)) as { exp?: unknown; iat?: unknown };
    return {
      exp: typeof payload.exp === "number" ? payload.exp : undefined,
      iat: typeof payload.iat === "number" ? payload.iat : undefined,
    };
  } catch {
    return null;
  }
}

/** Decode JWT payload `exp` (seconds since epoch). Scheduling only — not verified. */
export function parseJwtExp(token: string): number | null {
  return decodeJwtPayload(token)?.exp ?? null;
}

/** Decode JWT payload `iat` (seconds since epoch). Scheduling only — not verified. */
export function parseJwtIat(token: string): number | null {
  return decodeJwtPayload(token)?.iat ?? null;
}

/** True when the JWT has not passed `exp` (with small clock-skew leeway). */
export function isTokenUsable(token: string): boolean {
  const exp = parseJwtExp(token);
  if (!exp) return true;
  return exp > Date.now() / 1000 + CLOCK_SKEW_SECONDS;
}

/**
 * Extract the JWT from either the current raw-JWT HttpOnly cookie or the
 * legacy JSON `{"token":"...","record":{...}}` cookie format.
 */
export function extractAuthTokenFromCookieValue(raw: string | null | undefined): string | null {
  if (!raw) return null;
  let value = raw.trim();
  if (!value) return null;
  if (value.startsWith("%7B") || value.startsWith("%7b")) {
    try {
      value = decodeURIComponent(value).trim();
    } catch {
      return null;
    }
  }
  if (value.startsWith("{")) {
    try {
      const parsed = JSON.parse(value) as { token?: unknown };
      return typeof parsed.token === "string" && parsed.token.trim() ? parsed.token.trim() : null;
    } catch {
      return null;
    }
  }
  return value;
}

function readRawCookie(name: string): string | null {
  if (typeof document === "undefined") return null;
  const prefix = `${name}=`;
  for (const part of document.cookie.split(/;\s*/)) {
    if (part.startsWith(prefix)) {
      return decodeURIComponent(part.slice(prefix.length));
    }
  }
  return null;
}

/**
 * True when document.cookie still exposes a pre-migration non-HttpOnly auth
 * cookie. HttpOnly cookies are invisible to document.cookie.
 */
export function hasLegacyClientAuthCookie(): boolean {
  return readRawCookie(AUTH_COOKIE) !== null || readRawCookie(LEGACY_AUTH_COOKIE) !== null;
}

/** Best-effort cleanup of any legacy client-writable auth cookies. */
export function clearLegacyClientAuthCookies(): void {
  if (typeof document === "undefined") return;
  const secure = secureAttr();
  document.cookie = `${AUTH_COOKIE}=; Path=/; Max-Age=0; SameSite=Lax${secure}`;
  document.cookie = `${LEGACY_AUTH_COOKIE}=; Path=/; Max-Age=0; SameSite=Lax${secure}`;
}

/**
 * Read the auth JWT from the incoming SSR request's Cookie header.
 * Returns null in the browser because hp_auth is HttpOnly.
 */
export const readServerAuthToken = createIsomorphicFn()
  .server((): string | null => {
    const raw = getCookie(AUTH_COOKIE) ?? getCookie(LEGACY_AUTH_COOKIE) ?? null;
    return extractAuthTokenFromCookieValue(raw);
  })
  .client((): string | null => null);

/** Persist the resolved IANA timezone to hp_tz (no validation — callers validate). */
export function writeTimeZoneCookie(tz: string): void {
  if (typeof document === "undefined") return;
  document.cookie =
    `${TIMEZONE_COOKIE}=${encodeURIComponent(tz)}` +
    `; Path=/` +
    `; Max-Age=${TIMEZONE_COOKIE_MAX_AGE_SECONDS}` +
    `; SameSite=Lax` +
    secureAttr();
}

export const readTimeZoneCookieValue = createIsomorphicFn()
  .server((): string | null => getCookie(TIMEZONE_COOKIE) ?? null)
  .client((): string | null => readRawCookie(TIMEZONE_COOKIE));
