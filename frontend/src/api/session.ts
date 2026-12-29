import type { QueryClient } from "@tanstack/react-query";
import { isTokenUsable, parseJwtExp, parseJwtIat, readServerAuthToken } from "./cookie";
import { resolveRequestApiBaseUrl } from "./panel-config";
import type { components } from "./schema";

export interface AuthUser {
  id: string;
  email: string;
  role: "admin" | "user";
  status: "active" | "disabled";
}

export interface Auth {
  user: AuthUser;
  iat: number;
  exp: number;
}

interface AuthResponse {
  token: string;
  record: AuthUser;
}

type PanelSessionResponse = components["schemas"]["PanelSessionResponse"];

export const SESSION_QUERY_KEY = ["panel", "session"] as const;

const CLOCK_SKEW_SECONDS = 30;
const REFRESH_SOON_SECONDS = 60 * 60 * 24; // 24h cap for long-lived tokens
const REFRESH_SOON_FRACTION = 0.2;
const DEFAULT_TOKEN_LIFETIME_SECONDS = 432000; // PocketBase default (5 days)
const MAX_REFRESH_TIMER_MS = 24 * 60 * 60 * 1000; // 24h cap (avoids 32-bit timer overflow)
const SESSION_CHANNEL_NAME = "hp:session";
const REFRESH_LOCK_NAME = "hp:auth-refresh";
const SESSION_RETRY_HEADER = "x-hp-session-retry";

export type SessionBroadcastEvent = { type: "refreshed"; session: Auth } | { type: "signed-out" };

// Client-only session mirror (never populated on SSR, where each request uses
// its own per-request QueryClient and incoming Cookie header).
let clientSession: Auth | null = null;
let clientSessionReady = false;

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

export function getClientSession(): Auth | null {
  if (typeof window === "undefined") return null;
  return clientSession;
}

export function setClientSession(session: Auth | null): void {
  if (typeof window === "undefined") return;
  clientSession = session;
  clientSessionReady = true;
}

export function isSessionUsable(auth: Auth | null | undefined): auth is Auth {
  if (!auth?.user?.id) return false;
  if (!auth.exp) return true;
  return auth.exp > Date.now() / 1000 + CLOCK_SKEW_SECONDS;
}

/** Build non-secret Auth state from a freshly minted token+record response. */
export function authFromTokenResponse(token: string, record: AuthUser): Auth {
  const now = Math.floor(Date.now() / 1000);
  const exp = parseJwtExp(token) ?? now + DEFAULT_TOKEN_LIFETIME_SECONDS;
  const iat = parseJwtIat(token) ?? now;
  return {
    user: {
      id: record.id,
      email: record.email,
      role: record.role,
      status: record.status,
    },
    iat,
    exp,
  };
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

function sessionLifetimeSeconds(auth: Auth): number {
  return auth.iat > 0 && auth.exp > auth.iat
    ? Math.max(auth.exp - auth.iat, 1)
    : DEFAULT_TOKEN_LIFETIME_SECONDS;
}

export function shouldRefreshSoon(auth: Auth): boolean {
  if (!auth.exp) return true;
  const now = Date.now() / 1000;
  const remaining = auth.exp - now;
  if (remaining <= CLOCK_SKEW_SECONDS) return false;
  return remaining <= refreshLeadSeconds(sessionLifetimeSeconds(auth));
}

/** Milliseconds until the session enters its refresh window, capped at 24h. */
export function msUntilRefresh(auth: Auth): number | null {
  if (!auth.exp) return null;
  const now = Date.now() / 1000;
  if (auth.exp - now <= CLOCK_SKEW_SECONDS) return null;
  const refreshAt = auth.exp - refreshLeadSeconds(sessionLifetimeSeconds(auth));
  const delayMs = Math.max(0, Math.ceil((refreshAt - now) * 1000));
  return Math.min(delayMs, MAX_REFRESH_TIMER_MS);
}

async function fetchSessionFromServer(): Promise<Auth | null> {
  const isServer = typeof window === "undefined";
  const headers: Record<string, string> = {};
  if (isServer) {
    const token = readServerAuthToken();
    if (!token || !isTokenUsable(token)) return null;
    headers.Authorization = `Bearer ${token}`;
  }

  const base = await resolveRequestApiBaseUrl();
  const res = await fetch(`${base}/api/panel/session`, {
    method: "GET",
    headers,
    ...(isServer ? {} : { credentials: "include" as const }),
  });
  if (!res.ok) return null;

  const body = (await res.json().catch(() => null)) as PanelSessionResponse | null;
  if (!body?.user?.id) return null;
  const auth: Auth = {
    user: {
      id: body.user.id,
      email: body.user.email,
      role: body.user.role,
      status: body.user.status,
    },
    iat: body.iat ?? 0,
    exp: body.exp ?? 0,
  };
  return isSessionUsable(auth) ? auth : null;
}

/**
 * Resolve the current Auth session for TanStack Router `beforeLoad`.
 * On SSR: verifies the incoming HttpOnly cookie via GET /api/panel/session
 * (0 network calls when no cookie is present) and dehydrates into QueryClient.
 * On the client: reuses the hydrated QueryClient / in-memory session with 0
 * network calls during hydration and SPA navigation.
 */
export async function resolveRouteAuth(queryClient: QueryClient): Promise<Auth | null> {
  if (typeof window === "undefined") {
    return queryClient.ensureQueryData({
      queryKey: SESSION_QUERY_KEY,
      queryFn: fetchSessionFromServer,
      staleTime: Infinity,
    });
  }

  if (clientSessionReady) {
    return isSessionUsable(clientSession) ? clientSession : null;
  }

  const hydrated = queryClient.getQueryData<Auth | null>(SESSION_QUERY_KEY);
  if (hydrated !== undefined) {
    const usable = isSessionUsable(hydrated) ? hydrated : null;
    setClientSession(usable);
    return usable;
  }

  const fetched = await queryClient.ensureQueryData({
    queryKey: SESSION_QUERY_KEY,
    queryFn: fetchSessionFromServer,
    staleTime: Infinity,
  });
  setClientSession(fetched);
  return fetched;
}

async function withRefreshLock<T>(task: () => Promise<T>): Promise<T> {
  if (typeof navigator !== "undefined" && navigator.locks?.request) {
    return navigator.locks.request(REFRESH_LOCK_NAME, task);
  }
  return task();
}

export async function refreshAuthToken(options?: {
  force?: boolean;
  staleExp?: number;
}): Promise<Auth | null> {
  return withRefreshLock(async () => {
    const current = getClientSession();
    if (!current || !isSessionUsable(current)) return null;

    // Another tab may have already rotated the HttpOnly cookie while we waited for the lock.
    if (options?.staleExp && current.exp > options.staleExp) {
      clearSessionRecoveryFailed();
      return current;
    }
    if (!options?.force && !options?.staleExp && !shouldRefreshSoon(current)) {
      clearSessionRecoveryFailed();
      return current;
    }

    const base = await resolveRequestApiBaseUrl();
    const res = await fetch(`${base}/api/collections/users/auth-refresh`, {
      method: "POST",
      credentials: "include",
    });

    const body = (await res.json().catch(() => ({}))) as AuthResponse & {
      message?: string;
    };
    if (!res.ok || !body.token || !body.record) {
      return null;
    }

    const next = authFromTokenResponse(body.token, body.record);
    setClientSession(next);
    clearSessionRecoveryFailed();
    broadcastSessionEvent({ type: "refreshed", session: next });
    return next;
  });
}

let refreshFlight: Promise<Auth | null> | null = null;

export function refreshAuthTokenSingleFlight(options?: {
  force?: boolean;
  staleExp?: number;
}): Promise<Auth | null> {
  if (!refreshFlight) {
    refreshFlight = refreshAuthToken(options).finally(() => {
      refreshFlight = null;
    });
  }
  return refreshFlight;
}

export async function ensureSessionFresh(options?: { force?: boolean }): Promise<Auth | null> {
  const current = getClientSession();
  if (!current || !isSessionUsable(current)) return null;
  if (!options?.force && !shouldRefreshSoon(current)) return current;
  return refreshAuthTokenSingleFlight({ force: options?.force });
}

export async function handleUnauthorized(sentExp?: number | null): Promise<boolean> {
  recoveringCount += 1;
  try {
    const current = getClientSession();
    // If another tab or keepalive already rotated the HttpOnly cookie after this
    // request was sent, retry directly without calling auth-refresh again.
    if (current && isSessionUsable(current) && sentExp && current.exp > sentExp) {
      clearSessionRecoveryFailed();
      return true;
    }

    // PocketBase auth-refresh requires a still-valid JWT; skip a doomed call.
    if (!current || !isSessionUsable(current)) {
      markSessionRecoveryFailed();
      return false;
    }

    // Passkey recovery waits for the user to press the session banner button.
    const auth = await refreshAuthTokenSingleFlight({
      force: true,
      staleExp: sentExp ?? undefined,
    });
    if (auth) {
      clearSessionRecoveryFailed();
      return true;
    }
    markSessionRecoveryFailed();
    return false;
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
    url.includes("/api/panel/logout") ||
    url.includes("/api/panel/session") ||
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
  extraHeaders: HeadersInit | undefined
): Headers {
  const headers = new Headers(baseHeaders);
  if (extraHeaders) {
    new Headers(extraHeaders).forEach((value, key) => {
      headers.set(key, value);
    });
  }
  headers.set(SESSION_RETRY_HEADER, "1");
  return headers;
}

/** Wrap fetch to send cookies in the browser and retry once after silent refresh on 401. */
export function wrapFetchWithSession(baseFetch: typeof fetch): typeof fetch {
  return async (input, init) => {
    const isBrowser = typeof window !== "undefined";
    const effectiveInit: RequestInit | undefined = isBrowser
      ? { credentials: "include", ...init }
      : init;

    const canRetry =
      isBrowser && !isNoSessionRetryUrl(input) && !isRetriedRequest(input, effectiveInit);

    let retryClone: Request | null = null;
    if (canRetry && input instanceof Request) {
      try {
        retryClone = input.clone();
      } catch {
        // Non-cloneable request body — send normally and skip retry on 401.
      }
    }

    const sentExp = canRetry ? (getClientSession()?.exp ?? null) : null;
    const response = await baseFetch(input, effectiveInit);
    if (!canRetry || response.status !== 401) return response;

    const recovered = await handleUnauthorized(sentExp);
    if (!recovered) return response;

    if (input instanceof Request) {
      if (!retryClone) return response;
      const headers = buildRetryHeaders(retryClone.headers, effectiveInit?.headers);
      return baseFetch(new Request(retryClone, { headers, credentials: "include" }));
    }

    const headers = buildRetryHeaders(undefined, effectiveInit?.headers);
    return baseFetch(input, { ...effectiveInit, headers, credentials: "include" });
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
  clientSession = null;
  clientSessionReady = false;
  recoveringCount = 0;
  sessionRecoveryFailed = false;
  refreshFlight = null;
}
