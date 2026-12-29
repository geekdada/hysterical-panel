/// <reference types="vite/client" />

import { useEffect, useState, useSyncExternalStore, type ReactNode } from "react";
import { useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { I18nProvider } from "@react-aria/i18n";
import {
  Link,
  Outlet,
  createRootRouteWithContext,
  HeadContent,
  Scripts,
  useRouter,
  useRouterState,
} from "@tanstack/react-router";
import { Button, Toast } from "@heroui/react";
import { getLocale } from "~/paraglide/runtime";
import * as m from "~/paraglide/messages.js";
import { localizeApiError } from "~/lib/api-error";
import { intlLocale } from "~/lib/locale";
import { safeRedirectPath } from "~/lib/safe-redirect";
import {
  clearAuth,
  consumeFreshPasswordLogin,
  isPasskeySoftError,
  listPasskeys,
  loginWithPasskey,
  registerPasskey,
  type Auth,
} from "~/api/auth";
import { hasLegacyClientAuthCookie } from "~/api/cookie";
import { PanelQueryDevtools } from "~/api/query-provider";
import { panelConfigQueryOptions } from "~/api/queries";
import {
  SESSION_QUERY_KEY,
  clearSessionRecoveryFailed,
  ensureSessionFresh,
  getClientSession,
  getSessionRecoveryFailed,
  msUntilRefresh,
  resolveRouteAuth,
  setClientSession,
  subscribeSessionEvents,
  subscribeSessionRecovery,
} from "~/api/session";
import { readSsrTimeZone, syncTimezoneCookie } from "~/lib/timezone";
import { resolveAppName } from "~/lib/use-app-name";

import "~/styles/globals.css";

export interface RouterContext {
  auth: Auth | null;
  queryClient: QueryClient;
  timeZone: string | null;
}

export const Route = createRootRouteWithContext<RouterContext>()({
  beforeLoad: async ({ context }) => ({
    auth: await resolveRouteAuth(context.queryClient),
    timeZone: readSsrTimeZone(),
  }),
  // Prefetch the config on every page so SSR renders the real app name.
  loader: async ({ context }) => {
    const config = await context.queryClient
      .ensureQueryData(panelConfigQueryOptions())
      .catch(() => undefined);
    return { appName: config?.app_name };
  },
  head: ({ loaderData }) => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: resolveAppName(loaderData?.appName) },
    ],
    links: [
      { rel: "icon", href: "/favicon.ico", sizes: "48x48" },
      { rel: "icon", href: "/favicon.svg", type: "image/svg+xml" },
      { rel: "apple-touch-icon", href: "/apple-touch-icon.png" },
    ],
  }),
  component: RootComponent,
  notFoundComponent: NotFoundComponent,
});

const REFRESH_RETRY_BACKOFF_MS = 60_000;

// Runs synchronously in <head> before the body paints: applies the saved theme
// preference (or the OS color-scheme when "system") onto <html> so the themed
// first paint never flashes, and keeps it in sync when the user flips appearance
// mid-session (like Linear). Self-contained on purpose — it runs before the
// bundle loads, so it can't import src/lib/theme.ts; keep the key + values in sync.
const themeScript = `
(function () {
  try {
    var KEY = "hp:theme";
    var mq = window.matchMedia("(prefers-color-scheme: dark)");
    function resolve() {
      var pref;
      try { pref = localStorage.getItem(KEY); } catch (e) {}
      if (pref !== "light" && pref !== "dark") pref = "system";
      return pref === "system" ? (mq.matches ? "dark" : "light") : pref;
    }
    function apply() {
      var dark = resolve() === "dark";
      var el = document.documentElement;
      el.classList.remove(dark ? "light" : "dark");
      el.classList.add(dark ? "dark" : "light");
      el.setAttribute("data-theme", dark ? "dark" : "light");
      el.style.colorScheme = dark ? "dark" : "light";
    }
    apply();
    mq.addEventListener("change", apply);
  } catch (e) {}
})();
`;

function RootComponent() {
  const locale = intlLocale();
  return (
    <I18nProvider locale={locale}>
      <RootDocument>
        <Toast.Provider placement="bottom" />
        <SessionKeeper />
        <TimezoneCookieSync />
        <SessionRecoveryBanner />
        <Outlet />
        <PanelQueryDevtools />
      </RootDocument>
    </I18nProvider>
  );
}

function NotFoundComponent() {
  const { auth } = Route.useRouteContext();
  return (
    <div className="grid min-h-svh place-items-center bg-background px-4 text-foreground">
      <div className="text-center">
        <p className="text-[13px] font-medium">{m.not_found_title()}</p>
        <p className="mx-auto mt-1 max-w-sm text-xs text-muted">{m.not_found_hint()}</p>
        <div className="mt-4 flex justify-center">
          <Link
            to={auth ? "/" : "/login"}
            className="inline-flex cursor-pointer place-items-center rounded-[5px] border bg-surface-secondary px-3 py-0.5 text-[11px] text-foreground no-underline transition-colors duration-150 hover:bg-surface-tertiary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
          >
            ← {auth ? m.not_found_back() : m.auth_back_to_sign_in()}
          </Link>
        </div>
      </div>
    </div>
  );
}

function RootDocument({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang={getLocale()} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
        <HeadContent />
      </head>
      <body className="bg-background text-foreground antialiased">
        {children}
        <PasskeyAutoEnrollment />
        <Scripts />
      </body>
    </html>
  );
}

function TimezoneCookieSync() {
  useEffect(() => {
    syncTimezoneCookie();
  }, []);
  return null;
}

function SessionKeeper() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { auth } = Route.useRouteContext();
  const userId = auth?.user.id;

  useEffect(() => {
    if (!userId) return;

    let cancelled = false;
    let timeoutId: number | null = null;

    function clearTimer() {
      if (timeoutId !== null) {
        window.clearTimeout(timeoutId);
        timeoutId = null;
      }
    }

    function scheduleNext(fallbackDelayMs?: number) {
      clearTimer();
      if (cancelled) return;
      const current = getClientSession();
      if (!current) return;
      const delay = fallbackDelayMs ?? msUntilRefresh(current);
      if (delay === null) return;
      timeoutId = window.setTimeout(
        () => {
          timeoutId = null;
          void refresh();
        },
        Math.max(delay, 1_000)
      );
    }

    async function refresh(force = false) {
      const previous = getClientSession();
      if (!previous) return;
      const refreshed = await ensureSessionFresh({ force });
      if (cancelled) return;
      if (!refreshed) {
        // Back off on transient failure; visibilitychange still retries immediately.
        scheduleNext(REFRESH_RETRY_BACKOFF_MS);
        return;
      }
      if (refreshed.exp !== previous.exp) {
        queryClient.setQueryData(SESSION_QUERY_KEY, refreshed);
        await router.invalidate();
      }
      scheduleNext();
    }

    // Upgrade any pre-migration non-HttpOnly client cookie to the server-set
    // HttpOnly cookie on first mount without signing the user out.
    void refresh(hasLegacyClientAuthCookie());

    function onVisibilityChange() {
      if (document.visibilityState === "visible") {
        void refresh();
      }
    }

    document.addEventListener("visibilitychange", onVisibilityChange);

    const unsubscribeEvents = subscribeSessionEvents((event) => {
      if (cancelled) return;
      clearSessionRecoveryFailed();
      if (event.type === "signed-out") {
        setClientSession(null);
        clearTimer();
        queryClient.clear();
        queryClient.setQueryData(SESSION_QUERY_KEY, null);
        void router.invalidate();
        return;
      }
      setClientSession(event.session);
      if (event.session.user.id !== userId) {
        queryClient.clear();
        queryClient.setQueryData(SESSION_QUERY_KEY, event.session);
        window.location.href = "/";
        return;
      }
      queryClient.setQueryData(SESSION_QUERY_KEY, event.session);
      scheduleNext();
      void router.invalidate();
    });

    return () => {
      cancelled = true;
      clearTimer();
      document.removeEventListener("visibilitychange", onVisibilityChange);
      unsubscribeEvents();
    };
  }, [userId, queryClient, router]);

  return null;
}

function SessionRecoveryBanner() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { auth } = Route.useRouteContext();
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const configQuery = useQuery(panelConfigQueryOptions());
  const failed = useSyncExternalStore(
    subscribeSessionRecovery,
    getSessionRecoveryFailed,
    () => false
  );
  const [recovering, setRecovering] = useState(false);
  const [recoveryError, setRecoveryError] = useState("");

  if (!auth || !failed || pathname === "/login") return null;

  const currentUserId = auth.user.id;
  const passkeysEnabled = configQuery.data?.passkeys_enabled ?? false;

  async function reconnectWithPasskey() {
    setRecovering(true);
    setRecoveryError("");
    try {
      const user = await loginWithPasskey();
      queryClient.setQueryData(SESSION_QUERY_KEY, getClientSession());
      if (user.id !== currentUserId) {
        // Passkey signed into a different account — clear cached data for the old user.
        queryClient.clear();
        queryClient.setQueryData(SESSION_QUERY_KEY, getClientSession());
        window.location.href = "/";
        return;
      }
      await router.invalidate();
      await queryClient.invalidateQueries();
    } catch (error) {
      if (!isPasskeySoftError(error)) {
        setRecoveryError(
          error instanceof Error ? localizeApiError(error.message) : m.error_session_renew()
        );
      }
    } finally {
      setRecovering(false);
    }
  }

  async function signInAgain() {
    const redirect = safeRedirectPath(`${window.location.pathname}${window.location.search}`);
    await clearAuth();
    queryClient.clear();
    queryClient.setQueryData(SESSION_QUERY_KEY, null);
    void router.navigate({ to: "/login", search: redirect ? { redirect } : {} });
  }

  return (
    <div
      className="border-b border-border bg-danger-soft px-4 py-2 text-[13px] text-danger-soft-foreground sm:px-6"
      role="alert"
    >
      <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-3">
        <span>{passkeysEnabled ? m.session_renewal_message() : m.session_expired_message()}</span>
        <div className="flex flex-wrap items-center gap-2">
          {passkeysEnabled && (
            <Button
              size="sm"
              variant="secondary"
              onPress={reconnectWithPasskey}
              isDisabled={recovering}
            >
              {recovering ? m.session_reconnecting() : m.session_use_passkey()}
            </Button>
          )}
          <Button size="sm" variant="secondary" onPress={signInAgain} isDisabled={recovering}>
            {m.session_sign_in_again()}
          </Button>
        </div>
        {recoveryError && <span className="text-danger-soft-foreground">{recoveryError}</span>}
      </div>
    </div>
  );
}

function PasskeyAutoEnrollment() {
  const { auth } = Route.useRouteContext();
  const userId = auth?.user.id;

  useEffect(() => {
    if (!userId || !consumeFreshPasswordLogin(userId)) return;
    const targetUserId = userId;
    let cancelled = false;

    async function run() {
      try {
        const passkeys = await listPasskeys(targetUserId);
        if (cancelled || passkeys.length > 0) return;
        await registerPasskey(targetUserId, m.user_passkeys_default_name(), true);
      } catch (error) {
        if (!isPasskeySoftError(error)) {
          // The explicit account-page button remains available.
        }
      }
    }

    void run();
    return () => {
      cancelled = true;
      void import("@simplewebauthn/browser").then(({ WebAuthnAbortService }) => {
        WebAuthnAbortService.cancelCeremony();
      });
    };
  }, [userId]);

  return null;
}
