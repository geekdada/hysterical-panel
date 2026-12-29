// Package api registers the panel's custom HTTP routes under /api/panel.
// Routes require a logged-in users record; mutating/admin-wide routes additionally
// require the admin role. Node API secrets are never returned to clients.
package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"github.com/go-webauthn/webauthn/webauthn"

	"hysterical-panel/internal/cryptobox"
	"hysterical-panel/internal/ipmeta"
	"hysterical-panel/internal/notifications"
	"hysterical-panel/internal/subscriptions"
)

type ipMetadataLookup interface {
	LookupHost(host string) *ipmeta.Info
}

// Handlers bundles dependencies shared by all route handlers.
type Handlers struct {
	app           core.App
	box           *cryptobox.Box
	ipLookup      ipMetadataLookup
	passkeys      *webauthn.WebAuthn
	passkeyLimit  *passkeyRateLimiter
	oidcLimits    oidcLimits
	registerLimit *passkeyRateLimiter
	notifications notificationDelivery
	monitoring    monitorLifecycle
	sendoutQueue  sendoutNotifier
	publicConfig  PanelConfigResponse
	cache         *panelCache

	pocketBaseAdminURL string
	cookieDomain       string
}

// SetPocketBaseAdminURL overrides where admins open the PocketBase dashboard.
// Only GET/PATCH /settings returns it, because the address may be internal and
// /config is public.
func (h *Handlers) SetPocketBaseAdminURL(url string) {
	h.pocketBaseAdminURL = url
}

func (h *Handlers) cacheNow() time.Time {
	if h.cache != nil && h.cache.now != nil {
		return h.cache.now().UTC()
	}
	return time.Now().UTC()
}

// Register wires every /api/panel/* route onto the serve event router.
func Register(se *core.ServeEvent, app core.App, box *cryptobox.Box, ipLookup ipMetadataLookup, passkeys *webauthn.WebAuthn, monitoring monitorLifecycle, sendoutQueue sendoutNotifier, public PanelConfigResponse) *Handlers {
	h := &Handlers{
		app:           app,
		box:           box,
		ipLookup:      ipLookup,
		passkeys:      passkeys,
		passkeyLimit:  newPasskeyRateLimiter(30, passkeyChallengeTTL),
		oidcLimits:    newOIDCLimits(),
		registerLimit: newPasskeyRateLimiter(registerRateMax, registerRateWindow),
		notifications: notifications.New(),
		monitoring:    monitoring,
		sendoutQueue:  sendoutQueue,
		publicConfig:  public,
		cache:         newPanelCache(),
	}

	se.Router.Bind(h.authCookieMiddleware())
	h.bindCacheInvalidation()
	h.bindAuthGate()
	h.bindAuthCookie()
	h.bindOIDCGrantRevocation()
	h.bindOAuth2LoginOnly()
	h.bindOTPLoginGate()
	h.bindUserEmailNormalization()
	h.bindUserCreateAuthString()
	h.bindOIDCSessionAuthTimes()
	h.bindLoginTracking()

	g := se.Router.Group("/api/panel")
	g.Bind(apis.RequireAuth("users")) // must be a logged-in users-collection record
	adminOnly := requireAdmin()
	adminOrSelf := requireAdminOrSelf()
	activeAdminOrSelf := requireActiveAdminOrSelf()
	activeSelf := requireActiveSelf()

	// dashboard traffic
	g.GET("/traffic", h.panelTraffic).Bind(adminOnly)
	g.GET("/traffic/series", h.panelTrafficSeries).Bind(adminOnly)
	g.GET("/nodes/traffic/summary", h.panelNodeTrafficSummary).Bind(adminOnly)
	g.GET("/users/traffic/summary", h.panelUserTrafficSummary).Bind(adminOnly)

	// database management
	g.GET("/database/stats", h.databaseStats).Bind(adminOnly)
	g.POST("/database/prune", h.pruneDatabaseTraffic).Bind(adminOnly)

	// nodes
	g.GET("/nodes", h.listNodes).Bind(adminOnly)
	g.POST("/nodes", h.createNode).Bind(adminOnly)
	g.GET("/nodes/{id}", h.getNode).Bind(adminOnly)
	g.PATCH("/nodes/{id}", h.updateNode).Bind(adminOnly)
	g.DELETE("/nodes/{id}", h.deleteNode).Bind(adminOnly)
	g.POST("/nodes/{id}/test", h.testNode).Bind(adminOnly)
	g.POST("/nodes/{id}/reset-api-secret", h.resetNodeAPISecret).Bind(adminOnly)

	// node-scoped traffic + live (node-wide, across all users)
	g.GET("/nodes/{id}/traffic/summary", h.nodeTrafficSummary).Bind(adminOnly)
	g.GET("/nodes/{id}/traffic/series", h.nodeTrafficSeries).Bind(adminOnly)
	g.GET("/nodes/{id}/live", h.nodeLive).Bind(adminOnly)
	g.GET("/nodes/{id}/current-speed", h.nodeCurrentSpeed).Bind(adminOnly)

	// app settings (registration / invitation feature flags)
	g.GET("/settings", h.getSettings).Bind(adminOnly)
	g.PATCH("/settings", h.updateSettings).Bind(adminOnly)
	g.POST("/management-api/rotate", h.rotateManagementAPIToken).Bind(adminOnly)
	g.GET("/management-api/openapi.json", h.managementOpenAPISpec).Bind(adminOnly)

	// invitations
	g.GET("/invitations", h.listInvitations).Bind(adminOnly)
	g.POST("/invitations", h.createInvitation).Bind(adminOnly)
	g.DELETE("/invitations/{id}", h.deleteInvitation).Bind(adminOnly)

	// ignored connection IPs (global recent-connections filter)
	g.GET("/ignored-connection-ips", h.listIgnoredConnectionIPs).Bind(adminOnly)
	g.POST("/ignored-connection-ips", h.createIgnoredConnectionIP).Bind(adminOnly)
	g.DELETE("/ignored-connection-ips/{id}", h.deleteIgnoredConnectionIP).Bind(adminOnly)

	// resource links (admin-curated links shown to every User)
	g.GET("/resource-links", h.listResourceLinks)
	g.GET("/resource-links/manage", h.listManagedResourceLinks).Bind(adminOnly)
	g.POST("/resource-links", h.createResourceLink).Bind(adminOnly)
	g.PUT("/resource-links/order", h.reorderResourceLinks).Bind(adminOnly)
	g.PATCH("/resource-links/{id}", h.updateResourceLink).Bind(adminOnly)
	g.DELETE("/resource-links/{id}", h.deleteResourceLink).Bind(adminOnly)

	// announcements (admin-written posts shown to every usable account)
	usable := requireUsableAccount()
	g.GET("/session", h.getSession).Bind(usable)
	g.GET("/announcements", h.listAnnouncements).Bind(usable)
	g.GET("/announcements/pinned", h.listPinnedAnnouncements).Bind(usable)
	g.GET("/announcements/{id}", h.getAnnouncement).Bind(usable)
	g.GET("/announcements/manage", h.listManagedAnnouncements).Bind(adminOnly)
	g.GET("/announcements/manage/{id}", h.getManagedAnnouncement).Bind(adminOnly)
	g.POST("/announcements", h.createAnnouncement).Bind(adminOnly)
	g.PATCH("/announcements/{id}", h.updateAnnouncement).Bind(adminOnly)
	g.DELETE("/announcements/{id}", h.deleteAnnouncement).Bind(adminOnly)

	// generic public file uploads used by the announcement editor (ADR-0015)
	g.POST("/files", h.uploadFile).Bind(adminOnly, apis.BodyLimit(uploadBodyLimit))

	// notification channels (global outbound destinations; no rules or automatic delivery)
	g.GET("/notification-channels", h.listNotificationChannels).Bind(adminOnly)
	g.POST("/notification-channels", h.createNotificationChannel).Bind(adminOnly)
	g.PATCH("/notification-channels/{id}", h.updateNotificationChannel).Bind(adminOnly)
	g.DELETE("/notification-channels/{id}", h.deleteNotificationChannel).Bind(adminOnly)
	g.POST("/notification-channels/{id}/test", h.testNotificationChannel).Bind(adminOnly)
	g.POST("/notification-channels/{id}/reveal/options", h.notificationChannelRevealOptions).Bind(adminOnly)
	g.POST("/notification-channels/{id}/reveal/finish", h.notificationChannelRevealFinish).Bind(adminOnly)
	g.GET("/oidc-clients", h.listOIDCClients).Bind(adminOnly)
	g.POST("/oidc-clients", h.createOIDCClient).Bind(adminOnly)
	g.PATCH("/oidc-clients/{id}", h.updateOIDCClient).Bind(adminOnly)
	g.DELETE("/oidc-clients/{id}", h.deleteOIDCClient).Bind(adminOnly)
	g.POST("/oidc-clients/{id}/rotate-secret", h.rotateOIDCClientSecret).Bind(adminOnly)

	// OIDC consent (ADR-0010). Any usable User; 404 while the provider is off.
	oidcServing := h.requireOIDCServing()
	g.GET("/oidc/requests/{handle}", h.getOIDCAuthorizationRequest).Bind(oidcServing)
	g.POST("/oidc/requests/{handle}/approve", h.approveOIDCAuthorizationRequest).Bind(oidcServing)
	g.POST("/oidc/requests/{handle}/deny", h.denyOIDCAuthorizationRequest).Bind(oidcServing)

	// monitoring
	g.GET("/monitors", h.listMonitors).Bind(adminOnly)
	g.POST("/monitors", h.createMonitor).Bind(adminOnly)
	g.GET("/monitors/{id}", h.getMonitor).Bind(adminOnly)
	g.PATCH("/monitors/{id}", h.updateMonitor).Bind(adminOnly)
	g.DELETE("/monitors/{id}", h.deleteMonitor).Bind(adminOnly)
	g.GET("/alerts", h.listAlerts).Bind(adminOnly)
	g.GET("/alerts/summary", h.alertSummary).Bind(adminOnly)
	g.GET("/nodes/{id}/alerts", h.nodeAlerts).Bind(adminOnly)
	g.GET("/users/{id}/alerts", h.userAlerts).Bind(adminOnly)

	// email sendouts (transactional mail through PocketBase SMTP; ADR 0008)
	g.GET("/email-sendouts/context", h.emailSendoutContext).Bind(adminOnly)
	g.GET("/email-sendouts/eligible-recipients", h.listEmailSendoutCandidates).Bind(adminOnly)
	g.POST("/email-sendouts", h.createEmailSendout).Bind(adminOnly)
	g.GET("/email-sendouts", h.listEmailSendouts).Bind(adminOnly)
	g.GET("/email-sendouts/{id}", h.getEmailSendout).Bind(adminOnly)
	g.GET("/email-sendouts/{id}/recipients", h.listEmailSendoutRecipients).Bind(adminOnly)
	g.POST("/email-sendouts/{id}/cancel", h.cancelEmailSendout).Bind(adminOnly)
	g.POST("/email-sendouts/{id}/resend", h.resendEmailSendout).Bind(adminOnly)

	// automatic emails (ADR 0014)
	g.GET("/automatic-emails", h.listAutomaticEmails).Bind(adminOnly)
	g.GET("/automatic-emails/{kind}", h.getAutomaticEmail).Bind(adminOnly)
	g.PUT("/automatic-emails/{kind}/template", h.saveAutomaticEmailTemplate).Bind(adminOnly)
	g.PATCH("/automatic-emails/{kind}", h.updateAutomaticEmail).Bind(adminOnly)

	// daily traffic report (ADR 0017)
	g.GET("/daily-traffic-report", h.getDailyTrafficReport).Bind(adminOnly)
	g.PATCH("/daily-traffic-report", h.updateDailyTrafficReport).Bind(adminOnly)
	g.POST("/daily-traffic-report/test", h.sendDailyTrafficReportTest).Bind(adminOnly)

	// users
	g.GET("/subscription-types", h.listSubscriptionTypes).Bind(adminOnly)
	g.POST("/subscription-types", h.createSubscriptionType).Bind(adminOnly)
	g.PATCH("/subscription-types/{id}", h.updateSubscriptionType).Bind(adminOnly)
	g.DELETE("/subscription-types/{id}", h.deleteSubscriptionType).Bind(adminOnly)
	g.GET("/users/{id}/subscriptions", h.listUserSubscriptions).Bind(adminOrSelf)
	g.POST("/users/{id}/subscriptions", h.grantSubscription).Bind(adminOnly)
	g.POST("/users/{id}/subscriptions/{subscriptionId}/top-up", h.topUpSubscription).Bind(adminOnly)
	g.POST("/users/{id}/subscriptions/{subscriptionId}/reschedule", h.rescheduleSubscription).Bind(adminOnly)
	g.DELETE("/users/{id}/subscriptions/{subscriptionId}", h.terminateSubscription).Bind(adminOnly)
	g.GET("/users", h.listUsers).Bind(adminOnly)
	g.GET("/users/stats", h.getUserStats).Bind(adminOnly)
	g.POST("/users", h.createUser).Bind(adminOnly)
	g.GET("/users/{id}", h.getUser).Bind(adminOrSelf)
	g.PATCH("/users/{id}", h.updateUser).Bind(adminOnly)
	g.DELETE("/users/{id}", h.deleteUser).Bind(adminOnly)
	g.POST("/users/{id}/reset-auth-string", h.resetUserAuthString).Bind(activeAdminOrSelf)
	g.POST("/users/{id}/password", h.changeOwnPassword).Bind(activeSelf)
	g.GET("/users/{id}/passkeys", h.listPasskeys).Bind(activeAdminOrSelf)
	g.POST("/users/{id}/passkeys/registration/options", h.passkeyRegistrationOptions).Bind(activeSelf)
	g.POST("/users/{id}/passkeys/registration/finish", h.passkeyRegistrationFinish).Bind(activeSelf)
	g.DELETE("/users/{id}/passkeys/{passkeyId}", h.deletePasskey).Bind(activeAdminOrSelf)
	g.GET("/users/{id}/oauth-links", h.listOAuthLinks).Bind(activeAdminOrSelf)
	g.DELETE("/users/{id}/oauth-links/{linkId}", h.deleteOAuthLink).Bind(activeAdminOrSelf)
	g.GET("/users/{id}/oidc-grants", h.listOIDCGrants).Bind(activeAdminOrSelf)
	g.DELETE("/users/{id}/oidc-grants/{grantId}", h.revokeOIDCGrant).Bind(activeAdminOrSelf)

	// traffic + live
	g.GET("/users/{id}/traffic/summary", h.trafficSummary).Bind(adminOrSelf)
	g.GET("/users/{id}/traffic/series", h.trafficSeries).Bind(adminOrSelf)
	g.GET("/users/{id}/current-speed", h.userCurrentSpeed).Bind(adminOrSelf)
	g.GET("/users/{id}/live", h.userLive).Bind(adminOnly)

	// Public panel config — no auth required
	se.Router.GET("/api/panel/config", h.handlePanelConfig)

	// Public logout — clears the HttpOnly session cookie even when expired.
	se.Router.POST("/api/panel/logout", h.logout).
		Unbind(apis.DefaultRejectUnknownTokenMiddlewareId)

	// Public self-service registration — no auth required. Access and the
	// email-verification requirement are governed by the runtime settings.
	se.Router.POST("/api/panel/register", h.register)

	// Public passkey login endpoints — no auth required.
	se.Router.POST("/api/panel/passkeys/login/options", h.passkeyLoginOptions)
	se.Router.POST("/api/panel/passkeys/login/finish", h.passkeyLoginFinish)
	se.Router.POST("/api/panel/passkeys/confirmation/finish", h.passkeyConfirmationFinish)

	// Public OIDC abort for a User who is not signed in to the panel.
	// Allow stale panel cookies so signed-out browsers can still abort a pending request.
	se.Router.POST("/api/panel/oidc/requests/{handle}/abort", h.abortOIDCAuthorizationRequest).
		Unbind(apis.DefaultRejectUnknownTokenMiddlewareId).
		Bind(h.requireOIDCServing())

	// Public OAuth2 provider redirect_uri — no auth required. Kept out of
	// openapi.go because providers call it, not the panel UI client.
	se.Router.GET("/api/panel/oauth2-redirect", h.oauth2Redirect)
	se.Router.POST("/api/panel/oauth2-redirect", h.oauth2Redirect)

	// Public resource link endpoints — no auth required. Anyone with a link id
	// may count a visit or read the stored favicon.
	se.Router.POST("/api/resource-links/{id}/visit", h.visitResourceLink)
	se.Router.GET("/api/resource-links/{id}/favicon", h.resourceLinkFavicon)

	// openapi schema — no auth required (contains no secrets)
	se.Router.GET("/api/openapi.json", handleOpenAPISpec)

	// Public: Hysteria 2 servers POST here to authenticate clients.
	// Kept out of openapi.go on purpose — the spec drives the panel's
	// TypeScript client, but this endpoint is called by Hysteria servers,
	// not the panel UI.
	se.Router.POST("/api/hysteria/auth", h.hysteriaAuth)

	// Public: anytls servers POST here to authenticate clients. anytls sends
	// hex(sha256(password)) as the auth value, so it's matched against
	// the Current user_auth_strings hash; otherwise the contract mirrors /api/hysteria/auth
	// and is likewise kept out of openapi.go.
	se.Router.POST("/api/anytls/auth", h.anytlsAuth)

	// Management API: external integrations (not the panel UI) call these to
	// manage users and nodes via a shared bearer token. Gated at runtime by
	// the management_api_enabled flag and a stored token hash. Kept out of
	// openapi.go; the routes have their own spec in openapi_management.go.
	h.bindManagementRoutes(se.Router.Group("/api/mgmt"))
	h.bindOIDCRoutes(se)
	return h
}

func (h *Handlers) StartSubscriptionExpiry(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			h.processSubscriptionExpiry()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (h *Handlers) processSubscriptionExpiry() {
	now := time.Now().UTC()
	grants, err := h.app.FindRecordsByFilter("user_subscriptions", "expiry_processed = false && terminated_at = '' && ends_at <= {:now}", "ends_at", 0, 0, map[string]any{"now": now.Format("2006-01-02 15:04:05.000Z")})
	if err != nil {
		log.Printf("[subscription] find expired grants: %v", err)
		return
	}
	for _, grant := range grants {
		user, err := h.app.FindRecordById("users", grant.GetString("user"))
		if err != nil {
			log.Printf("[subscription] find user: %v", err)
			continue
		}
		allowed, err := subscriptions.Allowed(h.app, user, now)
		if err != nil {
			log.Printf("[subscription] check access: %v", err)
			continue
		}
		if !allowed && user.GetString("status") == "active" {
			h.kickUser(user.Id)
		}
		grant.Set("expiry_processed", true)
		if err := h.app.Save(grant); err != nil {
			log.Printf("[subscription] mark expiry: %v", err)
		}
	}
}

// requireAdmin rejects any authenticated user whose role is not "admin".
func requireAdmin() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Func: func(e *core.RequestEvent) error {
			if e.Auth == nil || e.Auth.GetString("role") != "admin" {
				return apis.NewForbiddenError("admin role required", nil)
			}
			return e.Next()
		},
	}
}

// requireAdminOrSelf allows admins to view any record, and regular users to
// view only the user id carried in the route path.
func requireAdminOrSelf() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Func: func(e *core.RequestEvent) error {
			if e.Auth == nil {
				return apis.NewForbiddenError("user access required", nil)
			}
			if e.Auth.GetString("role") == "admin" || e.Auth.Id == e.Request.PathValue("id") {
				return e.Next()
			}
			return apis.NewForbiddenError("admin or self access required", nil)
		},
	}
}

func requireActiveAdminOrSelf() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Func: func(e *core.RequestEvent) error {
			if e.Auth == nil || e.Auth.GetString("status") != "active" {
				return apis.NewForbiddenError("active account required", nil)
			}
			if e.Auth.GetString("role") == "admin" || e.Auth.Id == e.Request.PathValue("id") {
				return e.Next()
			}
			return apis.NewForbiddenError("admin or self access required", nil)
		},
	}
}

func requireActiveSelf() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Func: func(e *core.RequestEvent) error {
			if e.Auth == nil || e.Auth.GetString("status") != "active" {
				return apis.NewForbiddenError("active account required", nil)
			}
			if e.Auth.Id != e.Request.PathValue("id") {
				return apis.NewForbiddenError("self access required", nil)
			}
			return e.Next()
		},
	}
}

// bindAuthGate blocks authentication for any user whose status is not "active".
// It fires on every auth response (password, refresh, OAuth2, OTP), so a
// disabled user can neither sign in nor keep refreshing an existing token.
func (h *Handlers) bindAuthGate() {
	blockDisabled := func(record *core.Record) error {
		if record == nil || record.GetString("status") != "active" {
			return apis.NewForbiddenError("account is disabled", nil)
		}
		// An account is usable only once its email is verified. Admin-created and
		// invite-registered users are always verified=true; this only gates the
		// open (no-invite) self-registration path until the user confirms.
		if !record.GetBool("verified") {
			return apis.NewForbiddenError("email not verified", nil)
		}
		return nil
	}

	h.app.OnRecordAuthRequest("users").BindFunc(func(e *core.RecordAuthRequestEvent) error {
		if err := blockDisabled(e.Record); err != nil {
			return err
		}
		if err := h.requirePasskeyConfirmation(e); err != nil {
			return err
		}
		return e.Next()
	})

	h.app.OnRecordAuthRefreshRequest("users").BindFunc(func(e *core.RecordAuthRefreshRequestEvent) error {
		if err := blockDisabled(e.Record); err != nil {
			return err
		}
		return e.Next()
	})
}

// nodesForUser is the single choke point for node visibility. Today every
// enabled node is visible to every user; user-group filtering can be added here
// later without touching callers.
func (h *Handlers) nodesForUser(_ string) ([]*core.Record, error) {
	return h.app.FindRecordsByFilter("nodes", activeNodesFilter+" && enabled = true", "", 0, 0)
}

// publicNode strips the secret and derives a health field.
func publicNode(n *core.Record) map[string]any {
	return publicNodeWithStats(n, nodeSpeedStats{})
}

func publicNodeWithStats(n *core.Record, stats nodeSpeedStats) map[string]any {
	health := "never"
	if n.GetString("last_error") != "" {
		health = "error"
	} else if !n.GetDateTime("last_polled_at").IsZero() {
		health = "ok"
	}
	var onlineDevices any
	if !n.GetDateTime("online_devices_observed_at").IsZero() {
		onlineDevices = int64(n.GetInt("online_devices"))
	}
	return map[string]any{
		"id":               n.Id,
		"name":             n.GetString("name"),
		"api_url":          n.GetString("api_url"),
		"poll_interval":    n.GetInt("poll_interval"),
		"enabled":          n.GetBool("enabled"),
		"last_polled_at":   n.GetString("last_polled_at"),
		"last_error":       n.GetString("last_error"),
		"health":           health,
		"current_tx_speed": n.GetInt("current_tx_speed"),
		"current_rx_speed": n.GetInt("current_rx_speed"),
		"peak_speed_24h":   nullableInt64(stats.PeakSpeed24h),
		"peak_speed_1h":    nullableInt64(stats.PeakSpeed1h),
		"average_speed_1h": nullableInt64(stats.AverageSpeed1h),
		"online_devices":   onlineDevices,
	}
}

func publicUser(u *core.Record, authString string, lookup ipMetadataLookup, ignored map[string]struct{}) map[string]any {
	return map[string]any{
		"id":                    u.Id,
		"email":                 u.GetString("email"),
		"role":                  u.GetString("role"),
		"auth_string":           authString,
		"subscription_required": u.GetBool("subscription_required"),
		"used_tx":               u.GetInt("used_tx"),
		"used_rx":               u.GetInt("used_rx"),
		"status":                u.GetString("status"),
		"created":               u.GetString("created"),
		"last_connected_at":     u.GetString("last_connected_at"),
		"recent_connections":    recentConnectionsFromRecord(u, lookup, ignored),
	}
}

// panelUser is the typed counterpart of publicUser, used where a PanelUser DTO
// is needed directly (e.g. the registration auth response).
func panelUser(u *core.Record, authString string, lookup ipMetadataLookup, ignored map[string]struct{}) PanelUser {
	return PanelUser{
		UserProfile: userProfile(u, authString, lookup, ignored),
		UsedTx:      int64(u.GetInt("used_tx")),
		UsedRx:      int64(u.GetInt("used_rx")),
	}
}

func userProfile(u *core.Record, authString string, lookup ipMetadataLookup, ignored map[string]struct{}) UserProfile {
	return UserProfile{
		ID:                   u.Id,
		Email:                u.GetString("email"),
		Role:                 u.GetString("role"),
		AuthString:           authString,
		SubscriptionRequired: u.GetBool("subscription_required"),
		Status:               u.GetString("status"),
		Created:              u.GetString("created"),
		LastConnectedAt:      u.GetString("last_connected_at"),
		RecentConnections:    recentConnectionsFromRecord(u, lookup, ignored),
	}
}

func ok(e *core.RequestEvent, data any) error {
	return e.JSON(http.StatusOK, data)
}
