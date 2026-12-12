import {
  isTokenUsable,
  parseJwtExp,
  parseJwtIat,
  readAuthCookieValueClient,
  writeAuthCookie,
} from "./cookie";
import { fetchPanelConfig, resolveApiBaseUrl } from "./panel-config";
import type { Auth, AuthUser } from "./auth";

export { isTokenUsable };

const CLOCK_SKEW_SECONDS = 30;
const REFRESH_SOON_SECONDS = 60 * 60 * 24; // 24h cap for long-lived tokens
const REFRESH_SOON_FRACTION = 0.2;
const DEFAULT_TOKEN_LIFETIME_SECONDS = 432000; // PocketBase default (5 days)
const MAX_REFRESH_TIMER_MS = 24 * 60 * 60 * 1000; // 24h cap (avoids 32-bit timer overflow)
const SESSION_CHANNEL_NAME = "hp:session";
const REFRESH_LOCK_NAME = "hp:auth-refresh";
const SESSION_RETRY_HEADER = "x-hp-session-retry";

interface AuthResponse {
  token: string;
  record: AuthUser;
}

export type SessionBroadcastEvent = { type: "refreshed"; userId: string } | { type: "signed-out" };

let recoveringCount = 0;
let sessionRecoveryFailed = false;
const recoveryListeners = new Set<() => void>();
const sessionEventListeners = new Set<(event: SessionBroadcastEvent) => void>();
let sessionChannel: BroadcastChannel | null = null;

function notifyRecoveryListeners(): void {
  for (const listener of recoveryListeners) {
    listener();
  }
}

export function getSessionRecoveryFailed(): boolean {
  return sessionRecoveryFailed;
}

export function markSessionRecoveryFailed(): void {
  if (sessionRecoveryFailed) return;
  sessionRecoveryFailed = true;
  notifyRecoveryListeners();
}

export function clearSessionRecoveryFailed(): void {
  if (!sessionRecoveryFailed) return;
  sessionRecoveryFailed = false;
  notifyRecoveryListeners();
}

export function subscribeSessionRecovery(listener: () => void): () => void {
  recoveryListeners.add(listener);
  return () => recoveryListeners.delete(listener);
}

function ensureSessionChannel(): BroadcastChannel | null {
  if (typeof window === "undefined" || typeof BroadcastChannel === "undefined") return null;
  if (!sessionChannel) {
    try {
      sessionChannel = new BroadcastChannel(SESSION_CHANNEL_NAME);
      sessionChannel.addEventListener("message", (event: MessageEvent<SessionBroadcastEvent>) => {
        const payload = event.data;
        if (!payload || typeof payload !== "object") return;
        for (const listener of sessionEventListeners) {
          listener(payload);
        }
      });
    } catch {
      return null;
    }
  }
  return sessionChannel;
}

export function broadcastSessionEvent(event: SessionBroadcastEvent): void {
  try {
    ensureSessionChannel()?.postMessage(event);
  } catch {
    // Ignore broadcast failures in restricted contexts.
  }
}

export function subscribeSessionEvents(
  listener: (event: SessionBroadcastEvent) => void
): () => void {
  ensureSessionChannel();
  sessionEventListeners.add(listener);
  return () => {
    sessionEventListeners.delete(listener);
  };
}

function refreshLeadSeconds(lifetimeSeconds: number): number {
  return Math.min(REFRESH_SOON_SECONDS, lifetimeSeconds * REFRESH_SOON_FRACTION);
}

export function shouldRefreshSoon(token: string): boolean {
  const exp = parseJwtExp(token);
  if (!exp) return true;
  const now = Date.now() / 1000;
  const remaining = exp - now;
  if (remaining <= CLOCK_SKEW_SECONDS) return false;
  const iat = parseJwtIat(token);
  const lifetime = iat ? Math.max(exp - iat, 1) : DEFAULT_TOKEN_LIFETIME_SECONDS;
  return remaining <= refreshLeadSeconds(lifetime);
}

/** Milliseconds until the token enters its refresh window, capped at 24h. */
export function msUntilRefresh(token: string): number | null {
  const exp = parseJwtExp(token);
  if (!exp) return null;
  const now = Date.now() / 1000;
  if (exp - now <= CLOCK_SKEW_SECONDS) return null;
  const iat = parseJwtIat(token);
  const lifetime = iat ? Math.max(exp - iat, 1) : DEFAULT_TOKEN_LIFETIME_SECONDS;
  const refreshAt = exp - refreshLeadSeconds(lifetime);
  const delayMs = Math.max(0, Math.ceil((refreshAt - now) * 1000));
  return Math.min(delayMs, MAX_REFRESH_TIMER_MS);
}

function parseAuthFromRaw(raw: string | null | undefined): Auth | null {
  if (!raw) return null;
  try {
    const data = JSON.parse(raw) as { token?: string; record?: AuthUser };
    if (!data.token || !data.record) return null;
    return { token: data.token, user: data.record };
  } catch {
    return null;
  }
}

async function resolveAuthBase(): Promise<string> {
  const config = await fetchPanelConfig();
  let base = resolveApiBaseUrl(config);
  if (!base && typeof window !== "undefined") {
    base = window.location.origin;
  }
  return base.replace(/\/$/, "");
}

async function withRefreshLock<T>(task: () => Promise<T>): Promise<T> {
  if (typeof navigator !== "undefined" && navigator.locks?.request) {
    return navigator.locks.request(REFRESH_LOCK_NAME, task);
  }
  return task();
}

export async function refreshAuthToken(options?: {
  force?: boolean;
  staleToken?: string;
}): Promise<Auth | null> {
  return withRefreshLock(async () => {
    const auth = parseAuthFromRaw(readAuthCookieValueClient());
    if (!auth?.token || !isTokenUsable(auth.token)) return null;

    // Another tab may have already rotated the cookie while we waited for the lock.
    if (options?.staleToken && auth.token !== options.staleToken) {
      clearSessionRecoveryFailed();
      return auth;
    }
    if (!options?.force && !options?.staleToken && !shouldRefreshSoon(auth.token)) {
      clearSessionRecoveryFailed();
      return auth;
    }

    const base = await resolveAuthBase();
    const res = await fetch(`${base}/api/collections/users/auth-refresh`, {
      method: "POST",
      headers: { Authorization: auth.token },
    });

    const body = (await res.json().catch(() => ({}))) as AuthResponse & {
      message?: string;
    };
    if (!res.ok || !body.token || !body.record) {
      return null;
    }

    writeAuthCookie(body.token, body.record);
    clearSessionRecoveryFailed();
    broadcastSessionEvent({ type: "refreshed", userId: body.record.id });
    return { token: body.token, user: body.record };
  });
}

let refreshFlight: Promise<Auth | null> | null = null;

export function refreshAuthTokenSingleFlight(options?: {
  force?: boolean;
  staleToken?: string;
}): Promise<Auth | null> {
  if (!refreshFlight) {
    refreshFlight = refreshAuthToken(options).finally(() => {
      refreshFlight = null;
    });
  }
  return refreshFlight;
}

export async function ensureSessionFresh(options?: { force?: boolean }): Promise<Auth | null> {
  const auth = parseAuthFromRaw(readAuthCookieValueClient());
  if (!auth?.token || !isTokenUsable(auth.token)) return null;
  if (!options?.force && !shouldRefreshSoon(auth.token)) return auth;
  return refreshAuthTokenSingleFlight({ force: options?.force });
}

export async function handleUnauthorized(sentToken?: string | null): Promise<string | null> {
  recoveringCount += 1;
  try {
    const current = parseAuthFromRaw(readAuthCookieValueClient());
    // If another tab or keepalive already rotated the cookie after this request
    // was sent, reuse the fresh token directly without calling auth-refresh again.
    if (
      current?.token &&
      isTokenUsable(current.token) &&
      sentToken &&
      current.token !== sentToken
    ) {
      clearSessionRecoveryFailed();
      return current.token;
    }

    // PocketBase auth-refresh requires a still-valid JWT; skip a doomed call.
    if (!current?.token || !isTokenUsable(current.token)) {
      markSessionRecoveryFailed();
      return null;
    }

    // Passkey recovery waits for the user to press the session banner button.
    const auth = await refreshAuthTokenSingleFlight({
      force: true,
      staleToken: sentToken ?? undefined,
    });
    if (auth?.token) {
      clearSessionRecoveryFailed();
      return auth.token;
    }
    markSessionRecoveryFailed();
    return null;
  } finally {
    recoveringCount = Math.max(0, recoveringCount - 1);
  }
}

function requestUrl(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.href;
  return input.url;
}

export function isNoSessionRetryUrl(input: RequestInfo | URL): boolean {
  const url = requestUrl(input);
  return (
    url.includes("/auth-refresh") ||
    url.includes("/auth-with-password") ||
    url.includes("/auth-with-otp") ||
    url.includes("/auth-with-oauth2") ||
    url.includes("/passkeys/login/") ||
    url.includes("/passkeys/confirmation/") ||
    url.includes("/api/panel/oidc/requests/")
  );
}

function readHeader(
  input: RequestInfo | URL,
  init: RequestInit | undefined,
  name: string
): string | null {
  if (init?.headers) {
    const value = new Headers(init.headers).get(name);
    if (value !== null) return value;
  }
  if (input instanceof Request) {
    return input.headers.get(name);
  }
  return null;
}

function isRetriedRequest(input: RequestInfo | URL, init?: RequestInit): boolean {
  return readHeader(input, init, SESSION_RETRY_HEADER) === "1";
}

function buildRetryHeaders(
  baseHeaders: HeadersInit | undefined,
  extraHeaders: HeadersInit | undefined,
  token: string
): Headers {
  const headers = new Headers(baseHeaders);
  if (extraHeaders) {
    new Headers(extraHeaders).forEach((value, key) => {
      headers.set(key, value);
    });
  }
  headers.set("Authorization", token);
  headers.set(SESSION_RETRY_HEADER, "1");
  return headers;
}

/** Wrap fetch to retry once after silent session refresh on 401. */
export function wrapFetchWithSession(baseFetch: typeof fetch): typeof fetch {
  return async (input, init) => {
    const canRetry =
      typeof window !== "undefined" &&
      !isNoSessionRetryUrl(input) &&
      !isRetriedRequest(input, init);

    let retryClone: Request | null = null;
    if (canRetry && input instanceof Request) {
      try {
        retryClone = input.clone();
      } catch {
        // Non-cloneable request body — send normally and skip retry on 401.
      }
    }

    const sentToken = canRetry ? readHeader(input, init, "Authorization") : null;
    const response = await baseFetch(input, init);
    if (!canRetry || response.status !== 401) return response;

    const token = await handleUnauthorized(sentToken);
    if (!token) return response;

    if (input instanceof Request) {
      if (!retryClone) return response;
      const headers = buildRetryHeaders(retryClone.headers, init?.headers, token);
      return baseFetch(new Request(retryClone, { headers }));
    }

    const headers = buildRetryHeaders(undefined, init?.headers, token);
    return baseFetch(input, { ...init, headers });
  };
}

export function isSessionAuthError(error: unknown): boolean {
  return (
    Boolean(error) &&
    typeof error === "object" &&
    "status" in (error as object) &&
    (error as { status: unknown }).status === 401
  );
}

export function shouldSuppressSessionError(): boolean {
  return recoveringCount > 0;
}

/** Exported for tests — reset module state. */
export function resetSessionStateForTests(): void {
  recoveringCount = 0;
  sessionRecoveryFailed = false;
  refreshFlight = null;
}
