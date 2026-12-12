import {
  clearAuthCookies,
  isTokenUsable,
  readAuthCookieValue,
  readAuthCookieValueClient,
  writeAuthCookie,
} from "./cookie";
import {
  broadcastSessionEvent,
  clearSessionRecoveryFailed,
  ensureSessionFresh,
  wrapFetchWithSession,
} from "./session";
import { fetchPanelConfig, resolveApiBaseUrl } from "./panel-config";
import { localizeApiError } from "~/lib/api-error";
import * as m from "~/paraglide/messages.js";
import type { components } from "./schema";
import type {
  PublicKeyCredentialCreationOptionsJSON,
  PublicKeyCredentialRequestOptionsJSON,
  RegistrationResponseJSON,
} from "@simplewebauthn/browser";

export interface AuthUser {
  id: string;
  email: string;
  role: "admin" | "user";
  status: "active" | "disabled";
}

export interface Auth {
  token: string;
  user: AuthUser;
}

interface AuthResponse {
  token: string;
  record: AuthUser;
}

export interface Passkey {
  id: string;
  name: string;
  transports: string[];
  sign_count: number;
  backup_eligible: boolean;
  backup_state: boolean;
  clone_warning: boolean;
  created: string;
  updated: string;
  last_used_at: string;
}

interface PasskeyOptionsResponse<T> {
  challenge_id: string;
  options: T;
}

export interface OAuthProvider {
  name: string;
  displayName: string;
}

interface OAuthProviderChallenge extends OAuthProvider {
  state: string;
  authURL: string;
  codeVerifier: string;
}

interface AuthMethodsResponse {
  otp?: { enabled?: boolean; duration?: number };
  oauth2?: { enabled?: boolean; providers?: OAuthProviderChallenge[] };
}

/** Sign-in methods the PocketBase users collection offers besides password and passkey. */
export interface LoginMethods {
  emailCode: { enabled: boolean; durationSeconds: number };
  oauthProviders: OAuthProvider[];
}

export type OAuthIntent = "login" | "link";

export interface PendingOAuth {
  intent: OAuthIntent;
  // The user who started a link, so the callback can refuse a switched account.
  userId?: string;
  // Where a login returns afterwards. The callback checks it again.
  returnTo?: string;
  provider: string;
  state: string;
  codeVerifier: string;
  redirectURL: string;
}

const FRESH_PASSWORD_LOGIN_KEY = "hp:fresh-password-login";
const PENDING_OAUTH_LOGIN_KEY = "hp:pending-oauth-login";
// The backend receives the provider redirect, including Apple's form_post,
// and forwards code and state to the frontend /oauth-callback route.
const OAUTH_REDIRECT_PATH = "/api/panel/oauth2-redirect";
const sessionFetch = wrapFetchWithSession(fetch);

function parseAuth(raw: string | null | undefined): Auth | null {
  if (!raw) return null;
  try {
    const data = JSON.parse(raw) as { token?: string; record?: AuthUser };
    if (!data.token || !data.record || !isTokenUsable(data.token)) return null;
    return { token: data.token, user: data.record };
  } catch {
    return null;
  }
}

export function readAuthCookie(): Auth | null {
  return parseAuth(readAuthCookieValue());
}

async function resolveAuthBase(): Promise<string> {
  const config = await fetchPanelConfig();
  let base = resolveApiBaseUrl(config);
  if (!base && typeof window !== "undefined") {
    base = window.location.origin;
  }
  return base.replace(/\/$/, "");
}

export function storeAuthResponse(data: AuthResponse): AuthUser {
  writeAuthCookie(data.token, data.record);
  clearSessionRecoveryFailed();
  broadcastSessionEvent({ type: "refreshed", userId: data.record.id });
  return data.record;
}

function markFreshPasswordLogin(userId: string): void {
  if (typeof sessionStorage === "undefined") return;
  sessionStorage.setItem(FRESH_PASSWORD_LOGIN_KEY, userId);
}

export function consumeFreshPasswordLogin(userId: string): boolean {
  if (typeof sessionStorage === "undefined") return false;
  const stored = sessionStorage.getItem(FRESH_PASSWORD_LOGIN_KEY);
  if (stored !== userId) return false;
  sessionStorage.removeItem(FRESH_PASSWORD_LOGIN_KEY);
  return true;
}

/** A correct password for an account with passkeys, waiting for a Passkey Confirmation. */
export interface PasskeyConfirmation {
  challengeId: string;
  options: PublicKeyCredentialRequestOptionsJSON;
}

export type PasswordLoginResult =
  | { status: "signed-in"; user: AuthUser }
  | { status: "passkey-confirmation"; confirmation: PasskeyConfirmation };

/** The confirmation challenge is used up; the user must enter the password again. */
export class PasskeyConfirmationEndedError extends Error {}

type PasskeyConfirmationRequired = components["schemas"]["PasskeyConfirmationRequired"];

function readPasskeyConfirmation(status: number, body: unknown): PasskeyConfirmation | null {
  if (status !== 401) return null;
  const challenge = (body as Partial<PasskeyConfirmationRequired>).passkey_confirmation;
  if (!challenge?.challenge_id || !challenge.options) return null;
  return {
    challengeId: challenge.challenge_id,
    options: challenge.options as unknown as PublicKeyCredentialRequestOptionsJSON,
  };
}

export async function login(email: string, password: string): Promise<PasswordLoginResult> {
  const base = await resolveAuthBase();
  const res = await fetch(`${base}/api/collections/users/auth-with-password`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ identity: email, password }),
  });

  const body = await res.json().catch(() => ({}));
  const confirmation = readPasskeyConfirmation(res.status, body);
  if (confirmation) return { status: "passkey-confirmation", confirmation };
  if (!res.ok) {
    throw new Error(
      localizeApiError(body.message || m.error_auth_failed({ status: String(res.status) }))
    );
  }

  const data = body as AuthResponse;
  const user = storeAuthResponse(data);
  markFreshPasswordLogin(user.id);
  return { status: "signed-in", user };
}

/**
 * Finishes a password sign-in with one of the account's passkeys. A cancelled
 * browser prompt can be retried with the same challenge; any server rejection
 * uses the challenge up and throws PasskeyConfirmationEndedError.
 */
export async function confirmPasswordLogin(confirmation: PasskeyConfirmation): Promise<AuthUser> {
  const { startAuthentication } = await import("@simplewebauthn/browser");
  const credential = await startAuthentication({ optionsJSON: confirmation.options });
  let auth: AuthResponse;
  try {
    auth = await apiFetch<AuthResponse>("/api/panel/passkeys/confirmation/finish", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ challenge_id: confirmation.challengeId, credential }),
    });
  } catch (error) {
    throw new PasskeyConfirmationEndedError(error instanceof Error ? error.message : String(error));
  }
  return storeAuthResponse(auth);
}

export interface RegisterResult {
  token?: string;
  record?: AuthUser;
  requires_verification: boolean;
  verification_sent?: boolean;
}

/**
 * Self-service registration. Returns the raw result so the caller can branch:
 * a code-backed signup carries token+record (store it and you're logged in),
 * while the open no-code path returns requires_verification=true and the user
 * must confirm the emailed link before they can sign in.
 */
export async function register(
  email: string,
  password: string,
  code?: string
): Promise<RegisterResult> {
  const base = await resolveAuthBase();
  const res = await fetch(`${base}/api/panel/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password, ...(code ? { code } : {}) }),
  });

  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(
      localizeApiError(body.message || m.error_registration_failed({ status: String(res.status) }))
    );
  }

  const result = body as RegisterResult;
  if (result.token && result.record) {
    storeAuthResponse({ token: result.token, record: result.record });
    markFreshPasswordLogin(result.record.id);
  }
  return result;
}

/** Confirms an email-verification token via PocketBase's built-in endpoint. */
export async function confirmVerification(token: string): Promise<void> {
  const base = await resolveAuthBase();
  const res = await fetch(`${base}/api/collections/users/confirm-verification`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ token }),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(
      localizeApiError(body.message || m.error_verification_failed({ status: String(res.status) }))
    );
  }
}

/**
 * Requests a password-reset email via PocketBase's built-in endpoint. PocketBase
 * returns 204 regardless of whether the email matches an account (a measure
 * against email enumeration), so the caller always shows a generic message.
 */
export async function requestPasswordReset(email: string): Promise<void> {
  const base = await resolveAuthBase();
  const res = await fetch(`${base}/api/collections/users/request-password-reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email }),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(
      localizeApiError(body.message || m.error_reset_email_failed({ status: String(res.status) }))
    );
  }
}

/** Confirms a password reset via PocketBase's built-in endpoint. */
export async function confirmPasswordReset(
  token: string,
  password: string,
  passwordConfirm: string
): Promise<void> {
  const base = await resolveAuthBase();
  const res = await fetch(`${base}/api/collections/users/confirm-password-reset`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ token, password, passwordConfirm }),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(
      localizeApiError(
        body.message || m.error_password_reset_failed({ status: String(res.status) })
      )
    );
  }
}

export function clearAuth(): void {
  clearAuthCookies();
  clearSessionRecoveryFailed();
  broadcastSessionEvent({ type: "signed-out" });
}

function fetchAuthMethods(): Promise<AuthMethodsResponse> {
  return apiFetch<AuthMethodsResponse>("/api/collections/users/auth-methods");
}

function oauthChallenges(methods: AuthMethodsResponse): OAuthProviderChallenge[] {
  if (!methods.oauth2?.enabled) return [];
  return methods.oauth2.providers ?? [];
}

/** Reads which email code (OTP) and OAuth2 sign-in methods are enabled in /_/. */
export async function fetchLoginMethods(): Promise<LoginMethods> {
  const methods = await fetchAuthMethods();
  return {
    emailCode: {
      enabled: methods.otp?.enabled ?? false,
      durationSeconds: methods.otp?.duration ?? 0,
    },
    oauthProviders: oauthChallenges(methods).map(({ name, displayName }) => ({
      name,
      displayName,
    })),
  };
}

/**
 * Asks PocketBase to email a one-time sign-in code. Unknown and disabled
 * accounts get a dummy id and no email, so the caller always moves on to the
 * code step and the response reveals nothing about the address.
 */
export async function requestEmailCode(email: string): Promise<string> {
  const { otpId } = await apiFetch<{ otpId: string }>("/api/collections/users/request-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email }),
  });
  return otpId;
}

/** Exchanges an emailed code for a panel session behind the same gate as password login. */
export async function loginWithEmailCode(otpId: string, code: string): Promise<AuthUser> {
  const auth = await apiFetch<AuthResponse>("/api/collections/users/auth-with-otp", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ otpId, password: code }),
  });
  return storeAuthResponse(auth);
}

/**
 * Redirects the browser to the provider's consent page. A fresh state and PKCE
 * verifier are fetched per attempt and kept in sessionStorage until the
 * provider redirects back to the callback route.
 */
export function startOAuthLogin(providerName: string, returnTo?: string): Promise<void> {
  return startOAuthFlow(providerName, { intent: "login", returnTo });
}

/** Starts linking a provider account to the signed-in user, whatever its email. */
export function startOAuthLink(providerName: string, userId: string): Promise<void> {
  return startOAuthFlow(providerName, { intent: "link", userId });
}

async function startOAuthFlow(
  providerName: string,
  target: Pick<PendingOAuth, "intent" | "userId" | "returnTo">
): Promise<void> {
  const challenges = oauthChallenges(await fetchAuthMethods());
  const provider = challenges.find((candidate) => candidate.name === providerName);
  if (!provider) throw new Error(m.auth_oauth_provider_unavailable());

  const redirectURL = `${await resolveAuthBase()}${OAUTH_REDIRECT_PATH}`;
  const pending: PendingOAuth = {
    ...target,
    provider: provider.name,
    state: provider.state,
    codeVerifier: provider.codeVerifier,
    redirectURL,
  };
  sessionStorage.setItem(PENDING_OAUTH_LOGIN_KEY, JSON.stringify(pending));
  window.location.assign(provider.authURL + encodeURIComponent(redirectURL));
}

/** Removes the pending attempt so a callback can run it at most once. */
export function takePendingOAuth(): PendingOAuth | null {
  const raw = sessionStorage.getItem(PENDING_OAUTH_LOGIN_KEY);
  sessionStorage.removeItem(PENDING_OAUTH_LOGIN_KEY);
  if (!raw) return null;
  try {
    const pending = JSON.parse(raw) as PendingOAuth;
    // Attempts stored before linking existed carry no intent.
    return { ...pending, intent: pending.intent ?? "login" };
  } catch {
    return null;
  }
}

/**
 * Exchanges the provider's authorization code. A login stores the new panel
 * session. A link sends the current session token, so PocketBase attaches the
 * identity to the signed-in user even when the provider email differs.
 */
export async function completeOAuth(
  pending: PendingOAuth | null,
  code: string,
  state: string
): Promise<void> {
  if (!pending || pending.state !== state) {
    throw new Error(
      pending?.intent === "link"
        ? m.settings_social_logins_link_invalid()
        : m.auth_oauth_state_mismatch()
    );
  }
  const linking = pending.intent === "link";
  // An expired token would let PocketBase fall back to an email match on another account.
  if (linking && !(await ensureSessionFresh())) {
    throw new Error(m.settings_social_logins_link_session_expired());
  }
  const auth = await apiFetch<AuthResponse>("/api/collections/users/auth-with-oauth2", {
    method: "POST",
    headers: { "Content-Type": "application/json", ...(linking ? authHeaders() : {}) },
    body: JSON.stringify({
      provider: pending.provider,
      code,
      codeVerifier: pending.codeVerifier,
      redirectURL: pending.redirectURL,
    }),
  });
  if (!linking) {
    storeAuthResponse(auth);
    return;
  }
  if (auth.record.id !== pending.userId) {
    throw new Error(m.settings_social_logins_link_failed());
  }
}

export async function loginWithPasskey(): Promise<AuthUser> {
  const { startAuthentication } = await import("@simplewebauthn/browser");
  const challenge = await apiFetch<PasskeyOptionsResponse<PublicKeyCredentialRequestOptionsJSON>>(
    "/api/panel/passkeys/login/options",
    { method: "POST" }
  );
  const credential = await startAuthentication({ optionsJSON: challenge.options });
  const auth = await apiFetch<AuthResponse>("/api/panel/passkeys/login/finish", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      challenge_id: challenge.challenge_id,
      credential,
    }),
  });
  return storeAuthResponse(auth);
}

export async function listPasskeys(userId: string): Promise<Passkey[]> {
  return apiFetch<Passkey[]>(`/api/panel/users/${encodeURIComponent(userId)}/passkeys`, {
    headers: authHeaders(),
  });
}

export async function registerPasskey(
  userId: string,
  name = "Passkey",
  useAutoRegister = false
): Promise<Passkey> {
  const { startRegistration } = await import("@simplewebauthn/browser");
  const challenge = await apiFetch<PasskeyOptionsResponse<PublicKeyCredentialCreationOptionsJSON>>(
    `/api/panel/users/${encodeURIComponent(userId)}/passkeys/registration/options`,
    {
      method: "POST",
      headers: authHeaders(),
    }
  );
  const credential: RegistrationResponseJSON = await startRegistration({
    optionsJSON: challenge.options,
    useAutoRegister,
  });
  return apiFetch<Passkey>(
    `/api/panel/users/${encodeURIComponent(userId)}/passkeys/registration/finish`,
    {
      method: "POST",
      headers: { ...authHeaders(), "Content-Type": "application/json" },
      body: JSON.stringify({
        challenge_id: challenge.challenge_id,
        credential,
        name,
      }),
    }
  );
}

export async function deletePasskey(userId: string, passkeyId: string): Promise<void> {
  await apiFetch(
    `/api/panel/users/${encodeURIComponent(userId)}/passkeys/${encodeURIComponent(passkeyId)}`,
    {
      method: "DELETE",
      headers: authHeaders(),
    }
  );
}

export function isPasskeySoftError(error: unknown): boolean {
  if (!(error instanceof Error)) return false;
  return (
    error.name === "AbortError" ||
    error.name === "NotAllowedError" ||
    error.message.toLowerCase().includes("not allowed") ||
    error.message.toLowerCase().includes("cancel")
  );
}

function authHeaders(): Record<string, string> {
  const raw = readAuthCookieValueClient();
  if (!raw) return {};
  try {
    const { token } = JSON.parse(raw) as { token?: string };
    return token ? { Authorization: token } : {};
  } catch {
    return {};
  }
}

async function apiFetch<T = unknown>(path: string, init: RequestInit = {}): Promise<T> {
  const base = await resolveAuthBase();
  const res = await sessionFetch(`${base}${path}`, init);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(
      localizeApiError(body.message || m.error_request_failed({ status: String(res.status) }))
    );
  }
  return (await res.json()) as T;
}
