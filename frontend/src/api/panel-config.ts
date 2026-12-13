import { createIsomorphicFn } from "@tanstack/react-start";
import { getRequestUrl } from "@tanstack/react-start/server";
import { errorMessage, hostFromBaseUrl, serverLog, statusFromError } from "~/lib/server-log";
import type { components } from "./schema";

export type PanelConfig = components["schemas"]["PanelConfigResponse"];

const BOOTSTRAP_BASE = (import.meta.env.VITE_API_BASE_URL || "").replace(/\/$/, "");

const EMPTY_CONFIG: PanelConfig = {
  api_url: "",
  frontend_url: "",
  passkeys_enabled: false,
  version: "",
};

declare const process:
  | {
      env?: {
        PANEL_SSR_API_BASE_URL?: string;
      };
    }
  | undefined;

let cached: PanelConfig | null = null;
let inflight: Promise<PanelConfig> | null = null;

function isServerRuntime(): boolean {
  return typeof window === "undefined";
}

/** Origin of the in-flight SSR request (honors X-Forwarded-Proto), or "". */
const incomingRequestOrigin = createIsomorphicFn()
  .server((): string => {
    try {
      return getRequestUrl().origin;
    } catch {
      return "";
    }
  })
  .client((): string => "");

export function resolveServerApiBaseUrl(): string {
  if (!isServerRuntime()) return "";
  const runtimeBase =
    typeof process !== "undefined" ? process.env?.PANEL_SSR_API_BASE_URL : undefined;
  const base = (runtimeBase || BOOTSTRAP_BASE).replace(/\/$/, "");
  // Same-origin deployments configure no explicit base; reuse the incoming
  // request's origin so SSR resolves relative API paths like the browser does.
  return base || incomingRequestOrigin();
}

function resolveConfigFetchBase(): string {
  return isServerRuntime() ? resolveServerApiBaseUrl() : BOOTSTRAP_BASE;
}

export function fetchPanelConfig(): Promise<PanelConfig> {
  const server = isServerRuntime();
  if (!server && cached) return Promise.resolve(cached);
  if (!server && inflight) return inflight;

  const base = resolveConfigFetchBase();
  const url = `${base}/api/panel/config`;
  const request = fetch(url)
    .then(async (res) => {
      if (!res.ok) {
        throw Object.assign(new Error(`panel config failed (${res.status})`), {
          status: res.status,
        });
      }
      return (await res.json()) as PanelConfig;
    })
    .then((data) => {
      if (!server) cached = data;
      return data;
    })
    .catch((error: unknown) => {
      if (server) {
        serverLog.error("ssr_panel_config_failed", {
          path: "/api/panel/config",
          host: hostFromBaseUrl(base),
          status: statusFromError(error),
          message: errorMessage(error),
        });
      }
      return EMPTY_CONFIG;
    })
    .finally(() => {
      if (!server) inflight = null;
    });

  if (!server) inflight = request;
  return request;
}

export function resolveApiBaseUrl(config: PanelConfig): string {
  const fromConfig = (config.api_url || "").replace(/\/$/, "");
  return fromConfig || BOOTSTRAP_BASE;
}

export function resolvePanelOrigin(config: PanelConfig): string {
  const api = resolveApiBaseUrl(config);
  if (api) return api;
  if (typeof window !== "undefined") return window.location.origin;
  return "";
}

/** API base URL for outbound fetch calls: internal SSR base on the server, public origin in the browser. */
export async function resolveRequestApiBaseUrl(): Promise<string> {
  if (isServerRuntime()) return resolveServerApiBaseUrl();
  return resolvePanelOrigin(await fetchPanelConfig()).replace(/\/$/, "");
}
