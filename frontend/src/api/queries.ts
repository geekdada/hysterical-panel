import {
  keepPreviousData,
  partialMatchKey,
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { fetchLoginMethods, listPasskeys } from "./auth";
import { apiClient } from "./client";
import { writeAuthCookie } from "./cookie";
import { fetchPanelConfig } from "./panel-config";
import { REFRESH_MS } from "./query-provider";
import {
  broadcastSessionEvent,
  clearSessionRecoveryFailed,
  getSessionRecoveryFailed,
  isSessionAuthError,
  shouldSuppressSessionError,
} from "./session";
import type { components } from "./schema";
import type { OpenAPI3 } from "openapi-typescript";
import type { TrafficRangeQuery } from "~/lib/traffic-range";
import { localizeApiError } from "~/lib/api-error";
import * as m from "~/paraglide/messages.js";
import type {
  AuthenticationResponseJSON,
  PublicKeyCredentialRequestOptionsJSON,
} from "@simplewebauthn/browser";

type ApiResult<T> = {
  data?: T;
  error?: unknown;
  response: Response;
};

type DatabasePrune = components["schemas"]["DatabasePruneResponse"];
type DatabaseStats = components["schemas"]["DatabaseStatsResponse"];
type Node = components["schemas"]["Node"];
type NodeCreateRequest = components["schemas"]["NodeCreateRequest"];
type NodeUpdateRequest = components["schemas"]["NodeUpdateRequest"];
type NodeLive = components["schemas"]["NodeLiveResponse"];
type NodeTest = components["schemas"]["NodeTestResponse"];
type NodeAPISecretReset = components["schemas"]["NodeAPISecretResetResponse"];
type NotificationChannel = components["schemas"]["NotificationChannel"];
type OAuthLink = components["schemas"]["OAuthLink"];
type NotificationChannelCreateRequest = components["schemas"]["NotificationChannelCreateRequest"];
type NotificationChannelUpdateRequest = components["schemas"]["NotificationChannelUpdateRequest"];
type NotificationChannelTestResponse = components["schemas"]["NotificationChannelTestResponse"];
type NotificationChannelRevealResponse = components["schemas"]["NotificationChannelRevealResponse"];
type OIDCClient = components["schemas"]["OIDCClient"];
type OIDCClientCreateRequest = components["schemas"]["OIDCClientCreateRequest"];
type OIDCClientUpdateRequest = components["schemas"]["OIDCClientUpdateRequest"];
type OIDCClientSecretResponse = components["schemas"]["OIDCClientSecretResponse"];
type OIDCAuthorizationRequest = components["schemas"]["OIDCAuthorizationRequest"];
type OIDCAuthorizationDecision = components["schemas"]["OIDCAuthorizationDecision"];
type OIDCGrant = components["schemas"]["OIDCGrant"];
type PasskeyOptionsResponse = components["schemas"]["PasskeyOptionsResponse"];
type NodeTrafficSummary = components["schemas"]["NodeTrafficSummaryResponse"];
type NodeCurrentSpeed = components["schemas"]["NodeCurrentSpeedResponse"];
type UserCurrentSpeed = components["schemas"]["UserCurrentSpeedResponse"];
type PanelConfig = components["schemas"]["PanelConfigResponse"];
type PanelNodeTraffic = components["schemas"]["PanelNodeTrafficResponse"];
type PanelUserTraffic = components["schemas"]["PanelUserTrafficResponse"];
type PanelTraffic = components["schemas"]["PanelTrafficResponse"];
type PanelUser = components["schemas"]["PanelUser"];
type UserDetail = components["schemas"]["UserDetail"];
type UserCreateRequest = components["schemas"]["UserCreateRequest"];
type UserUpdateRequest = components["schemas"]["UserUpdateRequest"];
type UserListResponse = components["schemas"]["UserListResponse"];
type UserStatsResponse = components["schemas"]["UserStatsResponse"];
type TrafficSeries = components["schemas"]["TrafficSeriesResponse"];
type TrafficSummary = components["schemas"]["TrafficSummaryResponse"];
type UserLive = components["schemas"]["LiveResponse"];
type Invitation = components["schemas"]["Invitation"];
type InvitationCreateRequest = components["schemas"]["InvitationCreateRequest"];
type IgnoredConnectionIP = components["schemas"]["IgnoredConnectionIP"];
type IgnoredConnectionIPCreateRequest = components["schemas"]["IgnoredConnectionIPCreateRequest"];
type ResourceLink = components["schemas"]["ResourceLink"];
type ManagedResourceLink = components["schemas"]["ManagedResourceLink"];
type ResourceLinkCreateRequest = components["schemas"]["ResourceLinkCreateRequest"];
type ResourceLinkUpdateRequest = components["schemas"]["ResourceLinkUpdateRequest"];
type ResourceLinkVisitResponse = components["schemas"]["ResourceLinkVisitResponse"];
type Announcement = components["schemas"]["Announcement"];
type AnnouncementSummary = components["schemas"]["AnnouncementSummary"];
type AnnouncementListResponse = components["schemas"]["AnnouncementListResponse"];
type PinnedAnnouncementsResponse = components["schemas"]["PinnedAnnouncementsResponse"];
type ManagedAnnouncement = components["schemas"]["ManagedAnnouncement"];
type ManagedAnnouncementDetail = components["schemas"]["ManagedAnnouncementDetail"];
type AnnouncementCreateRequest = components["schemas"]["AnnouncementCreateRequest"];
type AnnouncementUpdateRequest = components["schemas"]["AnnouncementUpdateRequest"];
type AppSettings = components["schemas"]["SettingsResponse"];
type SettingsUpdateRequest = components["schemas"]["SettingsUpdateRequest"];
type ManagementAPIToken = components["schemas"]["ManagementAPITokenResponse"];
type Monitor = components["schemas"]["Monitor"];
type MonitorCreateRequest = components["schemas"]["MonitorCreateRequest"];
type MonitorUpdateRequest = components["schemas"]["MonitorUpdateRequest"];
type Alert = components["schemas"]["Alert"];
type AlertListResponse = components["schemas"]["AlertListResponse"];
type AlertSummaryResponse = components["schemas"]["AlertSummaryResponse"];
type SubscriptionType = components["schemas"]["SubscriptionType"];
type SubscriptionTypeCreateRequest = components["schemas"]["SubscriptionTypeCreateRequest"];
type SubscriptionTypeUpdateRequest = components["schemas"]["SubscriptionTypeUpdateRequest"];
type UserSubscription = components["schemas"]["UserSubscription"];
type EmailSendout = components["schemas"]["EmailSendout"];
type EmailSendoutDetail = components["schemas"]["EmailSendoutDetail"];
type EmailSendoutRecipient = components["schemas"]["EmailSendoutRecipient"];
type EmailSendoutCandidate = components["schemas"]["EmailSendoutRecipientCandidate"];
type EmailSendoutContext = components["schemas"]["EmailSendoutContextResponse"];
type EmailSendoutCreateRequest = components["schemas"]["EmailSendoutCreateRequest"];
type EmailSendoutResendResponse = components["schemas"]["EmailSendoutResendResponse"];
type AutomaticEmailsResponse = components["schemas"]["AutomaticEmailsResponse"];
type AutomaticEmailDetail = components["schemas"]["AutomaticEmailKindDetail"];
type AutomaticEmailTemplateRequest = components["schemas"]["AutomaticEmailTemplateRequest"];
type AutomaticEmailKindUpdateRequest = components["schemas"]["AutomaticEmailKindUpdateRequest"];
export type SendoutAutomaticKind = NonNullable<EmailSendout["automatic_kind"]>;
// Kinds with an editable template. The Daily Traffic Report has a fixed one.
export type AutomaticEmailKind = Exclude<SendoutAutomaticKind, "daily_traffic_report">;
export type DailyTrafficReport = components["schemas"]["DailyTrafficReportResponse"];
type DailyTrafficReportUpdateRequest = components["schemas"]["DailyTrafficReportUpdateRequest"];
type DailyTrafficReportTestRequest = components["schemas"]["DailyTrafficReportTestRequest"];
export type EmailSendoutSource = EmailSendout["source"];
type RecipientStatus = NonNullable<EmailSendoutRecipient["status"]>;

export type {
  Invitation,
  OAuthLink,
  InvitationCreateRequest,
  IgnoredConnectionIP,
  IgnoredConnectionIPCreateRequest,
  ResourceLink,
  ManagedResourceLink,
  ResourceLinkCreateRequest,
  ResourceLinkUpdateRequest,
  Announcement,
  AnnouncementSummary,
  AnnouncementListResponse,
  PinnedAnnouncementsResponse,
  ManagedAnnouncement,
  ManagedAnnouncementDetail,
  AnnouncementCreateRequest,
  AnnouncementUpdateRequest,
  AppSettings,
  SettingsUpdateRequest,
  ManagementAPIToken,
  NotificationChannel,
  NotificationChannelCreateRequest,
  NotificationChannelUpdateRequest,
  NotificationChannelTestResponse,
  NotificationChannelRevealResponse,
  OIDCClient,
  OIDCClientCreateRequest,
  OIDCClientUpdateRequest,
  OIDCClientSecretResponse,
  OIDCAuthorizationRequest,
  OIDCAuthorizationDecision,
  OIDCGrant,
  Monitor,
  MonitorCreateRequest,
  MonitorUpdateRequest,
  Alert,
  AlertListResponse,
  AlertSummaryResponse,
  SubscriptionType,
  SubscriptionTypeCreateRequest,
  SubscriptionTypeUpdateRequest,
  UserSubscription,
  EmailSendout,
  EmailSendoutDetail,
  EmailSendoutRecipient,
  EmailSendoutCandidate,
  EmailSendoutContext,
  EmailSendoutCreateRequest,
  EmailSendoutResendResponse,
  RecipientStatus,
  AutomaticEmailsResponse,
  AutomaticEmailDetail,
};

export { REFRESH_MS };

export class PanelApiError extends Error {
  constructor(
    message: string,
    readonly status?: number
  ) {
    super(message);
    this.name = "PanelApiError";
  }
}

export type { TrafficRangeQuery };

export type NodeOverviewData = {
  node: Node | null;
  series: TrafficSeries | null;
  summary: NodeTrafficSummary | null;
};

export type UserOverviewData = {
  series: TrafficSeries | null;
  summary: TrafficSummary | null;
  user: UserDetail | null;
};

export type UsersListQuery = {
  page: number;
  per_page: number;
  search: string;
  sort: string;
};

export type AnalyticsOverviewData = {
  nodeTraffic: PanelNodeTraffic | null;
  series: TrafficSeries | null;
};

export type UserTrafficSort = "total" | "tx" | "rx";

export type { UserListResponse, UserStatsResponse };

export const queryKeys = {
  all: ["panel"] as const,
  analyticsBase: () => [...queryKeys.all, "analytics"] as const,
  analyticsOverview: (range: TrafficRangeQuery | null) =>
    [
      ...queryKeys.analyticsBase(),
      "overview",
      range?.granularity ?? "",
      range?.from ?? "",
      range?.to ?? "",
    ] as const,
  analyticsTopUsersRange: (range: TrafficRangeQuery) =>
    [...queryKeys.analyticsBase(), "top-users", range.from, range.to] as const,
  analyticsTopUsers: (range: TrafficRangeQuery, sort: UserTrafficSort) =>
    [...queryKeys.analyticsTopUsersRange(range), sort] as const,
  config: () => [...queryKeys.all, "config"] as const,
  loginMethods: () => [...queryKeys.all, "login-methods"] as const,
  userOAuthLinks: (userId: string) => [...queryKeys.all, "users", userId, "oauth-links"] as const,
  userPasskeys: (userId: string) => [...queryKeys.all, "users", userId, "passkeys"] as const,
  dashboardBase: () => [...queryKeys.all, "dashboard"] as const,
  dashboardNodes: () => [...queryKeys.dashboardBase(), "nodes"] as const,
  dashboardNodeTraffic: (range: TrafficRangeQuery | null) =>
    [...queryKeys.dashboardBase(), "nodes", "traffic", range?.from ?? "", range?.to ?? ""] as const,
  dashboardTraffic: (range: TrafficRangeQuery | null) =>
    [...queryKeys.dashboardBase(), "traffic", range?.from ?? "", range?.to ?? ""] as const,
  userStats: () => [...queryKeys.dashboardBase(), "users", "stats"] as const,
  usersList: (query: UsersListQuery) =>
    [
      ...queryKeys.all,
      "users",
      "list",
      query.page,
      query.per_page,
      query.search,
      query.sort,
    ] as const,
  databaseStats: () => [...queryKeys.all, "database", "stats"] as const,
  invitations: () => [...queryKeys.all, "invitations"] as const,
  ignoredConnectionIPs: () => [...queryKeys.all, "ignored-connection-ips"] as const,
  resourceLinks: () => [...queryKeys.all, "resource-links"] as const,
  managedResourceLinks: () => [...queryKeys.all, "resource-links", "manage"] as const,
  announcements: () => [...queryKeys.all, "announcements"] as const,
  pinnedAnnouncements: () => [...queryKeys.announcements(), "pinned"] as const,
  announcementPage: (page: number) => [...queryKeys.announcements(), "page", page] as const,
  announcement: (id: string) => [...queryKeys.announcements(), "detail", id] as const,
  managedAnnouncements: () => [...queryKeys.announcements(), "manage"] as const,
  managedAnnouncement: (id: string) => [...queryKeys.managedAnnouncements(), id] as const,
  notificationChannels: () => [...queryKeys.all, "notification-channels"] as const,
  oidcClients: () => [...queryKeys.all, "oidc-clients"] as const,
  oidcRequest: (handle: string) => [...queryKeys.all, "oidc-requests", handle] as const,
  userOIDCGrants: (userId: string) => [...queryKeys.all, "users", userId, "oidc-grants"] as const,
  emailSendouts: () => [...queryKeys.all, "email-sendouts"] as const,
  emailSendoutsBySource: (source: EmailSendoutSource) =>
    [...queryKeys.emailSendouts(), "source", source] as const,
  automaticEmails: () => [...queryKeys.all, "automatic-emails"] as const,
  automaticEmail: (kind: AutomaticEmailKind) => [...queryKeys.automaticEmails(), kind] as const,
  dailyTrafficReport: () => [...queryKeys.all, "daily-traffic-report"] as const,
  emailSendoutContext: () => [...queryKeys.emailSendouts(), "context"] as const,
  emailSendoutCandidates: (search: string) =>
    [...queryKeys.emailSendouts(), "candidates", search] as const,
  emailSendout: (id: string) => [...queryKeys.emailSendouts(), id] as const,
  emailSendoutRecipients: (id: string, status: RecipientStatus | "") =>
    [...queryKeys.emailSendouts(), id, "recipients", status] as const,
  monitors: () => [...queryKeys.all, "monitors"] as const,
  alertsBase: () => [...queryKeys.all, "alerts"] as const,
  alerts: (query?: AlertsQuery) =>
    [
      ...queryKeys.alertsBase(),
      "list",
      query?.page ?? 1,
      query?.per_page ?? 25,
      query?.status ?? "",
      query?.severity ?? "",
    ] as const,
  alertSummary: () => [...queryKeys.alertsBase(), "summary"] as const,
  nodeAlerts: (nodeId: string) => [...queryKeys.all, "nodes", nodeId, "alerts"] as const,
  userAlerts: (userId: string) => [...queryKeys.all, "users", userId, "alerts"] as const,
  settings: () => [...queryKeys.all, "settings"] as const,
  managementApiSpec: () => [...queryKeys.all, "management-api-spec"] as const,
  subscriptionTypes: () => [...queryKeys.all, "subscription-types"] as const,
  userSubscriptions: (userId: string) =>
    [...queryKeys.all, "users", userId, "subscriptions"] as const,
  nodeLive: (nodeId: string) => [...queryKeys.all, "nodes", nodeId, "live"] as const,
  nodeCurrentSpeed: (nodeId: string) =>
    [...queryKeys.all, "nodes", nodeId, "current-speed"] as const,
  nodeOverview: (nodeId: string, range: TrafficRangeQuery | null) =>
    [
      ...queryKeys.all,
      "nodes",
      nodeId,
      "overview",
      range?.granularity ?? "",
      range?.from ?? "",
      range?.to ?? "",
    ] as const,
  userLive: (userId: string) => [...queryKeys.all, "users", userId, "live"] as const,
  userCurrentSpeed: (userId: string) =>
    [...queryKeys.all, "users", userId, "current-speed"] as const,
  userOverview: (userId: string, range: TrafficRangeQuery | null) =>
    [
      ...queryKeys.all,
      "users",
      userId,
      "overview",
      range?.granularity ?? "",
      range?.from ?? "",
      range?.to ?? "",
    ] as const,
};

export function panelConfigQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.config(),
    queryFn: fetchPanelConfig,
  });
}

export function loginMethodsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.loginMethods(),
    queryFn: fetchLoginMethods,
  });
}

export function oauthProvidersQueryOptions() {
  return queryOptions({
    ...loginMethodsQueryOptions(),
    select: (methods) => methods.oauthProviders,
  });
}

export function userPasskeysQueryOptions(userId: string) {
  return queryOptions({
    queryKey: queryKeys.userPasskeys(userId),
    queryFn: () => listPasskeys(userId),
  });
}

export function fetchUserOAuthLinks(userId: string): Promise<OAuthLink[]> {
  return apiRequest<OAuthLink[]>(
    apiClient.GET("/api/panel/users/{id}/oauth-links", { params: { path: { id: userId } } })
  );
}

export function deleteUserOAuthLink(userId: string, linkId: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/users/{id}/oauth-links/{linkId}", {
      params: { path: { id: userId, linkId } },
    }),
    m.error_social_login_unlink()
  );
}

export function userOAuthLinksQueryOptions(userId: string) {
  return queryOptions({
    queryKey: queryKeys.userOAuthLinks(userId),
    queryFn: () => fetchUserOAuthLinks(userId),
  });
}

export function fetchDashboardNodes(): Promise<Node[]> {
  return apiRequest<Node[]>(apiClient.GET("/api/panel/nodes"));
}

export function dashboardNodesQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.dashboardNodes(),
    queryFn: fetchDashboardNodes,
    refetchInterval: REFRESH_MS,
  });
}

export function fetchDashboardNodeTraffic(
  range: TrafficRangeQuery
): Promise<PanelNodeTraffic | null> {
  return apiRequest<PanelNodeTraffic | null>(
    apiClient.GET("/api/panel/nodes/traffic/summary", {
      params: { query: { from: range.from, to: range.to } },
    })
  );
}

export function dashboardNodeTrafficQueryOptions(range: TrafficRangeQuery) {
  return queryOptions({
    queryKey: queryKeys.dashboardNodeTraffic(range),
    queryFn: () => fetchDashboardNodeTraffic(range),
    refetchInterval: REFRESH_MS,
  });
}

export function fetchUserStats(): Promise<UserStatsResponse> {
  return apiRequest<UserStatsResponse>(apiClient.GET("/api/panel/users/stats"));
}

export function fetchUsersList(query: UsersListQuery): Promise<UserListResponse> {
  return apiRequest<UserListResponse>(
    apiClient.GET("/api/panel/users", {
      params: {
        query: {
          page: query.page,
          per_page: query.per_page,
          search: query.search || undefined,
          sort: query.sort || undefined,
        },
      },
    })
  );
}

export function userStatsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.userStats(),
    queryFn: fetchUserStats,
    refetchInterval: REFRESH_MS,
  });
}

export function usersListQueryOptions(query: UsersListQuery) {
  return queryOptions({
    queryKey: queryKeys.usersList(query),
    queryFn: () => fetchUsersList(query),
    refetchInterval: REFRESH_MS,
  });
}

export function createUser(body: UserCreateRequest): Promise<PanelUser> {
  return apiRequest<PanelUser>(
    apiClient.POST("/api/panel/users", { body }),
    m.error_user_create(),
    m.error_user_create_network()
  );
}

export function updateUserStatus(id: string, status: "active" | "disabled"): Promise<UserDetail> {
  return apiRequest<UserDetail>(
    apiClient.PATCH("/api/panel/users/{id}", {
      params: { path: { id } },
      body: { status },
    }),
    m.error_user_update(),
    m.error_user_update_network()
  );
}

export function updateUser(id: string, body: Partial<UserUpdateRequest>): Promise<UserDetail> {
  return apiRequest<UserDetail>(
    apiClient.PATCH("/api/panel/users/{id}", {
      params: { path: { id } },
      body,
    }),
    m.error_user_update(),
    m.error_user_update_network()
  );
}

export function fetchSubscriptionTypes(): Promise<SubscriptionType[]> {
  return apiRequest<SubscriptionType[]>(apiClient.GET("/api/panel/subscription-types"));
}

export function subscriptionTypesQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.subscriptionTypes(),
    queryFn: fetchSubscriptionTypes,
  });
}

export function createSubscriptionType(
  body: SubscriptionTypeCreateRequest
): Promise<SubscriptionType> {
  return apiRequest<SubscriptionType>(apiClient.POST("/api/panel/subscription-types", { body }));
}

export function updateSubscriptionType(
  id: string,
  body: SubscriptionTypeUpdateRequest
): Promise<SubscriptionType> {
  return apiRequest<SubscriptionType>(
    apiClient.PATCH("/api/panel/subscription-types/{id}", { params: { path: { id } }, body })
  );
}

export function deleteSubscriptionType(id: string): Promise<void> {
  return apiRequest<void>(
    apiClient.DELETE("/api/panel/subscription-types/{id}", { params: { path: { id } } })
  );
}

export function fetchUserSubscriptions(id: string): Promise<UserSubscription[]> {
  return apiRequest<UserSubscription[]>(
    apiClient.GET("/api/panel/users/{id}/subscriptions", { params: { path: { id } } })
  );
}

export function userSubscriptionsQueryOptions(id: string) {
  return queryOptions({
    queryKey: queryKeys.userSubscriptions(id),
    queryFn: () => fetchUserSubscriptions(id),
    refetchInterval: REFRESH_MS,
  });
}

export function grantSubscription(id: string, subscriptionType: string): Promise<UserSubscription> {
  return apiRequest<UserSubscription>(
    apiClient.POST("/api/panel/users/{id}/subscriptions", {
      params: { path: { id } },
      body: { subscription_type: subscriptionType },
    })
  );
}

export function topUpSubscription(
  id: string,
  subscriptionId: string,
  allowanceBytes: number
): Promise<UserSubscription> {
  return apiRequest<UserSubscription>(
    apiClient.POST("/api/panel/users/{id}/subscriptions/{subscriptionId}/top-up", {
      params: { path: { id, subscriptionId } },
      body: { allowance_bytes: allowanceBytes },
    })
  );
}

export function rescheduleSubscription(
  id: string,
  subscriptionId: string,
  startsAt: string
): Promise<UserSubscription[]> {
  return apiRequest<UserSubscription[]>(
    apiClient.POST("/api/panel/users/{id}/subscriptions/{subscriptionId}/reschedule", {
      params: { path: { id, subscriptionId } },
      body: { starts_at: startsAt },
    })
  );
}

export function terminateSubscription(id: string, subscriptionId: string): Promise<void> {
  return apiRequest<void>(
    apiClient.DELETE("/api/panel/users/{id}/subscriptions/{subscriptionId}", {
      params: { path: { id, subscriptionId } },
    })
  );
}

export function resetUserAuthString(id: string): Promise<PanelUser> {
  return apiRequest<PanelUser>(
    apiClient.POST("/api/panel/users/{id}/reset-auth-string", {
      params: { path: { id } },
    }),
    m.error_user_reset_auth(),
    m.error_user_reset_auth_network()
  );
}

/**
 * Sets a new password for the signed-in user. The backend signs out every other
 * session and returns a replacement token, which keeps this one signed in.
 */
export async function changeOwnPassword(
  id: string,
  password: string,
  passwordConfirm: string
): Promise<void> {
  const auth = await apiRequest<components["schemas"]["PanelAuthResponse"]>(
    apiClient.POST("/api/panel/users/{id}/password", {
      params: { path: { id } },
      body: { password, password_confirm: passwordConfirm },
    }),
    m.error_password_change(),
    m.error_password_change_network()
  );
  if (!auth.token) throw new Error(m.error_password_change());
  writeAuthCookie(auth.token, auth.record);
  clearSessionRecoveryFailed();
  broadcastSessionEvent({ type: "refreshed", userId: id });
}

export function fetchDashboardTraffic(range: TrafficRangeQuery): Promise<PanelTraffic | null> {
  return apiRequest<PanelTraffic | null>(
    apiClient.GET("/api/panel/traffic", {
      params: { query: { from: range.from, to: range.to } },
    })
  );
}

export function dashboardTrafficQueryOptions(range: TrafficRangeQuery) {
  return queryOptions({
    queryKey: queryKeys.dashboardTraffic(range),
    queryFn: () => fetchDashboardTraffic(range),
    refetchInterval: REFRESH_MS,
  });
}

export function analyticsOverviewQueryOptions(range: TrafficRangeQuery) {
  return queryOptions({
    queryKey: queryKeys.analyticsOverview(range),
    queryFn: () => fetchAnalyticsOverview(range),
  });
}

export function analyticsTopUsersQueryOptions(range: TrafficRangeQuery, sort: UserTrafficSort) {
  return queryOptions({
    queryKey: queryKeys.analyticsTopUsers(range, sort),
    queryFn: () =>
      apiRequest<PanelUserTraffic>(
        apiClient.GET("/api/panel/users/traffic/summary", {
          params: { query: { from: range.from, sort, to: range.to } },
        })
      ),
    // Rows stay visible while re-sorting. Rows from another range would be wrong.
    placeholderData: (previous, previousQuery) =>
      previousQuery &&
      partialMatchKey(previousQuery.queryKey, queryKeys.analyticsTopUsersRange(range))
        ? previous
        : undefined,
  });
}

export function fetchPanelTrafficSeries(range: TrafficRangeQuery): Promise<TrafficSeries | null> {
  return apiRequest<TrafficSeries | null>(
    apiClient.GET("/api/panel/traffic/series", {
      params: {
        query: {
          from: range.from,
          granularity: range.granularity,
          to: range.to,
        },
      },
    })
  );
}

export async function fetchAnalyticsOverview(
  range: TrafficRangeQuery
): Promise<AnalyticsOverviewData> {
  const [nodeTraffic, series] = await Promise.all([
    fetchDashboardNodeTraffic(range),
    fetchPanelTrafficSeries(range),
  ]);

  return { nodeTraffic, series };
}

export function fetchDatabaseStats(): Promise<DatabaseStats | null> {
  return apiRequest<DatabaseStats | null>(apiClient.GET("/api/panel/database/stats"));
}

export function databaseStatsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.databaseStats(),
    queryFn: fetchDatabaseStats,
    refetchInterval: REFRESH_MS,
  });
}

export function pruneDatabaseTraffic(): Promise<DatabasePrune> {
  return apiRequest<DatabasePrune>(
    apiClient.POST("/api/panel/database/prune"),
    m.error_database_prune(),
    m.error_database_prune_network()
  );
}

export async function fetchNodeOverview(
  nodeId: string,
  range: TrafficRangeQuery
): Promise<NodeOverviewData> {
  const [node, summary, series] = await Promise.all([
    apiRequest<Node | null>(
      apiClient.GET("/api/panel/nodes/{id}", {
        params: { path: { id: nodeId } },
      })
    ),
    apiRequest<NodeTrafficSummary | null>(
      apiClient.GET("/api/panel/nodes/{id}/traffic/summary", {
        params: {
          path: { id: nodeId },
          query: { from: range.from, to: range.to },
        },
      })
    ),
    apiRequest<TrafficSeries | null>(
      apiClient.GET("/api/panel/nodes/{id}/traffic/series", {
        params: {
          path: { id: nodeId },
          query: {
            from: range.from,
            granularity: range.granularity,
            to: range.to,
          },
        },
      })
    ),
  ]);

  return { node, series, summary };
}

export function nodeOverviewQueryOptions(nodeId: string, range: TrafficRangeQuery) {
  return queryOptions({
    queryKey: queryKeys.nodeOverview(nodeId, range),
    queryFn: () => fetchNodeOverview(nodeId, range),
    refetchInterval: REFRESH_MS,
  });
}

export async function fetchUserOverview(
  userId: string,
  range: TrafficRangeQuery
): Promise<UserOverviewData> {
  const [user, summary, series] = await Promise.all([
    apiRequest<UserDetail | null>(
      apiClient.GET("/api/panel/users/{id}", {
        params: { path: { id: userId } },
      })
    ),
    apiRequest<TrafficSummary | null>(
      apiClient.GET("/api/panel/users/{id}/traffic/summary", {
        params: {
          path: { id: userId },
          query: { from: range.from, to: range.to },
        },
      })
    ),
    apiRequest<TrafficSeries | null>(
      apiClient.GET("/api/panel/users/{id}/traffic/series", {
        params: {
          path: { id: userId },
          query: {
            from: range.from,
            granularity: range.granularity,
            to: range.to,
          },
        },
      })
    ),
  ]);

  return { series, summary, user };
}

export function userOverviewQueryOptions(userId: string, range: TrafficRangeQuery) {
  return queryOptions({
    queryKey: queryKeys.userOverview(userId, range),
    queryFn: () => fetchUserOverview(userId, range),
    refetchInterval: REFRESH_MS,
  });
}

export function nodeCurrentSpeedQueryOptions(nodeId: string) {
  return queryOptions({
    queryKey: queryKeys.nodeCurrentSpeed(nodeId),
    queryFn: () =>
      apiRequest<NodeCurrentSpeed | null>(
        apiClient.GET("/api/panel/nodes/{id}/current-speed", {
          params: { path: { id: nodeId } },
        })
      ),
    refetchInterval: REFRESH_MS,
  });
}

export function userCurrentSpeedQueryOptions(userId: string) {
  return queryOptions({
    queryKey: queryKeys.userCurrentSpeed(userId),
    queryFn: () =>
      apiRequest<UserCurrentSpeed | null>(
        apiClient.GET("/api/panel/users/{id}/current-speed", {
          params: { path: { id: userId } },
        })
      ),
    refetchInterval: REFRESH_MS,
  });
}

export function fetchNodeLive(nodeId: string): Promise<NodeLive | null> {
  return apiRequest<NodeLive | null>(
    apiClient.GET("/api/panel/nodes/{id}/live", {
      params: { path: { id: nodeId } },
    }),
    m.error_api_unreachable(),
    m.error_streams_network()
  );
}

export function fetchUserLive(userId: string): Promise<UserLive | null> {
  return apiRequest<UserLive | null>(
    apiClient.GET("/api/panel/users/{id}/live", {
      params: { path: { id: userId } },
    }),
    m.error_api_unreachable(),
    m.error_streams_network()
  );
}

export function createNode(body: NodeCreateRequest): Promise<Node> {
  return apiRequest<Node>(
    apiClient.POST("/api/panel/nodes", { body }),
    m.error_node_create(),
    m.error_node_create_network()
  );
}

export function testNode(nodeId: string): Promise<NodeTest> {
  return apiRequest<NodeTest>(
    apiClient.POST("/api/panel/nodes/{id}/test", {
      params: { path: { id: nodeId } },
    }),
    m.error_node_test(),
    m.error_node_test_network()
  );
}

export function updateNode(nodeId: string, body: NodeUpdateRequest): Promise<Node> {
  return apiRequest<Node>(
    apiClient.PATCH("/api/panel/nodes/{id}", {
      params: { path: { id: nodeId } },
      body,
    }),
    m.error_node_update(),
    m.error_node_update_network()
  );
}

export function deleteNode(nodeId: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/nodes/{id}", {
      params: { path: { id: nodeId } },
    }),
    m.error_node_delete(),
    m.error_node_delete_network()
  );
}

export function resetNodeAPISecret(nodeId: string): Promise<NodeAPISecretReset> {
  return apiRequest<NodeAPISecretReset>(
    apiClient.POST("/api/panel/nodes/{id}/reset-api-secret", {
      params: { path: { id: nodeId } },
    }),
    m.error_node_reset_api_secret(),
    m.error_node_reset_api_secret_network()
  );
}

export function fetchSettings(): Promise<AppSettings> {
  return apiRequest<AppSettings>(apiClient.GET("/api/panel/settings"), m.error_settings_load());
}

export function fetchManagementApiSpec(): Promise<OpenAPI3> {
  return apiRequest<OpenAPI3>(
    apiClient.GET("/api/panel/management-api/openapi.json"),
    m.mgmt_api_spec_load_error()
  );
}

export function managementApiSpecQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.managementApiSpec(),
    queryFn: fetchManagementApiSpec,
    staleTime: Infinity,
  });
}

export function settingsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.settings(),
    queryFn: fetchSettings,
  });
}

export function updateSettings(body: SettingsUpdateRequest): Promise<AppSettings> {
  return apiRequest<AppSettings>(
    apiClient.PATCH("/api/panel/settings", { body }),
    m.error_settings_update(),
    m.error_settings_update_network()
  );
}

export function rotateManagementApiToken(): Promise<ManagementAPIToken> {
  return apiRequest<ManagementAPIToken>(
    apiClient.POST("/api/panel/management-api/rotate"),
    m.error_mgmt_token_rotate(),
    m.error_mgmt_token_rotate_network()
  );
}

export function fetchInvitations(): Promise<Invitation[]> {
  return apiRequest<Invitation[]>(
    apiClient.GET("/api/panel/invitations"),
    m.error_invitations_load()
  );
}

export function invitationsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.invitations(),
    queryFn: fetchInvitations,
    refetchInterval: REFRESH_MS,
  });
}

export function createInvitation(body: InvitationCreateRequest): Promise<Invitation> {
  return apiRequest<Invitation>(
    apiClient.POST("/api/panel/invitations", { body }),
    m.error_invitation_create(),
    m.error_invitation_create_network()
  );
}

export function deleteInvitation(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/invitations/{id}", {
      params: { path: { id } },
    }),
    m.error_invitation_delete(),
    m.error_invitation_delete_network()
  );
}

export function fetchIgnoredConnectionIPs(): Promise<IgnoredConnectionIP[]> {
  return apiRequest<IgnoredConnectionIP[]>(
    apiClient.GET("/api/panel/ignored-connection-ips"),
    m.error_ignored_ips_load()
  );
}

export function ignoredConnectionIPsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.ignoredConnectionIPs(),
    queryFn: fetchIgnoredConnectionIPs,
  });
}

export function createIgnoredConnectionIP(
  body: IgnoredConnectionIPCreateRequest
): Promise<IgnoredConnectionIP> {
  return apiRequest<IgnoredConnectionIP>(
    apiClient.POST("/api/panel/ignored-connection-ips", { body }),
    m.error_ignored_ip_create(),
    m.error_ignored_ip_create_network()
  );
}

export function deleteIgnoredConnectionIP(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/ignored-connection-ips/{id}", {
      params: { path: { id } },
    }),
    m.error_ignored_ip_delete(),
    m.error_ignored_ip_delete_network()
  );
}

export function fetchResourceLinks(): Promise<ResourceLink[]> {
  return apiRequest<ResourceLink[]>(
    apiClient.GET("/api/panel/resource-links"),
    m.error_resource_links_load()
  );
}

export function resourceLinksQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.resourceLinks(),
    queryFn: fetchResourceLinks,
  });
}

export function fetchManagedResourceLinks(): Promise<ManagedResourceLink[]> {
  return apiRequest<ManagedResourceLink[]>(
    apiClient.GET("/api/panel/resource-links/manage"),
    m.error_resource_links_load()
  );
}

export function managedResourceLinksQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.managedResourceLinks(),
    queryFn: fetchManagedResourceLinks,
  });
}

export function createResourceLink(body: ResourceLinkCreateRequest): Promise<ManagedResourceLink> {
  return apiRequest<ManagedResourceLink>(
    apiClient.POST("/api/panel/resource-links", { body }),
    m.error_resource_link_save(),
    m.error_resource_link_save_network()
  );
}

export function updateResourceLink(
  id: string,
  body: ResourceLinkUpdateRequest
): Promise<ManagedResourceLink> {
  return apiRequest<ManagedResourceLink>(
    apiClient.PATCH("/api/panel/resource-links/{id}", {
      params: { path: { id } },
      body,
    }),
    m.error_resource_link_save(),
    m.error_resource_link_save_network()
  );
}

export function deleteResourceLink(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/resource-links/{id}", {
      params: { path: { id } },
    }),
    m.error_resource_link_delete(),
    m.error_resource_link_delete_network()
  );
}

export async function reorderResourceLinks(ids: string[]): Promise<ManagedResourceLink[]> {
  try {
    return await apiRequest<ManagedResourceLink[]>(
      apiClient.PUT("/api/panel/resource-links/order", { body: { ids } }),
      m.error_resource_links_reorder()
    );
  } catch (error) {
    if (error instanceof PanelApiError && error.status === 409) {
      throw new PanelApiError(m.error_resource_links_reorder_conflict(), 409);
    }
    throw error;
  }
}

export function pinnedAnnouncementsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.pinnedAnnouncements(),
    queryFn: () =>
      apiRequest<PinnedAnnouncementsResponse>(
        apiClient.GET("/api/panel/announcements/pinned"),
        m.error_announcements_load()
      ),
  });
}

export function announcementPageQueryOptions(page: number) {
  return queryOptions({
    queryKey: queryKeys.announcementPage(page),
    queryFn: () =>
      apiRequest<AnnouncementListResponse>(
        apiClient.GET("/api/panel/announcements", { params: { query: { page } } }),
        m.error_announcements_load()
      ),
    placeholderData: keepPreviousData,
  });
}

export function announcementQueryOptions(id: string) {
  return queryOptions({
    queryKey: queryKeys.announcement(id),
    queryFn: () =>
      apiRequest<Announcement>(
        apiClient.GET("/api/panel/announcements/{id}", { params: { path: { id } } }),
        m.error_announcement_load()
      ),
  });
}

export function fetchManagedAnnouncements(): Promise<ManagedAnnouncement[]> {
  return apiRequest<ManagedAnnouncement[]>(
    apiClient.GET("/api/panel/announcements/manage"),
    m.error_announcements_load()
  );
}

export function fetchManagedAnnouncement(id: string): Promise<ManagedAnnouncementDetail> {
  return apiRequest<ManagedAnnouncementDetail>(
    apiClient.GET("/api/panel/announcements/manage/{id}", { params: { path: { id } } }),
    m.error_announcements_load()
  );
}

export function createAnnouncement(
  body: AnnouncementCreateRequest
): Promise<ManagedAnnouncementDetail> {
  return apiRequest<ManagedAnnouncementDetail>(
    apiClient.POST("/api/panel/announcements", { body }),
    m.error_announcement_save(),
    m.error_announcement_save_network()
  );
}

export function updateAnnouncement(
  id: string,
  body: AnnouncementUpdateRequest
): Promise<ManagedAnnouncementDetail> {
  return apiRequest<ManagedAnnouncementDetail>(
    apiClient.PATCH("/api/panel/announcements/{id}", { params: { path: { id } }, body }),
    m.error_announcement_save(),
    m.error_announcement_save_network()
  );
}

export function managedAnnouncementsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.managedAnnouncements(),
    queryFn: fetchManagedAnnouncements,
  });
}

export function managedAnnouncementQueryOptions(id: string) {
  return queryOptions({
    queryKey: queryKeys.managedAnnouncement(id),
    queryFn: () => fetchManagedAnnouncement(id),
  });
}

export function deleteAnnouncement(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/announcements/{id}", { params: { path: { id } } }),
    m.error_announcement_delete(),
    m.error_announcement_delete_network()
  );
}

// Used by the redirect route, so a missing link must not look like a failure.
export async function visitResourceLink(id: string): Promise<string | null> {
  try {
    const visit = await apiRequest<ResourceLinkVisitResponse>(
      apiClient.POST("/api/resource-links/{id}/visit", {
        params: { path: { id } },
      }),
      m.error_resource_links_load()
    );
    return visit.url;
  } catch (error) {
    if (error instanceof PanelApiError && error.status === 404) return null;
    throw error;
  }
}

export function fetchNotificationChannels(): Promise<NotificationChannel[]> {
  return apiRequest<NotificationChannel[]>(
    apiClient.GET("/api/panel/notification-channels"),
    m.error_notification_channels_load()
  );
}

export function notificationChannelsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.notificationChannels(),
    queryFn: fetchNotificationChannels,
  });
}

export function createNotificationChannel(
  body: NotificationChannelCreateRequest
): Promise<NotificationChannel> {
  return apiRequest<NotificationChannel>(
    apiClient.POST("/api/panel/notification-channels", { body }),
    m.error_notification_channel_save(),
    m.error_notification_channel_save_network()
  );
}

export function updateNotificationChannel(
  id: string,
  body: NotificationChannelUpdateRequest
): Promise<NotificationChannel> {
  return apiRequest<NotificationChannel>(
    apiClient.PATCH("/api/panel/notification-channels/{id}", {
      params: { path: { id } },
      body,
    }),
    m.error_notification_channel_save(),
    m.error_notification_channel_save_network()
  );
}

export function deleteNotificationChannel(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/notification-channels/{id}", {
      params: { path: { id } },
    }),
    m.error_notification_channel_delete(),
    m.error_notification_channel_delete_network()
  );
}

export function testNotificationChannel(id: string): Promise<NotificationChannelTestResponse> {
  return apiRequest<NotificationChannelTestResponse>(
    apiClient.POST("/api/panel/notification-channels/{id}/test", {
      params: { path: { id } },
    }),
    m.error_notification_channel_test(),
    m.error_notification_channel_test_network()
  );
}

export async function revealNotificationChannelURL(
  id: string
): Promise<NotificationChannelRevealResponse> {
  const challenge = await apiRequest<PasskeyOptionsResponse>(
    apiClient.POST("/api/panel/notification-channels/{id}/reveal/options", {
      params: { path: { id } },
    }),
    m.error_notification_channel_reveal()
  );
  const { startAuthentication } = await import("@simplewebauthn/browser");
  const credential = await startAuthentication({
    optionsJSON: challenge.options as unknown as PublicKeyCredentialRequestOptionsJSON,
  });
  return apiRequest<NotificationChannelRevealResponse>(
    apiClient.POST("/api/panel/notification-channels/{id}/reveal/finish", {
      params: { path: { id } },
      body: {
        challenge_id: challenge.challenge_id,
        credential: credential as unknown as AuthenticationResponseJSON & Record<string, unknown>,
      },
    }),
    m.error_notification_channel_reveal()
  );
}

export function fetchOIDCClients(): Promise<OIDCClient[]> {
  return apiRequest<OIDCClient[]>(
    apiClient.GET("/api/panel/oidc-clients"),
    m.error_oidc_clients_load()
  );
}

export function oidcClientsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.oidcClients(),
    queryFn: fetchOIDCClients,
  });
}

export function createOIDCClient(body: OIDCClientCreateRequest): Promise<OIDCClientSecretResponse> {
  return apiRequest<OIDCClientSecretResponse>(
    apiClient.POST("/api/panel/oidc-clients", { body }),
    m.error_oidc_client_save(),
    m.error_oidc_client_save_network()
  );
}

export function updateOIDCClient(id: string, body: OIDCClientUpdateRequest): Promise<OIDCClient> {
  return apiRequest<OIDCClient>(
    apiClient.PATCH("/api/panel/oidc-clients/{id}", { params: { path: { id } }, body }),
    m.error_oidc_client_save(),
    m.error_oidc_client_save_network()
  );
}

export function deleteOIDCClient(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/oidc-clients/{id}", { params: { path: { id } } }),
    m.error_oidc_client_delete(),
    m.error_oidc_client_delete_network()
  );
}

export function rotateOIDCClientSecret(id: string): Promise<OIDCClientSecretResponse> {
  return apiRequest<OIDCClientSecretResponse>(
    apiClient.POST("/api/panel/oidc-clients/{id}/rotate-secret", { params: { path: { id } } }),
    m.error_oidc_client_rotate(),
    m.error_oidc_client_rotate_network()
  );
}

export function fetchOIDCAuthorizationRequest(handle: string): Promise<OIDCAuthorizationRequest> {
  return apiRequest<OIDCAuthorizationRequest>(
    apiClient.GET("/api/panel/oidc/requests/{handle}", { params: { path: { handle } } }),
    m.error_oidc_request_load()
  );
}

export function oidcAuthorizationRequestQueryOptions(handle: string) {
  return queryOptions({
    queryKey: queryKeys.oidcRequest(handle),
    queryFn: () => fetchOIDCAuthorizationRequest(handle),
    enabled: handle !== "",
    // A request is single-use. A cached view from an earlier visit could
    // offer a decision the backend no longer accepts.
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

export function approveOIDCAuthorizationRequest(
  handle: string
): Promise<OIDCAuthorizationDecision> {
  return apiRequest<OIDCAuthorizationDecision>(
    apiClient.POST("/api/panel/oidc/requests/{handle}/approve", { params: { path: { handle } } }),
    m.error_oidc_request_decide()
  );
}

export function denyOIDCAuthorizationRequest(handle: string): Promise<OIDCAuthorizationDecision> {
  return apiRequest<OIDCAuthorizationDecision>(
    apiClient.POST("/api/panel/oidc/requests/{handle}/deny", { params: { path: { handle } } }),
    m.error_oidc_request_decide()
  );
}

export function abortOIDCAuthorizationRequest(handle: string): Promise<OIDCAuthorizationDecision> {
  return apiRequest<OIDCAuthorizationDecision>(
    apiClient.POST("/api/panel/oidc/requests/{handle}/abort", { params: { path: { handle } } }),
    m.error_oidc_request_decide()
  );
}

export function fetchUserOIDCGrants(userId: string): Promise<OIDCGrant[]> {
  return apiRequest<OIDCGrant[]>(
    apiClient.GET("/api/panel/users/{id}/oidc-grants", { params: { path: { id: userId } } }),
    m.error_oidc_grants_load()
  );
}

export function userOIDCGrantsQueryOptions(userId: string) {
  return queryOptions({
    queryKey: queryKeys.userOIDCGrants(userId),
    queryFn: () => fetchUserOIDCGrants(userId),
  });
}

export function revokeUserOIDCGrant(
  userId: string,
  grantId: string
): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/users/{id}/oidc-grants/{grantId}", {
      params: { path: { id: userId, grantId } },
    }),
    m.error_oidc_grant_revoke()
  );
}

export function fetchEmailSendoutContext(): Promise<EmailSendoutContext> {
  return apiRequest<EmailSendoutContext>(
    apiClient.GET("/api/panel/email-sendouts/context"),
    m.error_email_sendouts_load()
  );
}

export function fetchEmailSendoutCandidates(search: string): Promise<EmailSendoutCandidate[]> {
  return apiRequest<EmailSendoutCandidate[]>(
    apiClient.GET("/api/panel/email-sendouts/eligible-recipients", {
      params: { query: { search } },
    }),
    m.error_email_sendouts_load()
  );
}

export function fetchEmailSendouts(source?: EmailSendoutSource): Promise<EmailSendout[]> {
  return apiRequest<EmailSendout[]>(
    apiClient.GET("/api/panel/email-sendouts", { params: { query: { source } } }),
    m.error_email_sendouts_load()
  );
}

export function fetchEmailSendout(id: string): Promise<EmailSendoutDetail> {
  return apiRequest<EmailSendoutDetail>(
    apiClient.GET("/api/panel/email-sendouts/{id}", { params: { path: { id } } }),
    m.error_email_sendouts_load()
  );
}

export function fetchEmailSendoutRecipients(
  id: string,
  status: RecipientStatus | ""
): Promise<EmailSendoutRecipient[]> {
  return apiRequest<EmailSendoutRecipient[]>(
    apiClient.GET("/api/panel/email-sendouts/{id}/recipients", {
      params: { path: { id }, query: status ? { status } : {} },
    }),
    m.error_email_sendouts_load()
  );
}

export function emailSendoutContextQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.emailSendoutContext(),
    queryFn: fetchEmailSendoutContext,
  });
}

export function emailSendoutsQueryOptions(source?: EmailSendoutSource) {
  return queryOptions({
    queryKey: source ? queryKeys.emailSendoutsBySource(source) : queryKeys.emailSendouts(),
    queryFn: () => fetchEmailSendouts(source),
  });
}

export function emailSendoutQueryOptions(id: string) {
  return queryOptions({
    queryKey: queryKeys.emailSendout(id),
    queryFn: () => fetchEmailSendout(id),
  });
}

export function emailSendoutRecipientsQueryOptions(id: string, status: RecipientStatus | "") {
  return queryOptions({
    queryKey: queryKeys.emailSendoutRecipients(id, status),
    queryFn: () => fetchEmailSendoutRecipients(id, status),
  });
}

export function createEmailSendout(body: EmailSendoutCreateRequest): Promise<EmailSendout> {
  return apiRequest<EmailSendout>(
    apiClient.POST("/api/panel/email-sendouts", { body }),
    m.error_email_sendout_create(),
    m.error_email_sendout_create_network()
  );
}

export function cancelEmailSendout(id: string): Promise<EmailSendout> {
  return apiRequest<EmailSendout>(
    apiClient.POST("/api/panel/email-sendouts/{id}/cancel", { params: { path: { id } } }),
    m.error_email_sendout_cancel()
  );
}

export function resendEmailSendout(
  id: string,
  recipientIds: string[]
): Promise<EmailSendoutResendResponse> {
  return apiRequest<EmailSendoutResendResponse>(
    apiClient.POST("/api/panel/email-sendouts/{id}/resend", {
      params: { path: { id } },
      body: { recipient_ids: recipientIds },
    }),
    m.error_email_sendout_resend()
  );
}

export function fetchAutomaticEmails(): Promise<AutomaticEmailsResponse> {
  return apiRequest<AutomaticEmailsResponse>(apiClient.GET("/api/panel/automatic-emails"));
}

export function fetchAutomaticEmail(kind: AutomaticEmailKind): Promise<AutomaticEmailDetail> {
  return apiRequest<AutomaticEmailDetail>(
    apiClient.GET("/api/panel/automatic-emails/{kind}", { params: { path: { kind } } })
  );
}

export function automaticEmailsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.automaticEmails(),
    queryFn: fetchAutomaticEmails,
  });
}

export function automaticEmailQueryOptions(kind: AutomaticEmailKind) {
  return queryOptions({
    queryKey: queryKeys.automaticEmail(kind),
    queryFn: () => fetchAutomaticEmail(kind),
  });
}

export function useAutomaticEmails() {
  return useQuery(automaticEmailsQueryOptions());
}

export function useAutomaticEmail(kind: AutomaticEmailKind) {
  return useQuery(automaticEmailQueryOptions(kind));
}

// Kind detail and list both carry enabled, subject and template state, so
// any write refreshes the whole automatic-emails prefix.
function useAutomaticEmailMutation<TBody>(
  kind: AutomaticEmailKind,
  send: (kind: AutomaticEmailKind, body: TBody) => Promise<AutomaticEmailDetail>
) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: TBody) => send(kind, body),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.automaticEmails() }),
  });
}

export function saveAutomaticEmailTemplate(
  kind: AutomaticEmailKind,
  body: AutomaticEmailTemplateRequest
): Promise<AutomaticEmailDetail> {
  return apiRequest<AutomaticEmailDetail>(
    apiClient.PUT("/api/panel/automatic-emails/{kind}/template", {
      params: { path: { kind } },
      body,
    })
  );
}

export function updateAutomaticEmailKind(
  kind: AutomaticEmailKind,
  body: AutomaticEmailKindUpdateRequest
): Promise<AutomaticEmailDetail> {
  return apiRequest<AutomaticEmailDetail>(
    apiClient.PATCH("/api/panel/automatic-emails/{kind}", { params: { path: { kind } }, body })
  );
}

export function useSaveAutomaticEmailTemplate(kind: AutomaticEmailKind) {
  return useAutomaticEmailMutation(kind, saveAutomaticEmailTemplate);
}

export function useUpdateAutomaticEmailKind(kind: AutomaticEmailKind) {
  return useAutomaticEmailMutation(kind, updateAutomaticEmailKind);
}

export function dailyTrafficReportQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.dailyTrafficReport(),
    queryFn: () => apiRequest<DailyTrafficReport>(apiClient.GET("/api/panel/daily-traffic-report")),
  });
}

export function useUpdateDailyTrafficReport() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: DailyTrafficReportUpdateRequest) =>
      apiRequest<DailyTrafficReport>(apiClient.PATCH("/api/panel/daily-traffic-report", { body })),
    onSuccess: (saved) => queryClient.setQueryData(queryKeys.dailyTrafficReport(), saved),
  });
}

export function useSendDailyTrafficReportTest() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: DailyTrafficReportTestRequest) =>
      apiRequest<EmailSendout>(apiClient.POST("/api/panel/daily-traffic-report/test", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.emailSendouts() }),
  });
}

export function fetchMonitors(): Promise<Monitor[]> {
  return apiRequest<Monitor[]>(apiClient.GET("/api/panel/monitors"));
}

export function monitorsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.monitors(),
    queryFn: fetchMonitors,
    refetchInterval: REFRESH_MS,
  });
}

export function createMonitor(body: MonitorCreateRequest): Promise<Monitor> {
  return apiRequest<Monitor>(apiClient.POST("/api/panel/monitors", { body }));
}

export function updateMonitor(id: string, body: MonitorUpdateRequest): Promise<Monitor> {
  return apiRequest<Monitor>(
    apiClient.PATCH("/api/panel/monitors/{id}", { params: { path: { id } }, body })
  );
}

export function deleteMonitor(id: string): Promise<{ deleted: boolean }> {
  return apiRequest<{ deleted: boolean }>(
    apiClient.DELETE("/api/panel/monitors/{id}", { params: { path: { id } } })
  );
}

export type AlertsQuery = {
  page?: number;
  per_page?: 25 | 50 | 100;
  status?: "firing" | "resolved" | "cancelled" | "history";
  severity?: "warning" | "critical";
};

export function fetchAlerts(query: AlertsQuery = {}): Promise<AlertListResponse> {
  return apiRequest<AlertListResponse>(apiClient.GET("/api/panel/alerts", { params: { query } }));
}

export function alertsQueryOptions(query: AlertsQuery = {}) {
  return queryOptions({
    queryKey: queryKeys.alerts(query),
    queryFn: () => fetchAlerts(query),
    refetchInterval: REFRESH_MS,
  });
}

export function fetchAlertSummary(): Promise<AlertSummaryResponse> {
  return apiRequest<AlertSummaryResponse>(apiClient.GET("/api/panel/alerts/summary"));
}

export function alertSummaryQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.alertSummary(),
    queryFn: fetchAlertSummary,
    refetchInterval: REFRESH_MS,
  });
}

export function fetchNodeAlerts(nodeId: string): Promise<AlertListResponse> {
  return apiRequest<AlertListResponse>(
    apiClient.GET("/api/panel/nodes/{id}/alerts", {
      params: { path: { id: nodeId }, query: { status: "firing", per_page: 100 } },
    })
  );
}

export function nodeAlertsQueryOptions(nodeId: string) {
  return queryOptions({
    queryKey: queryKeys.nodeAlerts(nodeId),
    queryFn: () => fetchNodeAlerts(nodeId),
    refetchInterval: REFRESH_MS,
  });
}

export function fetchUserAlerts(userId: string): Promise<AlertListResponse> {
  return apiRequest<AlertListResponse>(
    apiClient.GET("/api/panel/users/{id}/alerts", {
      params: { path: { id: userId }, query: { status: "firing", per_page: 100 } },
    })
  );
}

export function userAlertsQueryOptions(userId: string) {
  return queryOptions({
    queryKey: queryKeys.userAlerts(userId),
    queryFn: () => fetchUserAlerts(userId),
    refetchInterval: REFRESH_MS,
  });
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof PanelApiError && error.status === 404;
}

export function queryErrorMessage(
  error: unknown,
  networkMessage = m.error_network_default()
): string {
  if (shouldSuppressSessionError() && isSessionAuthError(error)) {
    return "";
  }
  if (getSessionRecoveryFailed() && isSessionAuthError(error)) {
    return "";
  }
  if (error instanceof PanelApiError) {
    return localizeApiError(error.message);
  }
  if (error instanceof Error && error.message) {
    return localizeApiError(error.message);
  }
  return networkMessage;
}

async function apiRequest<T>(
  request: Promise<unknown>,
  apiMessage = m.error_api_unreachable(),
  networkMessage = m.error_network_default()
): Promise<T> {
  try {
    const result = (await request) as ApiResult<T>;
    if (result.response.status === 404) {
      throw new PanelApiError(m.error_not_found(), 404);
    }
    if (result.error) {
      const raw = errorMessage(result.error) || apiMessage;
      throw new PanelApiError(localizeApiError(raw), result.response.status);
    }
    return (result.data ?? null) as T;
  } catch (error) {
    if (error instanceof PanelApiError) throw error;
    throw new PanelApiError(networkMessage);
  }
}

function errorMessage(error: unknown): string {
  if (
    error &&
    typeof error === "object" &&
    "message" in error &&
    typeof (error as { message: unknown }).message === "string"
  ) {
    return (error as { message: string }).message;
  }
  return "";
}
