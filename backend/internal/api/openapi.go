package api

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3gen"

	"hysterical-panel/internal/version"
)

// BuildOpenAPISpec constructs an OpenAPI 3.1 document describing every
// /api/panel/* route. The spec is self-contained (no external refs) and can
// be served as JSON or written to a file for offline consumption.
func BuildOpenAPISpec() (*openapi3.T, error) {

	// ── schemas from DTO structs ──────────────────────────────────────────
	schemaDefs := map[string]any{
		"Node":                              Node{},
		"NodeCreateRequest":                 NodeCreateRequest{},
		"NodeUpdateRequest":                 NodeUpdateRequest{},
		"NodeTestResponse":                  NodeTestResponse{},
		"NodeAPISecretResetResponse":        NodeAPISecretResetResponse{},
		"NotificationChannel":               NotificationChannel{},
		"NotificationChannelCreateRequest":  NotificationChannelCreateRequest{},
		"NotificationChannelUpdateRequest":  NotificationChannelUpdateRequest{},
		"NotificationChannelTestResponse":   NotificationChannelTestResponse{},
		"NotificationChannelRevealResponse": NotificationChannelRevealResponse{},
		"OIDCClient":                        OIDCClient{},
		"OIDCClientCreateRequest":           OIDCClientCreateRequest{},
		"OIDCClientUpdateRequest":           OIDCClientUpdateRequest{},
		"OIDCClientSecretResponse":          OIDCClientSecretResponse{},
		"OIDCAuthorizationRequest":          OIDCAuthorizationRequest{},
		"OIDCGrant":                         OIDCGrant{},
		"OIDCAuthorizationDecision":         OIDCAuthorizationDecision{},
		"Monitor":                           Monitor{},
		"OfflineMonitorConfig":              OfflineMonitorConfig{},
		"HighTrafficMonitorConfig":          HighTrafficMonitorConfig{},
		"LowAllowanceMonitorConfig":         LowAllowanceMonitorConfig{},
		"ExpiringSubscriptionMonitorConfig": ExpiringSubscriptionMonitorConfig{},
		"MonitorCreateRequest":              MonitorCreateRequest{},
		"MonitorUpdateRequest":              MonitorUpdateRequest{},
		"Alert":                             Alert{},
		"AlertListResponse":                 AlertListResponse{},
		"AlertSummaryResponse":              AlertSummaryResponse{},
		"PanelUser":                         PanelUser{},
		"UserDetail":                        UserDetail{},
		"RecentConnection":                  RecentConnection{},
		"LoginIP":                           LoginIP{},
		"UserListItem":                      UserListItem{},
		"UserListResponse":                  UserListResponse{},
		"UserStatsResponse":                 UserStatsResponse{},
		"UserCreateRequest":                 UserCreateRequest{},
		"UserUpdateRequest":                 UserUpdateRequest{},
		"SubscriptionType":                  SubscriptionType{},
		"SubscriptionTypeCreateRequest":     SubscriptionTypeCreateRequest{},
		"SubscriptionTypeUpdateRequest":     SubscriptionTypeUpdateRequest{},
		"SubscriptionGrantRequest":          SubscriptionGrantRequest{},
		"SubscriptionTopUpRequest":          SubscriptionTopUpRequest{},
		"SubscriptionRescheduleRequest":     SubscriptionRescheduleRequest{},
		"UserSubscription":                  UserSubscription{},
		"Passkey":                           Passkey{},
		"OAuthLink":                         OAuthLink{},
		"PasskeyOptionsResponse":            PasskeyOptionsResponse{},
		"PasskeyFinishRequest":              PasskeyFinishRequest{},
		"PasskeyConfirmationRequired":       PasskeyConfirmationRequired{},
		"PasswordChangeRequest":             PasswordChangeRequest{},
		"PanelAuthResponse":                 PanelAuthResponse{},
		"PanelTrafficResponse":              PanelTrafficResponse{},
		"PanelNodeTrafficResponse":          PanelNodeTrafficResponse{},
		"PanelUserTrafficResponse":          PanelUserTrafficResponse{},
		"TrafficSummaryResponse":            TrafficSummaryResponse{},
		"TrafficSeriesResponse":             TrafficSeriesResponse{},
		"NodeTrafficSummaryResponse":        NodeTrafficSummaryResponse{},
		"UserCurrentSpeedResponse":          UserCurrentSpeedResponse{},
		"NodeCurrentSpeedResponse":          NodeCurrentSpeedResponse{},
		"DatabaseStatsResponse":             DatabaseStatsResponse{},
		"DatabasePruneResponse":             DatabasePruneResponse{},
		"LiveResponse":                      LiveResponse{},
		"NodeLiveResponse":                  NodeLiveResponse{},
		"DeleteResponse":                    DeleteResponse{},
		"ErrorResponse":                     ErrorResponse{},
		"PanelConfigResponse":               PanelConfigResponse{},
		"RegisterRequest":                   RegisterRequest{},
		"RegisterResponse":                  RegisterResponse{},
		"Invitation":                        Invitation{},
		"InvitationCreateRequest":           InvitationCreateRequest{},
		"IgnoredConnectionIP":               IgnoredConnectionIP{},
		"IgnoredConnectionIPCreateRequest":  IgnoredConnectionIPCreateRequest{},
		"ResourceLink":                      ResourceLink{},
		"ManagedResourceLink":               ManagedResourceLink{},
		"ResourceLinkCreateRequest":         ResourceLinkCreateRequest{},
		"ResourceLinkUpdateRequest":         ResourceLinkUpdateRequest{},
		"ResourceLinkOrderRequest":          ResourceLinkOrderRequest{},
		"ResourceLinkVisitResponse":         ResourceLinkVisitResponse{},
		"SettingsResponse":                  SettingsResponse{},
		"SettingsUpdateRequest":             SettingsUpdateRequest{},
		"ManagementAPITokenResponse":        ManagementAPITokenResponse{},
		"EmailSendoutContextResponse":       EmailSendoutContextResponse{},
		"EmailSendoutRecipientCandidate":    EmailSendoutRecipientCandidate{},
		"EmailSendoutCreateRequest":         EmailSendoutCreateRequest{},
		"EmailSendoutCounts":                EmailSendoutCounts{},
		"EmailSendout":                      EmailSendout{},
		"EmailSendoutDetail":                EmailSendoutDetail{},
		"EmailSendoutRecipient":             EmailSendoutRecipient{},
		"EmailSendoutResendRequest":         EmailSendoutResendRequest{},
		"EmailSendoutResendResponse":        EmailSendoutResendResponse{},
		"AutomaticEmailsResponse":           AutomaticEmailsResponse{},
		"AutomaticEmailKindSummary":         AutomaticEmailKindSummary{},
		"AutomaticEmailKindDetail":          AutomaticEmailKindDetail{},
		"AutomaticEmailTemplateRequest":     AutomaticEmailTemplateRequest{},
		"AutomaticEmailKindUpdateRequest":   AutomaticEmailKindUpdateRequest{},
		"DailyTrafficReportResponse":        DailyTrafficReportResponse{},
		"DailyTrafficReportRecipient":       DailyTrafficReportRecipient{},
		"DailyTrafficReportUpdateRequest":   DailyTrafficReportUpdateRequest{},
		"DailyTrafficReportTestRequest":     DailyTrafficReportTestRequest{},
		"PanelSessionUser":                  PanelSessionUser{},
		"PanelSessionResponse":              PanelSessionResponse{},
		"LogoutResponse":                    LogoutResponse{},
	}

	maps.Copy(schemaDefs, announcementSchemaDefs)
	schemas, err := generateSchemas(schemaDefs)
	if err != nil {
		return nil, err
	}

	// Add enum constraints that struct tags can't express.
	// openapi3gen reuses the same *SchemaRef for same-type fields, so we must
	// replace the Properties map entry rather than mutating the shared pointer.
	setEnum := func(props openapi3.Schemas, field string, enums []any) {
		p, ok := props[field]
		if !ok || p == nil || p.Value == nil {
			return
		}
		props[field] = &openapi3.SchemaRef{
			Value: &openapi3.Schema{
				Type: p.Value.Type,
				Enum: enums,
			},
		}
	}
	if s, ok := schemas["Node"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "health", []any{"ok", "error", "never"})
	}
	for _, name := range []string{"PanelUser", "UserDetail", "UserListItem", "PanelSessionUser"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			setEnum(s.Value.Properties, "role", []any{"admin", "user"})
			setEnum(s.Value.Properties, "status", []any{"active", "disabled"})
		}
	}
	if s, ok := schemas["PanelSessionResponse"]; ok && s.Value != nil {
		s.Value.Properties["user"] = &openapi3.SchemaRef{Ref: "#/components/schemas/PanelSessionUser"}
	}
	// Inlined list rows would lose the role/status enums set above.
	if s, ok := schemas["UserListResponse"]; ok && s.Value != nil {
		if items := s.Value.Properties["items"]; items != nil && items.Value != nil {
			items.Value.Items = &openapi3.SchemaRef{Ref: "#/components/schemas/UserListItem"}
		}
	}
	for name, fields := range map[string][]string{
		"SubscriptionType":               {"id", "name", "allowance_bytes", "reset_days", "hidden", "assigned"},
		"SubscriptionTypeCreateRequest":  {"name", "allowance_bytes", "reset_days"},
		"SubscriptionGrantRequest":       {"subscription_type"},
		"SubscriptionTopUpRequest":       {"allowance_bytes"},
		"SubscriptionRescheduleRequest":  {"starts_at"},
		"UserSubscription":               {"id", "subscription_type", "type_name", "status", "starts_at", "ends_at", "terminated_at", "window_ends_at", "allowance_bytes", "used_bytes", "used_tx_bytes", "used_rx_bytes", "remaining_bytes", "over_allowance", "grant_tx_bytes", "grant_rx_bytes"},
		"EmailSendoutContextResponse":    {"app_name", "frontend_url", "smtp_enabled", "eligible_recipient_count", "rate_per_minute"},
		"EmailSendoutRecipientCandidate": {"id", "email"},
		"OAuthLink":                      {"id", "provider", "created"},
		"EmailSendoutCreateRequest":      {"subject", "language", "audience", "html", "text", "content"},
		"EmailSendoutCounts":             {"total", "pending", "sent", "failed", "skipped", "cancelled"},
		"EmailSendout":                   {"id", "subject", "language", "audience", "status", "counts", "created_by_email", "created", "source"},
		"EmailSendoutDetail":             {"id", "subject", "language", "audience", "status", "counts", "created_by_email", "created", "source", "html", "text"},
		"AutomaticEmailsResponse":        {"smtp_enabled", "app_name", "frontend_url", "kinds"},
		"AutomaticEmailKindSummary":      {"kind", "enabled", "subject", "has_template", "updated"},
		"AutomaticEmailKindDetail":       {"kind", "enabled", "subject", "has_template", "updated", "html", "text"},
		"AutomaticEmailTemplateRequest":  {"subject", "html", "text", "content"},
		"DailyTrafficReportResponse":     {"smtp_enabled", "enabled", "language", "send_hour", "time_zone", "next_send_at", "auto_disabled_at", "recipients"},
		"DailyTrafficReportRecipient":    {"id", "email", "eligible", "selected"},
		"DailyTrafficReportTestRequest":  {"language", "time_zone"},
		"EmailSendoutRecipient":          {"id", "user_id", "email", "status", "attempts", "queued_at"},
		"EmailSendoutResendResponse":     {"requeued"},
		"SettingsResponse":               {"email_sendout_rate_per_minute", "oidc_enabled", "oidc_issuer", "oidc_unavailable_reason", "pocketbase_admin_url"},
		"OIDCClient":                     {"id", "client_id", "name", "redirect_uris", "allowed_scopes", "refresh_enabled", "skip_consent", "enabled", "created", "updated"},
		"OIDCClientCreateRequest":        {"name", "redirect_uris"},
		"OIDCClientSecretResponse":       {"client", "client_secret"},
		"OIDCGrant":                      {"id", "client_name", "scopes", "created"},
		"OIDCAuthorizationRequest":       {"client_name", "redirect_origin", "scopes", "consent_required", "reauthentication_required", "prompt_none", "expires_at"},
		"OIDCAuthorizationDecision":      {"redirect_to"},
		"ResourceLink":                   {"id", "title", "favicon_version"},
		"ManagedResourceLink":            {"id", "title", "favicon_version", "url", "manual_title", "fetched_title", "visit_count", "last_visited_at", "created"},
		"ResourceLinkCreateRequest":      {"url"},
		"ResourceLinkOrderRequest":       {"ids"},
		"ResourceLinkVisitResponse":      {"url"},
		"PanelSessionUser":               {"id", "email", "role", "status"},
		"PanelSessionResponse":           {"user", "iat", "exp"},
		"LogoutResponse":                 {"ok"},
	} {
		if s := schemas[name]; s != nil && s.Value != nil {
			s.Value.Required = append(s.Value.Required, fields...)
		}
	}
	for name, fields := range announcementRequiredFields {
		if s := schemas[name]; s != nil && s.Value != nil {
			s.Value.Required = append(s.Value.Required, fields...)
		}
	}
	linkAnnouncementSchemas(schemas)
	if s, ok := schemas["UserSubscription"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "status", []any{"current", "queued", "expired", "terminated"})
	}
	if s, ok := schemas["TrafficSeriesResponse"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "granularity", []any{"hourly", "daily"})
	}
	if s, ok := schemas["NotificationChannel"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "service", []any{
			"generic", "bark", "discord", "gotify", "googlechat", "ifttt", "join", "lark",
			"mattermost", "matrix", "mqtt", "ntfy", "opsgenie", "pushbullet", "pushover",
			"rocketchat", "signal", "slack", "teams", "telegram", "twilio", "wecom", "zulip",
		})
		setEnum(s.Value.Properties, "last_test_status", []any{"never", "succeeded", "failed"})
		setEnum(s.Value.Properties, "last_test_error", []any{"timed_out", "delivery_failed"})
	}
	if s, ok := schemas["NotificationChannelTestResponse"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "status", []any{"succeeded", "failed"})
		setEnum(s.Value.Properties, "error", []any{"timed_out", "delivery_failed"})
	}
	if s, ok := schemas["OIDCClientSecretResponse"]; ok && s.Value != nil {
		s.Value.Properties["client"] = &openapi3.SchemaRef{Ref: "#/components/schemas/OIDCClient"}
	}
	if s, ok := schemas["SettingsResponse"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "oidc_unavailable_reason", []any{"", "backend_url_missing", "backend_url_insecure", "frontend_url_missing", "issuer_changed"})
	}
	for _, name := range []string{"Monitor", "MonitorCreateRequest", "MonitorUpdateRequest"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			setEnum(s.Value.Properties, "kind", []any{"offline", "high_traffic", "low_allowance", "expiring_subscription"})
			setEnum(s.Value.Properties, "severity", []any{"warning", "critical"})
			setEnum(s.Value.Properties, "notification_language", []any{"en", "zh-cn"})
			setEnum(s.Value.Properties, "node_scope", []any{"all_enabled", "selected"})
		}
	}
	for _, name := range []string{"Monitor", "MonitorCreateRequest"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			s.Value.Required = append(s.Value.Required, "notification_language")
		}
	}
	// User Monitors return null for node_scope; setEnum drops nullability.
	if s, ok := schemas["Monitor"]; ok && s.Value != nil {
		s.Value.Properties["node_scope"].Value.Nullable = true
	}
	configUnion := &openapi3.SchemaRef{Value: &openapi3.Schema{OneOf: openapi3.SchemaRefs{schemas["OfflineMonitorConfig"], schemas["HighTrafficMonitorConfig"], schemas["LowAllowanceMonitorConfig"], schemas["ExpiringSubscriptionMonitorConfig"]}}}
	for _, name := range []string{"Monitor", "MonitorCreateRequest", "MonitorUpdateRequest"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			s.Value.Properties["config"] = configUnion
		}
	}
	if s, ok := schemas["Alert"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "status", []any{"firing", "resolved", "cancelled"})
		setEnum(s.Value.Properties, "severity", []any{"warning", "critical"})
		setEnum(s.Value.Properties, "monitor_kind", []any{"offline", "high_traffic", "low_allowance", "expiring_subscription"})
		setEnum(s.Value.Properties, "resolution_reason", []any{"condition_cleared", "monitor_disabled", "monitor_deleted", "node_disabled", "node_removed_from_scope", "monitor_reconfigured", "user_unavailable", "user_deleted", "subscription_ended"})
	}
	for _, name := range []string{"EmailSendout", "EmailSendoutDetail", "EmailSendoutCreateRequest"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			setEnum(s.Value.Properties, "language", []any{"en", "zh-cn"})
			setEnum(s.Value.Properties, "audience", []any{"single", "all"})
		}
	}
	for _, name := range []string{"EmailSendout", "EmailSendoutDetail"} {
		if s, ok := schemas[name]; ok && s.Value != nil {
			setEnum(s.Value.Properties, "language", []any{"en", "zh-cn", "bilingual"})
			setEnum(s.Value.Properties, "audience", []any{"single", "all", "admins"})
			setEnum(s.Value.Properties, "source", []any{"manual", "automatic"})
			setEnum(s.Value.Properties, "automatic_kind", []any{"low_allowance", "allowance_exhausted", "allowance_restored", "daily_traffic_report"})
			setEnum(s.Value.Properties, "status", []any{"sending", "completed", "cancelled"})
			s.Value.Properties["counts"] = &openapi3.SchemaRef{Ref: "#/components/schemas/EmailSendoutCounts"}
		}
	}
	if s, ok := schemas["EmailSendoutRecipient"]; ok && s.Value != nil {
		setEnum(s.Value.Properties, "status", []any{"pending", "sending", "sent", "failed", "skipped", "cancelled"})
		setEnum(s.Value.Properties, "reason", []any{"delivery_failed", "smtp_disabled", "interrupted", "user_ineligible", "user_deleted", "not_admin"})
	}
	describeDailyTrafficReportSchemas(schemas)
	// ── doc skeleton ──────────────────────────────────────────────────────
	t := &openapi3.T{
		OpenAPI: "3.1.0",
		Info: &openapi3.Info{
			Title:   "Hysterical Panel API",
			Version: version.Version,
		},
		Paths: openapi3.NewPaths(),
		Components: &openapi3.Components{
			Schemas: schemas,
			SecuritySchemes: openapi3.SecuritySchemes{
				"cookieAuth": &openapi3.SecuritySchemeRef{
					Value: &openapi3.SecurityScheme{
						Type: "apiKey",
						Name: "pb_auth",
						In:   "cookie",
					},
				},
			},
		},
		Security: openapi3.SecurityRequirements{
			{"cookieAuth": {}},
		},
	}

	// ── helpers ───────────────────────────────────────────────────────────
	ref := func(name string) *openapi3.SchemaRef {
		return &openapi3.SchemaRef{Ref: fmt.Sprintf("#/components/schemas/%s", name)}
	}

	content := func(schemaRef *openapi3.SchemaRef) openapi3.Content {
		return openapi3.Content{
			"application/json": &openapi3.MediaType{Schema: schemaRef},
		}
	}

	arrayRef := func(name string) *openapi3.SchemaRef {
		return &openapi3.SchemaRef{
			Value: &openapi3.Schema{
				Type:  &openapi3.Types{"array"},
				Items: &openapi3.SchemaRef{Ref: fmt.Sprintf("#/components/schemas/%s", name)},
			},
		}
	}

	errRef := func(code int, desc string) *openapi3.ResponseRef {
		return &openapi3.ResponseRef{
			Value: &openapi3.Response{
				Description: &desc,
				Content:     content(ref("ErrorResponse")),
			},
		}
	}
	unauthorized := errRef(401, "Authentication required")
	forbidden := errRef(403, "Forbidden")
	notFound := errRef(404, "Not found")
	badRequest := errRef(400, "Bad request")

	idParam := func(desc string) *openapi3.ParameterRef {
		return &openapi3.ParameterRef{
			Value: &openapi3.Parameter{
				Name:     "id",
				In:       "path",
				Required: true,
				Schema:   &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
			},
		}
	}
	passkeyIdParam := &openapi3.ParameterRef{
		Value: &openapi3.Parameter{
			Name:     "passkeyId",
			In:       "path",
			Required: true,
			Schema:   &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
		},
	}
	oauthLinkIdParam := &openapi3.ParameterRef{
		Value: &openapi3.Parameter{
			Name:     "linkId",
			In:       "path",
			Required: true,
			Schema:   &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
		},
	}
	dateTimeQueryParam := func(name, desc string, required bool) *openapi3.ParameterRef {
		return &openapi3.ParameterRef{
			Value: &openapi3.Parameter{
				Name:        name,
				In:          "query",
				Required:    required,
				Description: desc,
				Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
			},
		}
	}
	stringQueryParam := func(name, desc string, enums ...any) *openapi3.ParameterRef {
		schema := openapi3.NewStringSchema()
		if len(enums) > 0 {
			schema.Enum = enums
		}
		return &openapi3.ParameterRef{Value: &openapi3.Parameter{Name: name, In: "query", Description: desc, Schema: &openapi3.SchemaRef{Value: schema}}}
	}
	intQueryParam := func(name, desc string) *openapi3.ParameterRef {
		return &openapi3.ParameterRef{Value: &openapi3.Parameter{Name: name, In: "query", Description: desc, Schema: &openapi3.SchemaRef{Value: openapi3.NewIntegerSchema()}}}
	}

	withAuth := func(op *openapi3.Operation) {
		if op.Responses == nil {
			op.Responses = openapi3.NewResponses()
		}
		op.Responses.Set("401", unauthorized)
		op.Responses.Set("403", forbidden)
	}

	// ── /traffic ──────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/traffic", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "panelTraffic",
				Summary:     "Get global traffic total for a UTC datetime range",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "from",
							In:          "query",
							Required:    true,
							Description: "Start datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "to",
							In:          "query",
							Required:    true,
							Description: "End datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
				},
				Responses: openapi3.NewResponses(
					openapi3.WithStatus(200, &openapi3.ResponseRef{
						Value: &openapi3.Response{
							Description: ptr("Global traffic total for the requested range"),
							Content:     content(ref("PanelTrafficResponse")),
						},
					}),
					openapi3.WithStatus(400, badRequest),
				),
			}
			withAuth(op)
			return op
		}(),
	})

	// ── /traffic/series ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/traffic/series", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "panelTrafficSeries",
				Summary:     "Get global traffic time series",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "granularity",
							In:          "query",
							Description: "Time bucket granularity",
							Schema: &openapi3.SchemaRef{
								Value: &openapi3.Schema{
									Type: &openapi3.Types{"string"},
									Enum: []any{"hourly", "daily"},
								},
							},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "from",
							In:          "query",
							Required:    true,
							Description: "Start datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "to",
							In:          "query",
							Required:    true,
							Description: "End datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Traffic series"),
						Content:     content(ref("TrafficSeriesResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/traffic/summary ───────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/traffic/summary", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "panelNodeTrafficSummary",
				Summary:     "Get per-node traffic totals for a UTC datetime range",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "from",
							In:          "query",
							Required:    true,
							Description: "Start datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "to",
							In:          "query",
							Required:    true,
							Description: "End datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
				},
				Responses: openapi3.NewResponses(
					openapi3.WithStatus(200, &openapi3.ResponseRef{
						Value: &openapi3.Response{
							Description: ptr("Per-node traffic totals for the requested range"),
							Content:     content(ref("PanelNodeTrafficResponse")),
						},
					}),
					openapi3.WithStatus(400, badRequest),
				),
			}
			withAuth(op)
			return op
		}(),
	})

	// ── /users/traffic/summary ───────────────────────────────────────────
	t.Paths.Set("/api/panel/users/traffic/summary", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "panelUserTrafficSummary",
				Summary:     "Get the 10 users with the most traffic across all nodes for a UTC datetime range",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					dateTimeQueryParam("from", "Start datetime (UTC, inclusive)", true),
					dateTimeQueryParam("to", "End datetime (UTC, inclusive)", true),
					stringQueryParam("sort", "Byte count that ranks users, highest first; defaults to total", "total", "tx", "rx"),
				},
				Responses: openapi3.NewResponses(
					openapi3.WithStatus(200, &openapi3.ResponseRef{
						Value: &openapi3.Response{
							Description: ptr("Highest-ranked users with traffic in the requested range"),
							Content:     content(ref("PanelUserTrafficResponse")),
						},
					}),
					openapi3.WithStatus(400, badRequest),
				),
			}
			withAuth(op)
			return op
		}(),
	})

	// ── /database/stats ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/database/stats", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "databaseStats",
				Summary:     "Get database storage and traffic table statistics",
				Tags:        []string{"database"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Database statistics"),
						Content:     content(ref("DatabaseStatsResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /database/prune ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/database/prune", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "pruneDatabaseTraffic",
				Summary:     "Delete hourly traffic data older than the retention period",
				Tags:        []string{"database"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deleted row counts"),
						Content:     content(ref("DatabasePruneResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes ────────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listNodes",
				Summary:     "List all nodes",
				Tags:        []string{"nodes"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Node list"),
						Content:     content(arrayRef("Node")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createNode",
				Summary:     "Create a new node",
				Tags:        []string{"nodes"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("NodeCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(201, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created node"),
						Content:     content(ref("Node")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id} ───────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getNode",
				Summary:     "Get node detail",
				Tags:        []string{"nodes"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Node detail"),
						Content:     content(ref("Node")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateNode",
				Summary:     "Update a node",
				Tags:        []string{"nodes"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("NodeUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated node"),
						Content:     content(ref("Node")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteNode",
				Summary:     "Delete a node",
				Tags:        []string{"nodes"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/test ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/test", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "testNode",
				Summary:     "Test node connectivity",
				Tags:        []string{"nodes"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Test result"),
						Content:     content(ref("NodeTestResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/reset-api-secret ──────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/reset-api-secret", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "resetNodeAPISecret",
				Summary:     "Regenerate a node's Hysteria Stats API secret (admin)",
				Tags:        []string{"nodes"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("New api_secret (shown once) and updated node"),
						Content:     content(ref("NodeAPISecretResetResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/traffic/summary ───────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/traffic/summary", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "nodeTrafficSummary",
				Summary:     "Get node-wide traffic summary for a UTC datetime range",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					dateTimeQueryParam("from", "Start datetime (UTC, inclusive)", true),
					dateTimeQueryParam("to", "End datetime (UTC, inclusive)", true),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Node traffic summary"),
						Content:     content(ref("NodeTrafficSummaryResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/current-speed ───────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/current-speed", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "nodeCurrentSpeed",
				Summary:     "Get the node's Current Speed and its top 10 users by speed",
				Tags:        []string{"traffic"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Node Current Speed in bytes per second"),
						Content:     content(ref("NodeCurrentSpeedResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/traffic/series ────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/traffic/series", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "nodeTrafficSeries",
				Summary:     "Get node-wide traffic time series",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "granularity",
							In:          "query",
							Description: "Time bucket granularity",
							Schema: &openapi3.SchemaRef{
								Value: &openapi3.Schema{
									Type: &openapi3.Types{"string"},
									Enum: []any{"hourly", "daily"},
								},
							},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "from",
							In:          "query",
							Description: "Start datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "to",
							In:          "query",
							Description: "End datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Traffic series"),
						Content:     content(ref("TrafficSeriesResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /nodes/{id}/live ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/nodes/{id}/live", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Node ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "nodeLive",
				Summary:     "On-demand diagnostics for a node",
				Tags:        []string{"live"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Live diagnostics"),
						Content:     content(ref("NodeLiveResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users ────────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/users", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listUsers",
				Summary:     "List users (paginated)",
				Tags:        []string{"users"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "page",
							In:          "query",
							Description: "Page number (1-based, default 1)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewIntegerSchema().WithDefault(1)},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "per_page",
							In:          "query",
							Description: "Page size (25, 50, or 100; default 25)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewIntegerSchema().WithDefault(25)},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "search",
							In:          "query",
							Description: "Filter by email, remark, role, or status substring; exact match on user ID or current auth_string",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "sort",
							In:          "query",
							Description: "Sort field (default created). Prefix with - for descending.",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithDefault("created")},
						},
					},
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Paginated user list"),
						Content:     content(ref("UserListResponse")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createUser",
				Summary:     "Create a new user",
				Tags:        []string{"users"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("UserCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created user"),
						Content:     content(ref("PanelUser")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/stats", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getUserStats",
				Summary:     "Get user count totals",
				Tags:        []string{"users"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("User totals"),
						Content:     content(ref("UserStatsResponse")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id} ───────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getUser",
				Summary:     "Get user detail (admin or self)",
				Tags:        []string{"users"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("User detail"),
						Content:     content(ref("UserDetail")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateUser",
				Summary:     "Update a user",
				Tags:        []string{"users"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("UserUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated user"),
						Content:     content(ref("UserDetail")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteUser",
				Summary:     "Delete a user",
				Tags:        []string{"users"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id}/reset-auth-string ─────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/reset-auth-string", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "resetUserAuthString",
				Summary:     "Regenerate a user's Hysteria auth key (active admin or self)",
				Tags:        []string{"users"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated user with the new auth_string"),
						Content:     content(ref("PanelUser")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id}/password ──────────────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/password", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "changeOwnPassword",
				Summary:     "Set a new panel password and sign out other sessions (active self only)",
				Tags:        []string{"users"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("PasswordChangeRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Replacement session token for the caller"),
						Content:     content(ref("PanelAuthResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("403", forbidden)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── passkeys ─────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/passkeys/login/options", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "passkeyLoginOptions",
				Summary:     "Start passkey login",
				Tags:        []string{"passkeys"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Passkey login challenge"),
						Content:     content(ref("PasskeyOptionsResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	t.Paths.Set("/api/panel/passkeys/login/finish", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "passkeyLoginFinish",
				Summary:     "Finish passkey login",
				Tags:        []string{"passkeys"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("PasskeyFinishRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("PocketBase auth response"),
						Content:     content(ref("PanelAuthResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("403", forbidden)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	t.Paths.Set("/api/panel/passkeys/confirmation/finish", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "passkeyConfirmationFinish",
				Summary:     "Finish a password sign-in with a Passkey Confirmation",
				Description: "Takes the challenge from a PasskeyConfirmationRequired response. The challenge is single-use; any failure requires signing in with the password again.",
				Tags:        []string{"passkeys"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("PasskeyFinishRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("PocketBase auth response"),
						Content:     content(ref("PanelAuthResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("403", forbidden)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/{id}/passkeys", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listPasskeys",
				Summary:     "List passkeys for a user (admin or self)",
				Tags:        []string{"passkeys"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Passkey list"),
						Content:     content(arrayRef("Passkey")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/{id}/passkeys/registration/options", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "passkeyRegistrationOptions",
				Summary:     "Start self passkey enrollment",
				Tags:        []string{"passkeys"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Passkey registration challenge"),
						Content:     content(ref("PasskeyOptionsResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/{id}/passkeys/registration/finish", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "passkeyRegistrationFinish",
				Summary:     "Finish self passkey enrollment",
				Tags:        []string{"passkeys"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("PasskeyFinishRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created passkey"),
						Content:     content(ref("Passkey")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/{id}/passkeys/{passkeyId}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), passkeyIdParam},
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deletePasskey",
				Summary:     "Delete a passkey (admin or self)",
				Tags:        []string{"passkeys"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── OAuth2 links ──────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/oauth-links", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listOAuthLinks",
				Summary:     "List OAuth2 sign-in links for a user (admin or self)",
				Tags:        []string{"oauth2"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("OAuth2 link list"),
						Content:     content(arrayRef("OAuthLink")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/users/{id}/oauth-links/{linkId}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), oauthLinkIdParam},
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteOAuthLink",
				Summary:     "Unlink an OAuth2 sign-in (admin or self)",
				Tags:        []string{"oauth2"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id}/traffic/summary ───────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/traffic/summary", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "trafficSummary",
				Summary:     "Get user traffic summary for a UTC datetime range (admin or self)",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					dateTimeQueryParam("from", "Start datetime (UTC, inclusive)", true),
					dateTimeQueryParam("to", "End datetime (UTC, inclusive)", true),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Traffic summary"),
						Content:     content(ref("TrafficSummaryResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id}/current-speed ───────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/current-speed", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "userCurrentSpeed",
				Summary:     "Get the user's nonzero Current Speed on each enabled node (admin or self)",
				Tags:        []string{"traffic"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("User Current Speed in bytes per second"),
						Content:     content(ref("UserCurrentSpeedResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /users/{id}/traffic/series ────────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/traffic/series", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "trafficSeries",
				Summary:     "Get user traffic time series (admin or self)",
				Tags:        []string{"traffic"},
				Parameters: openapi3.Parameters{
					{
						Value: &openapi3.Parameter{
							Name:        "granularity",
							In:          "query",
							Description: "Time bucket granularity",
							Schema: &openapi3.SchemaRef{
								Value: &openapi3.Schema{
									Type: &openapi3.Types{"string"},
									Enum: []any{"hourly", "daily"},
								},
							},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "from",
							In:          "query",
							Description: "Start datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "to",
							In:          "query",
							Description: "End datetime (UTC, inclusive)",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema().WithFormat("date-time")},
						},
					},
					{
						Value: &openapi3.Parameter{
							Name:        "node",
							In:          "query",
							Description: "Filter by node ID",
							Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
						},
					},
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Traffic series"),
						Content:     content(ref("TrafficSeriesResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /config ─────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/config", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "panelConfig",
				Summary:     "Public panel configuration",
				Tags:        []string{"config"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Public panel URLs and version"),
						Content:     content(ref("PanelConfigResponse")),
					},
				})),
			}
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	// ── /users/{id}/live ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/users/{id}/live", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "userLive",
				Summary:     "Real-time diagnostics for a user (admin)",
				Tags:        []string{"live"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Live diagnostics"),
						Content:     content(ref("LiveResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /register (public) ─────────────────────────────────────────────────
	t.Paths.Set("/api/panel/register", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "register",
				Summary:     "Self-service registration",
				Tags:        []string{"registration"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("RegisterRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Auth response, or requires_verification when an email must be confirmed"),
						Content:     content(ref("RegisterResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("403", forbidden)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	// ── /settings ──────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/settings", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getSettings",
				Summary:     "Get registration / invitation feature flags",
				Tags:        []string{"settings"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Current settings"),
						Content:     content(ref("SettingsResponse")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateSettings",
				Summary:     "Update registration / invitation feature flags",
				Tags:        []string{"settings"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("SettingsUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated settings"),
						Content:     content(ref("SettingsResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /management-api/rotate ───────────────────────────────────────────
	t.Paths.Set("/api/panel/management-api/rotate", &openapi3.PathItem{
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "rotateManagementAPIToken",
				Summary:     "Generate a new Management API token, replacing any existing one",
				Tags:        []string{"settings"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("New management API token (shown once)"),
						Content:     content(ref("ManagementAPITokenResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /management-api/openapi.json ─────────────────────────────────────
	t.Paths.Set("/api/panel/management-api/openapi.json", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getManagementAPISpec",
				Summary:     "Get the Management API OpenAPI document, even while the API is turned off",
				Tags:        []string{"settings"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("OpenAPI 3.1 document for /api/mgmt/*"),
						Content:     content(&openapi3.SchemaRef{Value: openapi3.NewObjectSchema().WithAnyAdditionalProperties()}),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
	})

	// ── /notification-channels ────────────────────────────────────────────
	t.Paths.Set("/api/panel/notification-channels", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listNotificationChannels",
				Summary:     "List notification channel metadata",
				Tags:        []string{"notification channels"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Notification channels without URLs or credentials"),
						Content:     content(arrayRef("NotificationChannel")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createNotificationChannel",
				Summary:     "Create an encrypted notification channel",
				Tags:        []string{"notification channels"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("NotificationChannelCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created channel metadata without its URL"),
						Content:     content(ref("NotificationChannel")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/notification-channels/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Notification channel ID")},
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateNotificationChannel",
				Summary:     "Update notification channel metadata or replace its URL",
				Tags:        []string{"notification channels"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("NotificationChannelUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated channel metadata without its URL"),
						Content:     content(ref("NotificationChannel")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteNotificationChannel",
				Summary:     "Permanently delete a notification channel",
				Tags:        []string{"notification channels"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deleted channel confirmation"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/notification-channels/{id}/test", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Notification channel ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "testNotificationChannel",
				Summary:     "Send a fixed notification-channel test message",
				Tags:        []string{"notification channels"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Persisted test outcome; provider delivery failures are reported in the body"),
						Content:     content(ref("NotificationChannelTestResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/notification-channels/{id}/reveal/options", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Notification channel ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "notificationChannelRevealOptions",
				Summary:     "Start a passkey verification to reveal one notification channel URL",
				Tags:        []string{"notification channels", "passkeys"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Scoped passkey challenge"),
						Content:     content(ref("PasskeyOptionsResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/notification-channels/{id}/reveal/finish", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Notification channel ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "notificationChannelRevealFinish",
				Summary:     "Finish a scoped passkey verification and reveal one URL",
				Tags:        []string{"notification channels", "passkeys"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("PasskeyFinishRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("The selected channel URL after a fresh passkey assertion"),
						Content:     content(ref("NotificationChannelRevealResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /oidc-clients ─────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/oidc-clients", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listOIDCClients",
				Summary:     "List Connected Apps without their secrets",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Connected Apps"),
						Content:     content(arrayRef("OIDCClient")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createOIDCClient",
				Summary:     "Register a Connected App and return its client secret once",
				Tags:        []string{"connected apps"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("OIDCClientCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created Connected App and its plaintext client secret"),
						Content:     content(ref("OIDCClientSecretResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/oidc-clients/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Connected App ID")},
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateOIDCClient",
				Summary:     "Update a Connected App",
				Tags:        []string{"connected apps"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("OIDCClientUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated Connected App"),
						Content:     content(ref("OIDCClient")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteOIDCClient",
				Summary:     "Delete a Connected App with its grants and tokens",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deleted Connected App confirmation"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	t.Paths.Set("/api/panel/oidc-clients/{id}/rotate-secret", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Connected App ID")},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "rotateOIDCClientSecret",
				Summary:     "Replace a Connected App's client secret and return it once",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Connected App and its new plaintext client secret"),
						Content:     content(ref("OIDCClientSecretResponse")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /oidc/requests (consent) ──────────────────────────────────────────
	handleParam := &openapi3.ParameterRef{
		Value: &openapi3.Parameter{
			Name:        "handle",
			In:          "path",
			Required:    true,
			Description: "Authorization request handle from the consent page URL",
			Schema:      &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
		},
	}
	decisionOp := func(id, summary string, auth bool) *openapi3.Operation {
		op := &openapi3.Operation{
			OperationID: id,
			Summary:     summary,
			Tags:        []string{"connected apps"},
			Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
				Value: &openapi3.Response{
					Description: ptr("Where the browser goes next"),
					Content:     content(ref("OIDCAuthorizationDecision")),
				},
			})),
		}
		op.Responses.Set("404", notFound)
		if auth {
			op.Responses.Set("400", badRequest)
			op.Responses.Set("403", forbidden)
			withAuth(op)
		}
		return op
	}
	t.Paths.Set("/api/panel/oidc/requests/{handle}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{handleParam},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getOIDCAuthorizationRequest",
				Summary:     "Describe a pending Connected App sign-in for the consent page",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Pending authorization request"),
						Content:     content(ref("OIDCAuthorizationRequest")),
					},
				})),
			}
			op.Responses.Set("403", forbidden)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})
	t.Paths.Set("/api/panel/oidc/requests/{handle}/approve", &openapi3.PathItem{
		Parameters: openapi3.Parameters{handleParam},
		Post:       decisionOp("approveOIDCAuthorizationRequest", "Approve a Connected App sign-in and return the redirect with a code", true),
	})
	t.Paths.Set("/api/panel/oidc/requests/{handle}/deny", &openapi3.PathItem{
		Parameters: openapi3.Parameters{handleParam},
		Post:       decisionOp("denyOIDCAuthorizationRequest", "Deny a Connected App sign-in", true),
	})
	t.Paths.Set("/api/panel/oidc/requests/{handle}/abort", &openapi3.PathItem{
		Parameters: openapi3.Parameters{handleParam},
		Post:       decisionOp("abortOIDCAuthorizationRequest", "End a Connected App sign-in for a visitor who is not signed in", false),
	})
	grantIDParam := &openapi3.ParameterRef{
		Value: &openapi3.Parameter{
			Name:     "grantId",
			In:       "path",
			Required: true,
			Schema:   &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
		},
	}
	t.Paths.Set("/api/panel/users/{id}/oidc-grants", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listOIDCGrants",
				Summary:     "List the Connected Apps a user has authorized (admin or self)",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Authorized apps, newest first"),
						Content:     content(arrayRef("OIDCGrant")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})
	t.Paths.Set("/api/panel/users/{id}/oidc-grants/{grantId}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), grantIDParam},
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "revokeOIDCGrant",
				Summary:     "Revoke a Connected App's access to a user (admin or self)",
				Tags:        []string{"connected apps"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Revocation confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── monitoring ────────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/monitors", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{OperationID: "listMonitors", Summary: "List active monitor configurations", Tags: []string{"monitoring"}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Monitor list"), Content: content(arrayRef("Monitor"))}}))}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{OperationID: "createMonitor", Summary: "Create a monitor", Tags: []string{"monitoring"}, RequestBody: &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref("MonitorCreateRequest"))}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Created monitor"), Content: content(ref("Monitor"))}}))}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})
	t.Paths.Set("/api/panel/monitors/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Monitor ID")},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{OperationID: "getMonitor", Summary: "Get monitor detail", Tags: []string{"monitoring"}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Monitor detail"), Content: content(ref("Monitor"))}}))}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{OperationID: "updateMonitor", Summary: "Update a monitor", Tags: []string{"monitoring"}, RequestBody: &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref("MonitorUpdateRequest"))}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Updated monitor"), Content: content(ref("Monitor"))}}))}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{OperationID: "deleteMonitor", Summary: "Soft-delete a monitor", Tags: []string{"monitoring"}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Deletion confirmed"), Content: content(ref("DeleteResponse"))}}))}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})
	t.Paths.Set("/api/panel/alerts", &openapi3.PathItem{Get: func() *openapi3.Operation {
		op := &openapi3.Operation{OperationID: "listAlerts", Summary: "List current and historical alerts", Tags: []string{"monitoring"}, Parameters: openapi3.Parameters{stringQueryParam("status", "Alert status", "firing", "resolved", "cancelled", "history"), stringQueryParam("node_id", "Node ID"), stringQueryParam("monitor_id", "Monitor ID"), stringQueryParam("severity", "Severity", "warning", "critical"), intQueryParam("page", "Page number"), intQueryParam("per_page", "Page size: 25, 50, or 100")}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Paginated alerts"), Content: content(ref("AlertListResponse"))}}))}
		withAuth(op)
		return op
	}()})
	t.Paths.Set("/api/panel/alerts/summary", &openapi3.PathItem{Get: func() *openapi3.Operation {
		op := &openapi3.Operation{OperationID: "alertSummary", Summary: "Summarize firing alerts", Tags: []string{"monitoring"}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Active alert summary"), Content: content(ref("AlertSummaryResponse"))}}))}
		withAuth(op)
		return op
	}()})
	t.Paths.Set("/api/panel/nodes/{id}/alerts", &openapi3.PathItem{Parameters: openapi3.Parameters{idParam("Node ID")}, Get: func() *openapi3.Operation {
		op := &openapi3.Operation{OperationID: "nodeAlerts", Summary: "List alerts for one node", Tags: []string{"monitoring", "nodes"}, Parameters: openapi3.Parameters{stringQueryParam("status", "Alert status", "firing", "resolved", "cancelled"), stringQueryParam("monitor_id", "Monitor ID"), stringQueryParam("severity", "Severity", "warning", "critical"), intQueryParam("page", "Page number"), intQueryParam("per_page", "Page size: 25, 50, or 100")}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Node alerts"), Content: content(ref("AlertListResponse"))}}))}
		op.Responses.Set("404", notFound)
		withAuth(op)
		return op
	}()})
	t.Paths.Set("/api/panel/users/{id}/alerts", &openapi3.PathItem{Parameters: openapi3.Parameters{idParam("User ID")}, Get: func() *openapi3.Operation {
		op := &openapi3.Operation{OperationID: "userAlerts", Summary: "List alerts for one user", Tags: []string{"monitoring", "users"}, Parameters: openapi3.Parameters{stringQueryParam("status", "Alert status", "firing", "resolved", "cancelled"), stringQueryParam("monitor_id", "Monitor ID"), stringQueryParam("severity", "Severity", "warning", "critical"), intQueryParam("page", "Page number"), intQueryParam("per_page", "Page size: 25, 50, or 100")}, Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("User alerts"), Content: content(ref("AlertListResponse"))}}))}
		op.Responses.Set("404", notFound)
		withAuth(op)
		return op
	}()})

	// ── /invitations ───────────────────────────────────────────────────────
	t.Paths.Set("/api/panel/invitations", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listInvitations",
				Summary:     "List invitations",
				Tags:        []string{"invitations"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Invitation list"),
						Content:     content(arrayRef("Invitation")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createInvitation",
				Summary:     "Create an invitation (optionally email it)",
				Tags:        []string{"invitations"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(false).
						WithJSONSchemaRef(ref("InvitationCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created invitation"),
						Content:     content(ref("Invitation")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /invitations/{id} ──────────────────────────────────────────────────
	t.Paths.Set("/api/panel/invitations/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Invitation ID")},
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteInvitation",
				Summary:     "Delete an invitation",
				Tags:        []string{"invitations"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /ignored-connection-ips ────────────────────────────────────────────
	t.Paths.Set("/api/panel/ignored-connection-ips", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listIgnoredConnectionIPs",
				Summary:     "List globally ignored connection IPs",
				Tags:        []string{"ignored-connection-ips"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Ignored connection IP list"),
						Content:     content(arrayRef("IgnoredConnectionIP")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createIgnoredConnectionIP",
				Summary:     "Ignore a connection IP globally",
				Tags:        []string{"ignored-connection-ips"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("IgnoredConnectionIPCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Ignored connection IP (existing or newly created)"),
						Content:     content(ref("IgnoredConnectionIP")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})

	// ── /ignored-connection-ips/{id} ───────────────────────────────────────
	t.Paths.Set("/api/panel/ignored-connection-ips/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Ignored connection IP ID")},
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteIgnoredConnectionIP",
				Summary:     "Remove a globally ignored connection IP",
				Tags:        []string{"ignored-connection-ips"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── /resource-links ────────────────────────────────────────────────────
	// Public paths live outside /api/panel; every other path in this block
	// requires a session.
	resourceLinkIDParam := idParam("Resource link ID")
	t.Paths.Set("/api/panel/resource-links", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listResourceLinks",
				Summary:     "List the links shown to every User",
				Tags:        []string{"resource-links"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Resource links in display order"),
						Content:     content(arrayRef("ResourceLink")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "createResourceLink",
				Summary:     "Create a resource link and fetch its title and favicon",
				Tags:        []string{"resource-links"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("ResourceLinkCreateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Created resource link"),
						Content:     content(ref("ManagedResourceLink")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			withAuth(op)
			return op
		}(),
	})
	t.Paths.Set("/api/panel/resource-links/manage", &openapi3.PathItem{
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "listManagedResourceLinks",
				Summary:     "List resource links with URLs and visit stats",
				Tags:        []string{"resource-links"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Managed resource links in display order"),
						Content:     content(arrayRef("ManagedResourceLink")),
					},
				})),
			}
			withAuth(op)
			return op
		}(),
	})
	reorder := &openapi3.Operation{
		OperationID: "reorderResourceLinks",
		Summary:     "Replace the display order",
		Tags:        []string{"resource-links"},
		RequestBody: &openapi3.RequestBodyRef{
			Value: openapi3.NewRequestBody().
				WithRequired(true).
				WithJSONSchemaRef(ref("ResourceLinkOrderRequest")),
		},
		Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
			Value: &openapi3.Response{
				Description: ptr("Resource links in their new order"),
				Content:     content(arrayRef("ManagedResourceLink")),
			},
		})),
	}
	// The id list must name every stored link exactly once; a stale list is
	// rejected instead of partially applied.
	reorder.Responses.Set("409", errRef(409, "Resource link order is out of date"))
	withAuth(reorder)
	t.Paths.Set("/api/panel/resource-links/order", &openapi3.PathItem{Put: reorder})
	t.Paths.Set("/api/panel/resource-links/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{resourceLinkIDParam},
		Patch: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "updateResourceLink",
				Summary:     "Update a link's URL or manual title",
				Tags:        []string{"resource-links"},
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().
						WithRequired(true).
						WithJSONSchemaRef(ref("ResourceLinkUpdateRequest")),
				},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Updated resource link"),
						Content:     content(ref("ManagedResourceLink")),
					},
				})),
			}
			op.Responses.Set("400", badRequest)
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
		Delete: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "deleteResourceLink",
				Summary:     "Delete a resource link",
				Tags:        []string{"resource-links"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Deletion confirmed"),
						Content:     content(ref("DeleteResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			withAuth(op)
			return op
		}(),
	})

	// ── public /api/resource-links/{id} ────────────────────────────────────
	faviconContent := openapi3.Content{
		"image/*": &openapi3.MediaType{
			Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{
				Type:   &openapi3.Types{"string"},
				Format: "binary",
			}},
		},
	}
	t.Paths.Set("/api/resource-links/{id}/visit", &openapi3.PathItem{
		Parameters: openapi3.Parameters{resourceLinkIDParam},
		Post: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "visitResourceLink",
				Summary:     "Count a visit and resolve the target URL",
				Tags:        []string{"resource-links"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Target URL"),
						Content:     content(ref("ResourceLinkVisitResponse")),
					},
				})),
			}
			op.Responses.Set("404", notFound)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})
	t.Paths.Set("/api/resource-links/{id}/favicon", &openapi3.PathItem{
		Parameters: openapi3.Parameters{resourceLinkIDParam},
		Get: func() *openapi3.Operation {
			op := &openapi3.Operation{
				OperationID: "getResourceLinkFavicon",
				Summary:     "Serve the stored favicon",
				Tags:        []string{"resource-links"},
				Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{
					Value: &openapi3.Response{
						Description: ptr("Stored favicon bytes"),
						Content:     faviconContent,
					},
				})),
			}
			op.Responses.Set("304", &openapi3.ResponseRef{
				Value: openapi3.NewResponse().WithDescription("Favicon unchanged for this ETag"),
			})
			op.Responses.Set("404", notFound)
			op.Security = &openapi3.SecurityRequirements{}
			return op
		}(),
	})

	subOp := func(id, summary, response, body string) *openapi3.Operation {
		op := &openapi3.Operation{
			OperationID: id, Summary: summary, Tags: []string{"subscriptions"},
			Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
				Description: ptr(summary), Content: content(ref(response)),
			}})),
		}
		if body != "" {
			op.RequestBody = &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref(body))}
			op.Responses.Set("400", badRequest)
		}
		withAuth(op)
		return op
	}
	listTypes := subOp("listSubscriptionTypes", "List subscription types", "SubscriptionType", "")
	listTypes.Responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Subscription types"), Content: content(arrayRef("SubscriptionType"))}})
	listGrants := subOp("listUserSubscriptions", "List a user's subscriptions", "UserSubscription", "")
	listGrants.Responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Subscriptions"), Content: content(arrayRef("UserSubscription"))}})
	t.Paths.Set("/api/panel/subscription-types", &openapi3.PathItem{
		Get:  listTypes,
		Post: subOp("createSubscriptionType", "Create a subscription type", "SubscriptionType", "SubscriptionTypeCreateRequest"),
	})
	t.Paths.Set("/api/panel/subscription-types/{id}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("Subscription type ID")},
		Patch:      subOp("updateSubscriptionType", "Update a subscription type", "SubscriptionType", "SubscriptionTypeUpdateRequest"),
		Delete:     subOp("deleteSubscriptionType", "Delete an unused subscription type", "DeleteResponse", ""),
	})
	t.Paths.Set("/api/panel/users/{id}/subscriptions", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID")},
		Get:        listGrants,
		Post:       subOp("grantSubscription", "Grant or queue a subscription", "UserSubscription", "SubscriptionGrantRequest"),
	})
	subscriptionIdParam := &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: "subscriptionId", In: "path", Required: true,
		Schema: &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
	}}
	t.Paths.Set("/api/panel/users/{id}/subscriptions/{subscriptionId}", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), subscriptionIdParam},
		Delete:     subOp("terminateSubscription", "Terminate a current or queued subscription", "DeleteResponse", ""),
	})
	t.Paths.Set("/api/panel/users/{id}/subscriptions/{subscriptionId}/top-up", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), subscriptionIdParam},
		Post:       subOp("topUpSubscription", "Add bytes to the current subscription window", "UserSubscription", "SubscriptionTopUpRequest"),
	})
	reschedule := subOp("rescheduleSubscription", "Move the current subscription, and a queued one with it, to a new start", "UserSubscription", "SubscriptionRescheduleRequest")
	reschedule.Responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Description: ptr("Subscriptions after the reschedule"), Content: content(arrayRef("UserSubscription"))}})
	t.Paths.Set("/api/panel/users/{id}/subscriptions/{subscriptionId}/reschedule", &openapi3.PathItem{
		Parameters: openapi3.Parameters{idParam("User ID"), subscriptionIdParam},
		Post:       reschedule,
	})

	// ── /email-sendouts ────────────────────────────────────────────────────
	smtpUnavailable := errRef(503, "SMTP is not configured")
	sendoutOp := func(id, summary string, response *openapi3.SchemaRef, body string) *openapi3.Operation {
		op := &openapi3.Operation{
			OperationID: id, Summary: summary, Tags: []string{"email sendouts"},
			Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
				Description: ptr(summary), Content: content(response),
			}})),
		}
		if body != "" {
			op.RequestBody = &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref(body))}
			op.Responses.Set("400", badRequest)
		}
		withAuth(op)
		return op
	}
	sendoutQueryParam := func(name, desc string) *openapi3.ParameterRef {
		return &openapi3.ParameterRef{Value: &openapi3.Parameter{
			Name: name, In: "query", Description: desc,
			Schema: &openapi3.SchemaRef{Value: openapi3.NewStringSchema()},
		}}
	}
	sendoutIDParams := openapi3.Parameters{idParam("Email Sendout ID")}

	createSendout := sendoutOp("createEmailSendout", "Queue an Email Sendout", ref("EmailSendout"), "EmailSendoutCreateRequest")
	createSendout.Responses.Set("503", smtpUnavailable)
	t.Paths.Set("/api/panel/email-sendouts", &openapi3.PathItem{
		Get:  sendoutOp("listEmailSendouts", "List Email Sendouts, newest first", arrayRef("EmailSendout"), ""),
		Post: createSendout,
	})
	t.Paths.Set("/api/panel/email-sendouts/context", &openapi3.PathItem{
		Get: sendoutOp("getEmailSendoutContext", "Get the template inputs, SMTP availability and audience size", ref("EmailSendoutContextResponse"), ""),
	})
	t.Paths.Find("/api/panel/email-sendouts").Get.Parameters = openapi3.Parameters{sendoutQueryParam("source", "Only Sendouts from this source: manual or automatic")}
	candidates := sendoutOp("listEmailSendoutCandidates", "Search active and verified Users by email", arrayRef("EmailSendoutRecipientCandidate"), "")
	candidates.Parameters = openapi3.Parameters{sendoutQueryParam("search", "Email substring")}
	t.Paths.Set("/api/panel/email-sendouts/eligible-recipients", &openapi3.PathItem{Get: candidates})

	getSendout := sendoutOp("getEmailSendout", "Get an Email Sendout with its content", ref("EmailSendoutDetail"), "")
	getSendout.Responses.Set("404", notFound)
	t.Paths.Set("/api/panel/email-sendouts/{id}", &openapi3.PathItem{Parameters: sendoutIDParams, Get: getSendout})

	recipients := sendoutOp("listEmailSendoutRecipients", "List a Sendout's recipients by email", arrayRef("EmailSendoutRecipient"), "")
	recipients.Parameters = openapi3.Parameters{sendoutQueryParam("status", "Only recipients in this status")}
	recipients.Responses.Set("400", badRequest)
	recipients.Responses.Set("404", notFound)
	t.Paths.Set("/api/panel/email-sendouts/{id}/recipients", &openapi3.PathItem{Parameters: sendoutIDParams, Get: recipients})

	cancelSendout := sendoutOp("cancelEmailSendout", "Cancel a Sendout's pending recipients", ref("EmailSendout"), "")
	cancelSendout.Responses.Set("400", badRequest)
	cancelSendout.Responses.Set("404", notFound)
	t.Paths.Set("/api/panel/email-sendouts/{id}/cancel", &openapi3.PathItem{Parameters: sendoutIDParams, Post: cancelSendout})

	resendSendout := sendoutOp("resendEmailSendout", "Requeue failed recipients at the tail of the queue", ref("EmailSendoutResendResponse"), "EmailSendoutResendRequest")
	resendSendout.Responses.Set("404", notFound)
	resendSendout.Responses.Set("503", smtpUnavailable)
	t.Paths.Set("/api/panel/email-sendouts/{id}/resend", &openapi3.PathItem{Parameters: sendoutIDParams, Post: resendSendout})

	addAutomaticEmailPaths(t, ref, withAuth, notFound, badRequest)
	addDailyTrafficReportPaths(t, ref, withAuth, badRequest, smtpUnavailable)
	addAnnouncementPaths(t, announcementPathDeps{ref: ref, withAuth: withAuth, notFound: notFound, badRequest: badRequest})
	addSessionPaths(t, ref, withAuth)

	return t, nil
}

// MarshalOpenAPISpec builds the spec and returns it as pretty-printed JSON.
func MarshalOpenAPISpec() ([]byte, error) {
	spec, err := BuildOpenAPISpec()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(spec, "", "  ")
}

func ptr(s string) *string { return &s }

// generateSchemas builds one schema per DTO value. Each type gets its own
// generator so shared internal schema objects cannot leak enums between types.
func generateSchemas(defs map[string]any) (openapi3.Schemas, error) {
	schemas := make(openapi3.Schemas, len(defs))
	for name, typ := range defs {
		ref, err := openapi3gen.NewGenerator().NewSchemaRefForValue(typ, nil)
		if err != nil {
			return nil, fmt.Errorf("schema %q: %w", name, err)
		}
		schemas[name] = ref
	}
	return schemas, nil
}

// handleOpenAPISpec serves the generated OpenAPI JSON document.
func handleOpenAPISpec(e *core.RequestEvent) error {
	spec, err := BuildOpenAPISpec()
	if err != nil {
		return err
	}
	return writeSpecJSON(e, spec)
}

// writeSpecJSON writes an OpenAPI document as uncached, indented JSON.
func writeSpecJSON(e *core.RequestEvent, spec *openapi3.T) error {
	b, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}
	e.Response.Header().Set("Content-Type", "application/json")
	e.Response.Header().Set("Cache-Control", "no-cache")
	e.Response.WriteHeader(http.StatusOK)
	_, err = e.Response.Write(b)
	return err
}

func addAutomaticEmailPaths(t *openapi3.T, ref func(string) *openapi3.SchemaRef, withAuth func(*openapi3.Operation), notFound, badRequest *openapi3.ResponseRef) {
	op := func(id, summary, response, body string) *openapi3.Operation {
		o := &openapi3.Operation{
			OperationID: id, Summary: summary, Tags: []string{"automatic emails"},
			Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
				Description: ptr(summary),
				Content:     openapi3.NewContentWithJSONSchemaRef(ref(response)),
			}})),
		}
		if body != "" {
			o.RequestBody = &openapi3.RequestBodyRef{Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchemaRef(ref(body))}
			o.Responses.Set("400", badRequest)
		}
		withAuth(o)
		return o
	}
	kindParam := &openapi3.ParameterRef{Value: &openapi3.Parameter{
		Name: "kind", In: "path", Required: true, Description: "Automatic Email Kind",
		Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string"}, Enum: []any{"low_allowance", "allowance_exhausted", "allowance_restored"}}},
	}}
	t.Paths.Set("/api/panel/automatic-emails", &openapi3.PathItem{
		Get: op("listAutomaticEmails", "List Automatic Email Kinds with their switch and template state", "AutomaticEmailsResponse", ""),
	})
	get := op("getAutomaticEmail", "Get one Automatic Email Kind with its template", "AutomaticEmailKindDetail", "")
	get.Responses.Set("404", notFound)
	patch := op("updateAutomaticEmail", "Enable or disable a Kind, or set the low allowance threshold", "AutomaticEmailKindDetail", "AutomaticEmailKindUpdateRequest")
	patch.Responses.Set("404", notFound)
	t.Paths.Set("/api/panel/automatic-emails/{kind}", &openapi3.PathItem{Parameters: openapi3.Parameters{kindParam}, Get: get, Patch: patch})
	put := op("saveAutomaticEmailTemplate", "Save a Kind's template", "AutomaticEmailKindDetail", "AutomaticEmailTemplateRequest")
	put.Responses.Set("404", notFound)
	t.Paths.Set("/api/panel/automatic-emails/{kind}/template", &openapi3.PathItem{Parameters: openapi3.Parameters{kindParam}, Put: put})
}

func addSessionPaths(t *openapi3.T, ref func(string) *openapi3.SchemaRef, withAuth func(*openapi3.Operation)) {
	getSession := &openapi3.Operation{
		OperationID: "getPanelSession",
		Summary:     "Get the signed-in user summary and JWT timing bounds",
		Tags:        []string{"auth"},
		Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
			Description: ptr("Active panel session"),
			Content:     openapi3.NewContentWithJSONSchemaRef(ref("PanelSessionResponse")),
		}})),
	}
	withAuth(getSession)
	t.Paths.Set("/api/panel/session", &openapi3.PathItem{Get: getSession})

	logout := &openapi3.Operation{
		OperationID: "logoutPanelSession",
		Summary:     "Clear the HttpOnly panel auth cookie",
		Tags:        []string{"auth"},
		Security:    &openapi3.SecurityRequirements{},
		Responses: openapi3.NewResponses(openapi3.WithStatus(200, &openapi3.ResponseRef{Value: &openapi3.Response{
			Description: ptr("Session cookie cleared"),
			Content:     openapi3.NewContentWithJSONSchemaRef(ref("LogoutResponse")),
		}})),
	}
	t.Paths.Set("/api/panel/logout", &openapi3.PathItem{Post: logout})
}
