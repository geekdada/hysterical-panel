package api

// ── Node ──────────────────────────────────────────────────────────────────────

// Node is the public representation returned by every node endpoint.
// api_secret is intentionally omitted.
type Node struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	APIURL         string `json:"api_url"`
	PollInterval   int    `json:"poll_interval"`
	Enabled        bool   `json:"enabled"`
	LastPolledAt   string `json:"last_polled_at"`
	LastError      string `json:"last_error"`
	Health         string `json:"health"` // "ok" | "error" | "never"
	CurrentTxSpeed int64  `json:"current_tx_speed"`
	CurrentRxSpeed int64  `json:"current_rx_speed"`
	PeakSpeed24h   *int64 `json:"peak_speed_24h"`
	PeakSpeed1h    *int64 `json:"peak_speed_1h"`
	AverageSpeed1h *int64 `json:"average_speed_1h"`
	OnlineDevices  *int64 `json:"online_devices"`
}

// NodeCreateRequest is the body for POST /nodes.
type NodeCreateRequest struct {
	Name         string `json:"name"`
	APIURL       string `json:"api_url"`
	APISecret    string `json:"api_secret"`
	PollInterval *int   `json:"poll_interval,omitempty"`
	Enabled      *bool  `json:"enabled,omitempty"`
}

// NodeUpdateRequest is the body for PATCH /nodes/{id}.
// All fields optional; api_secret omitted means unchanged, empty string is an error.
type NodeUpdateRequest struct {
	Name         *string `json:"name,omitempty"`
	APIURL       *string `json:"api_url,omitempty"`
	APISecret    *string `json:"api_secret,omitempty"`
	PollInterval *int    `json:"poll_interval,omitempty"`
	Enabled      *bool   `json:"enabled,omitempty"`
}

// NodeTestResponse is the body returned by POST /nodes/{id}/test.
type NodeTestResponse struct {
	OK        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}

// NodeAPISecretResetResponse is returned by POST /nodes/{id}/reset-api-secret.
// api_secret is revealed once so the admin can update the Hysteria server config.
type NodeAPISecretResetResponse struct {
	APISecret string `json:"api_secret"`
	Node      Node   `json:"node"`
}

// ── Notification channels ───────────────────────────────────────────────────

// NotificationChannel is the public, non-secret representation of an outbound
// destination. Its Shoutrrr URL and encrypted ciphertext are never returned by
// ordinary channel endpoints.
type NotificationChannel struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Service        string  `json:"service"`
	Enabled        bool    `json:"enabled"`
	LastTestStatus string  `json:"last_test_status"` // "never" | "succeeded" | "failed"
	LastTestedAt   *string `json:"last_tested_at,omitempty"`
	LastTestError  string  `json:"last_test_error,omitempty"` // "timed_out" | "delivery_failed"
	Created        string  `json:"created"`
	Updated        string  `json:"updated"`
}

// NotificationChannelCreateRequest creates one destination. The URL is
// encrypted before persistence and is never returned in the response.
type NotificationChannelCreateRequest struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled *bool  `json:"enabled,omitempty"`
}

// NotificationChannelUpdateRequest updates Channel metadata or replaces its
// URL. Omitted URL leaves it unchanged; an empty URL is invalid.
type NotificationChannelUpdateRequest struct {
	Name    *string `json:"name,omitempty"`
	URL     *string `json:"url,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

// NotificationChannelTestResponse reports the persisted result of an explicit
// test delivery. A failed provider delivery is still an HTTP 200 outcome.
type NotificationChannelTestResponse struct {
	Status   string `json:"status"`
	TestedAt string `json:"tested_at"`
	Error    string `json:"error,omitempty"`
}

// NotificationChannelRevealResponse returns the selected Channel URL only
// after a fresh, one-time passkey assertion.
type NotificationChannelRevealResponse struct {
	URL string `json:"url"`
}

// ── Monitoring ──────────────────────────────────────────────────────────────

// Monitor is a Node Monitor or a User Monitor. User Monitors return null for
// the Node-only evaluation_window_seconds, node_scope and node_ids.
type Monitor struct {
	ID                      string         `json:"id"`
	Name                    string         `json:"name"`
	Kind                    string         `json:"kind"`
	Enabled                 bool           `json:"enabled"`
	Severity                string         `json:"severity"`
	NotificationLanguage    string         `json:"notification_language"`
	EvaluationWindowSeconds *int           `json:"evaluation_window_seconds"`
	NodeScope               *string        `json:"node_scope"`
	NodeIDs                 *[]string      `json:"node_ids"`
	ChannelIDs              []string       `json:"channel_ids"`
	Config                  map[string]any `json:"config"`
	Created                 string         `json:"created"`
	Updated                 string         `json:"updated"`
}

type OfflineMonitorConfig struct{}

type HighTrafficMonitorConfig struct {
	ThresholdBytesPerSecond int64 `json:"threshold_bytes_per_second"`
}

// LowAllowanceMonitorConfig fires when the remaining amount is below
// threshold_percent (1-99) of the window's allowance, top-ups included.
type LowAllowanceMonitorConfig struct {
	ThresholdPercent int64 `json:"threshold_percent"`
}

// ExpiringSubscriptionMonitorConfig fires when a User Subscription with no
// queued successor ends within threshold_days (1-90).
type ExpiringSubscriptionMonitorConfig struct {
	ThresholdDays int64 `json:"threshold_days"`
}

// MonitorCreateRequest requires evaluation_window_seconds and node_scope for
// Node Monitors and rejects them for User Monitors.
type MonitorCreateRequest struct {
	Name                    string         `json:"name"`
	Kind                    string         `json:"kind"`
	Enabled                 *bool          `json:"enabled,omitempty"`
	Severity                string         `json:"severity"`
	NotificationLanguage    string         `json:"notification_language"`
	EvaluationWindowSeconds *int           `json:"evaluation_window_seconds,omitempty"`
	NodeScope               *string        `json:"node_scope,omitempty"`
	NodeIDs                 []string       `json:"node_ids,omitempty"`
	ChannelIDs              []string       `json:"channel_ids"`
	Config                  map[string]any `json:"config"`
}

type MonitorUpdateRequest struct {
	Name                    *string         `json:"name,omitempty"`
	Kind                    *string         `json:"kind,omitempty"`
	Enabled                 *bool           `json:"enabled,omitempty"`
	Severity                *string         `json:"severity,omitempty"`
	NotificationLanguage    *string         `json:"notification_language,omitempty"`
	EvaluationWindowSeconds *int            `json:"evaluation_window_seconds,omitempty"`
	NodeScope               *string         `json:"node_scope,omitempty"`
	NodeIDs                 *[]string       `json:"node_ids,omitempty"`
	ChannelIDs              *[]string       `json:"channel_ids,omitempty"`
	Config                  *map[string]any `json:"config,omitempty"`
}

type AlertDeliverySummary struct {
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
}

// AlertUser is the User an Alert is about. Email is the snapshot taken when
// the Alert fired. A deleted User has an empty id and deleted=true.
type AlertUser struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Deleted bool   `json:"deleted"`
}

// Alert is about exactly one Node or one User, so exactly one of node and
// user is present.
type Alert struct {
	ID                      string               `json:"id"`
	MonitorID               string               `json:"monitor_id"`
	Node                    *NodeRef             `json:"node,omitempty"`
	User                    *AlertUser           `json:"user,omitempty"`
	Status                  string               `json:"status"`
	Severity                string               `json:"severity"`
	MonitorName             string               `json:"monitor_name"`
	MonitorKind             string               `json:"monitor_kind"`
	MonitorConfig           map[string]any       `json:"monitor_config"`
	EvaluationWindowSeconds *int                 `json:"evaluation_window_seconds"`
	FiringValue             map[string]any       `json:"firing_value,omitempty"`
	RecoveryValue           map[string]any       `json:"recovery_value,omitempty"`
	StartedAt               string               `json:"started_at"`
	EndedAt                 string               `json:"ended_at,omitempty"`
	LastEvaluatedAt         string               `json:"last_evaluated_at"`
	ResolutionReason        string               `json:"resolution_reason,omitempty"`
	DurationSeconds         int64                `json:"duration_seconds"`
	DeliveryChannelCount    int                  `json:"delivery_channel_count"`
	Deliveries              AlertDeliverySummary `json:"deliveries"`
}

type AlertListResponse struct {
	Items   []Alert `json:"items"`
	Total   int64   `json:"total"`
	Page    int     `json:"page"`
	PerPage int     `json:"per_page"`
}

type AlertSummaryResponse struct {
	Total    int64   `json:"total"`
	Warning  int64   `json:"warning"`
	Critical int64   `json:"critical"`
	Items    []Alert `json:"items"`
}

// ── User ──────────────────────────────────────────────────────────────────────

// UserProfile is the part of a User shared by every user response.
type UserProfile struct {
	ID                   string             `json:"id"`
	Email                string             `json:"email"`
	Role                 string             `json:"role"` // "admin" | "user"
	AuthString           string             `json:"auth_string"`
	SubscriptionRequired bool               `json:"subscription_required"`
	Status               string             `json:"status"` // "active" | "disabled"
	Created              string             `json:"created"`
	LastConnectedAt      string             `json:"last_connected_at"`
	RecentConnections    []RecentConnection `json:"recent_connections"`
}

// PanelUser is the public representation returned by user endpoints, with
// lifetime User Traffic totals.
type PanelUser struct {
	UserProfile
	UsedTx int64 `json:"used_tx"`
	UsedRx int64 `json:"used_rx"`
}

// UserDetail is returned by GET /users/{id}. OnlineDevices is the sum of the
// latest known counts across the enabled nodes visible to the user.
// LastLoginAt is empty and LastLoginIP is null before the first panel sign-in.
type UserDetail struct {
	PanelUser
	Remark         string    `json:"remark"`
	OnlineDevices  *int64    `json:"online_devices"`
	LastLoginAt    string    `json:"last_login_at"`
	LastLoginIP    *LoginIP  `json:"last_login_ip"`
	RecentLoginIPs []LoginIP `json:"recent_login_ips"`
}

// LoginIP is a client IP a User signed in to the panel from.
type LoginIP struct {
	IP     string  `json:"ip"`
	IPMeta *IPMeta `json:"ip_meta,omitempty"`
}

// RecentConnection is one recent successful Hysteria auth source for a user.
type RecentConnection struct {
	IP         string  `json:"ip"`
	LastSeenAt string  `json:"last_seen_at"`
	IPMeta     *IPMeta `json:"ip_meta,omitempty"`
}

// UserListItem is one row of GET /users. CurrentSubscription is null when the
// User has no grant covering now, including legacy exempt Users. UsedTx and
// UsedRx are lifetime totals, set only for legacy exempt Users; metered Users
// show current window usage through CurrentSubscription instead.
type UserListItem struct {
	UserProfile
	CurrentSubscription *UserSubscription `json:"current_subscription"`
	UsedTx              *int64            `json:"used_tx"`
	UsedRx              *int64            `json:"used_rx"`
}

// UserListResponse is the paginated response for GET /users.
type UserListResponse struct {
	Items   []UserListItem `json:"items"`
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
}

// UserStatsResponse is the aggregate user count for GET /users/stats.
type UserStatsResponse struct {
	Total  int64 `json:"total"`
	Active int64 `json:"active"`
}

// UserCreateRequest is the body for POST /users. Only email is required; an
// admin can quick-create by email alone. Password and the Current Auth String are
// system-generated when omitted, and the account is always created verified.
type UserCreateRequest struct {
	Email      string  `json:"email"`
	Password   *string `json:"password,omitempty"`
	AuthString *string `json:"auth_string,omitempty"`
	Role       *string `json:"role,omitempty"`
	Status     *string `json:"status,omitempty"`
}

// UserUpdateRequest is the body for PATCH /users/{id}.
type UserUpdateRequest struct {
	Email      *string `json:"email,omitempty"`
	Password   *string `json:"password,omitempty"`
	AuthString *string `json:"auth_string,omitempty"`
	Role       *string `json:"role,omitempty"`
	Status     *string `json:"status,omitempty"`
	Remark     *string `json:"remark,omitempty"`
}

type ManagementSubscriptionType struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	AllowanceBytes int64  `json:"allowance_bytes"`
	ResetDays      int    `json:"reset_days"`
}

type SubscriptionType struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	AllowanceBytes int64  `json:"allowance_bytes"`
	ResetDays      int    `json:"reset_days"`
	Hidden         bool   `json:"hidden"`
	Assigned       bool   `json:"assigned"`
}

type SubscriptionTypeCreateRequest struct {
	Name           string `json:"name"`
	AllowanceBytes int64  `json:"allowance_bytes"`
	ResetDays      int    `json:"reset_days"`
}

type SubscriptionTypeUpdateRequest struct {
	Name           *string `json:"name,omitempty"`
	AllowanceBytes *int64  `json:"allowance_bytes,omitempty"`
	ResetDays      *int    `json:"reset_days,omitempty"`
	Hidden         *bool   `json:"hidden,omitempty"`
}

type SubscriptionGrantRequest struct {
	SubscriptionType string `json:"subscription_type"`
}

type SubscriptionTopUpRequest struct {
	AllowanceBytes int64 `json:"allowance_bytes"`
}

// SubscriptionRescheduleRequest moves the current subscription to StartsAt,
// a UTC datetime that is not in the future.
type SubscriptionRescheduleRequest struct {
	StartsAt string `json:"starts_at"`
}

// UserSubscription is one grant. The used_* fields cover the current
// Allowance Window and are zero unless the grant is current; grant_* fields
// cover every window of the grant.
type UserSubscription struct {
	ID               string `json:"id"`
	SubscriptionType string `json:"subscription_type"`
	TypeName         string `json:"type_name"`
	Status           string `json:"status"`
	StartsAt         string `json:"starts_at"`
	EndsAt           string `json:"ends_at"`
	TerminatedAt     string `json:"terminated_at"`
	WindowEndsAt     string `json:"window_ends_at"`
	AllowanceBytes   int64  `json:"allowance_bytes"`
	UsedBytes        int64  `json:"used_bytes"`
	UsedTxBytes      int64  `json:"used_tx_bytes"`
	UsedRxBytes      int64  `json:"used_rx_bytes"`
	RemainingBytes   int64  `json:"remaining_bytes"`
	OverAllowance    bool   `json:"over_allowance"`
	GrantTxBytes     int64  `json:"grant_tx_bytes"`
	GrantRxBytes     int64  `json:"grant_rx_bytes"`
}

// ── Registration ───────────────────────────────────────────────────────────────

// RegisterRequest is the body for the public POST /register endpoint.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code,omitempty"`
}

// RegisterResponse covers both registration outcomes: a code-backed signup is
// auto-logged-in (token + record), while the open no-code path returns only
// requires_verification=true and sends a verification email.
type RegisterResponse struct {
	Token                string     `json:"token,omitempty"`
	Record               *PanelUser `json:"record,omitempty"`
	RequiresVerification bool       `json:"requires_verification"`
	VerificationSent     bool       `json:"verification_sent,omitempty"`
}

// ── Invitations ────────────────────────────────────────────────────────────────

// Invitation is the admin-facing representation of an invite code.
type Invitation struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Email         string `json:"email"`
	MaxUses       int    `json:"max_uses"` // 0 = unlimited
	UsedCount     int    `json:"used_count"`
	ExpiresAt     string `json:"expires_at"`
	Revoked       bool   `json:"revoked"`
	Note          string `json:"note"`
	LastUsedAt    string `json:"last_used_at"`
	Created       string `json:"created"`
	Valid         bool   `json:"valid"`
	InvalidReason string `json:"invalid_reason,omitempty"` // "revoked" | "expired" | "exhausted"
	Link          string `json:"link"`
	EmailSent     *bool  `json:"email_sent,omitempty"` // set only on create when send was attempted
}

// InvitationCreateRequest is the body for POST /invitations.
type InvitationCreateRequest struct {
	Email          *string `json:"email,omitempty"`
	MaxUses        *int    `json:"max_uses,omitempty"`
	ExpiresInHours *int    `json:"expires_in_hours,omitempty"`
	Note           *string `json:"note,omitempty"`
	SendEmail      *bool   `json:"send_email,omitempty"`
}

// IgnoredConnectionIP is a globally ignored client IP for recent-connections tracking.
type IgnoredConnectionIP struct {
	ID      string `json:"id"`
	IP      string `json:"ip"`
	Created string `json:"created"`
}

// IgnoredConnectionIPCreateRequest is the body for POST /ignored-connection-ips.
type IgnoredConnectionIPCreateRequest struct {
	IP string `json:"ip"`
}

// ── App settings ───────────────────────────────────────────────────────────────

// SettingsResponse is returned by GET/PATCH /settings.
type SettingsResponse struct {
	InvitationsEnabled   bool `json:"invitations_enabled"`
	OpenRegistration     bool `json:"open_registration"`
	RequireInviteForOpen bool `json:"require_invite_for_open"`
	// ManagementAPIEnabled controls the /api/mgmt/* surface. The token hash is
	// never returned; ManagementAPITokenSet only signals whether a token exists.
	ManagementAPIEnabled  bool `json:"management_api_enabled"`
	ManagementAPITokenSet bool `json:"management_api_token_set"`
	// ManagementAPIToken carries the plaintext token exactly once, only when a
	// token was just generated or rotated in this response. It is never
	// populated by a plain GET.
	ManagementAPIToken        string `json:"management_api_token,omitempty"`
	EmailSendoutRatePerMinute int    `json:"email_sendout_rate_per_minute"`
	// OIDCEnabled switches the /api/oidc/* provider (ADR-0010).
	OIDCEnabled bool `json:"oidc_enabled"`
	// OIDCIssuer is the issuer Connected Apps configure. It is empty when
	// PANEL_BACKEND_URL_BASE cannot serve as an issuer.
	OIDCIssuer string `json:"oidc_issuer"`
	// OIDCUnavailableReason says why the provider cannot be enabled, or is
	// empty when it can: backend_url_missing, backend_url_insecure or
	// frontend_url_missing.
	OIDCUnavailableReason string `json:"oidc_unavailable_reason"`
	// PocketBaseAdminURL is PANEL_POCKETBASE_ADMIN_URL, or empty when the
	// dashboard is served at /_/ on the panel API origin.
	PocketBaseAdminURL string `json:"pocketbase_admin_url"`
}

// SettingsUpdateRequest is the body for PATCH /settings (all fields optional).
// The Management API token is always server-generated; use the dedicated
// rotate endpoint to replace it.
type SettingsUpdateRequest struct {
	InvitationsEnabled        *bool `json:"invitations_enabled,omitempty"`
	OpenRegistration          *bool `json:"open_registration,omitempty"`
	RequireInviteForOpen      *bool `json:"require_invite_for_open,omitempty"`
	ManagementAPIEnabled      *bool `json:"management_api_enabled,omitempty"`
	EmailSendoutRatePerMinute *int  `json:"email_sendout_rate_per_minute,omitempty"`
	OIDCEnabled               *bool `json:"oidc_enabled,omitempty"`
}

// ManagementAPITokenResponse is returned by POST /management-api/rotate.
// The plaintext token is shown exactly once.
type ManagementAPITokenResponse struct {
	ManagementAPIToken string `json:"management_api_token"`
}

// ── Passkeys ─────────────────────────────────────────────────────────────────

// Passkey is the public representation of a registered passkey credential.
type Passkey struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Transports     []string `json:"transports"`
	SignCount      int64    `json:"sign_count"`
	BackupEligible bool     `json:"backup_eligible"`
	BackupState    bool     `json:"backup_state"`
	CloneWarning   bool     `json:"clone_warning"`
	Created        string   `json:"created"`
	Updated        string   `json:"updated"`
	LastUsedAt     string   `json:"last_used_at"`
}

// OAuthLink is an OAuth2 identity linked to a User for social sign-in.
type OAuthLink struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	Created  string `json:"created"`
}

// PasskeyOptionsResponse returns a server-side challenge id and WebAuthn options.
type PasskeyOptionsResponse struct {
	ChallengeID string         `json:"challenge_id"`
	Options     map[string]any `json:"options"`
}

// PasskeyFinishRequest is used by passkey login and registration finish endpoints.
type PasskeyFinishRequest struct {
	ChallengeID string         `json:"challenge_id"`
	Credential  map[string]any `json:"credential"`
	Name        *string        `json:"name,omitempty"`
}

// PasskeyConfirmationRequired is the 401 body PocketBase's
// auth-with-password returns for a correct password when the User has
// Passkeys. It keeps PocketBase's error shape and adds the challenge for
// POST /passkeys/confirmation/finish.
type PasskeyConfirmationRequired struct {
	Status              int                    `json:"status"`
	Message             string                 `json:"message"`
	Data                map[string]any         `json:"data"`
	PasskeyConfirmation PasskeyOptionsResponse `json:"passkey_confirmation"`
}

// PasswordChangeRequest sets a new panel password for the signed-in User.
type PasswordChangeRequest struct {
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

// PanelAuthResponse is the PocketBase-compatible auth response returned by
// passkey login and password change.
type PanelAuthResponse struct {
	Token  string    `json:"token"`
	Record PanelUser `json:"record"`
}

// ── Traffic ───────────────────────────────────────────────────────────────────

// PanelTrafficResponse is returned by GET /traffic.
type PanelTrafficResponse struct {
	From  string    `json:"from"`
	To    string    `json:"to"`
	Total ByteCount `json:"total"`
}

// PanelNodeTrafficResponse is returned by GET /nodes/traffic/summary.
type PanelNodeTrafficResponse struct {
	From   string        `json:"from"`
	To     string        `json:"to"`
	Total  ByteCount     `json:"total"`
	ByNode []NodeTraffic `json:"by_node"`
}

// PanelUserTrafficResponse is returned by GET /users/traffic/summary. ByUser
// holds only the highest-ranked Users, so it may not add up to all Traffic.
type PanelUserTrafficResponse struct {
	From   string        `json:"from"`
	To     string        `json:"to"`
	ByUser []UserTraffic `json:"by_user"`
}

// TrafficSummaryResponse is returned by GET /users/{id}/traffic/summary.
type TrafficSummaryResponse struct {
	Total  ByteCount     `json:"total"`
	ByNode []NodeTraffic `json:"by_node"`
}

// ByteCount represents tx/rx byte totals.
type ByteCount struct {
	Tx int64 `json:"tx"`
	Rx int64 `json:"rx"`
}

// NodeRef is a lightweight node identity used inside aggregation responses.
type NodeRef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
}

// UserRef is a lightweight user identity used inside aggregation responses.
type UserRef struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// NodeTraffic is a per-node traffic breakdown inside summary responses.
type NodeTraffic struct {
	Node NodeRef `json:"node"`
	Tx   int64   `json:"tx"`
	Rx   int64   `json:"rx"`
}

// UserTraffic is a per-user traffic breakdown inside summary responses.
type UserTraffic struct {
	User UserRef `json:"user"`
	Tx   int64   `json:"tx"`
	Rx   int64   `json:"rx"`
}

// NodeTrafficSummaryResponse is returned by GET /nodes/{id}/traffic/summary.
type NodeTrafficSummaryResponse struct {
	Total  ByteCount     `json:"total"`
	ByUser []UserTraffic `json:"by_user"`
}

// UserCurrentSpeedResponse is returned by GET /users/{id}/current-speed.
// Values are bytes per second over the most recent Collector interval.
type UserCurrentSpeedResponse struct {
	Total  ByteCount     `json:"total"`
	ByNode []NodeTraffic `json:"by_node"`
}

// NodeCurrentSpeedResponse is returned by GET /nodes/{id}/current-speed.
// Values are bytes per second over the most recent Collector interval.
type NodeCurrentSpeedResponse struct {
	Total    ByteCount     `json:"total"`
	TopUsers []UserTraffic `json:"top_users"`
}

// TrafficSeriesResponse is returned by GET /users/{id}/traffic/series.
type TrafficSeriesResponse struct {
	Granularity string        `json:"granularity"` // "hourly" | "daily"
	Points      []BucketPoint `json:"points"`
}

// BucketPoint is one time-bucketed data point in a series.
type BucketPoint struct {
	Bucket string `json:"bucket"`
	Tx     int64  `json:"tx"`
	Rx     int64  `json:"rx"`
}

// ── Database management ──────────────────────────────────────────────────────

// DatabaseStatsResponse is returned by GET /database/stats.
type DatabaseStatsResponse struct {
	Cutoff        string                      `json:"cutoff"`
	RetentionDays int                         `json:"retention_days"`
	Storage       DatabaseStorageStats        `json:"storage"`
	TrafficTables []DatabaseTrafficTableStats `json:"traffic_tables"`
}

// DatabaseStorageStats contains the on-disk database file footprint.
type DatabaseStorageStats struct {
	TotalBytes int64                 `json:"total_bytes"`
	Files      []DatabaseStorageFile `json:"files"`
}

// DatabaseStorageFile is one database-related file in pb_data.
type DatabaseStorageFile struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// DatabaseTrafficTableStats contains row counts for one traffic table.
// PrunableRows is always 0 for traffic_daily because daily rows are never pruned.
type DatabaseTrafficTableStats struct {
	Table        string `json:"table"`
	Points       int64  `json:"points"`
	PrunableRows int64  `json:"prunable_rows"`
}

// DatabasePruneResponse is returned by POST /database/prune.
type DatabasePruneResponse struct {
	Cutoff        string                       `json:"cutoff"`
	RetentionDays int                          `json:"retention_days"`
	Deleted       []DatabaseTrafficPruneResult `json:"deleted"`
}

// DatabaseTrafficPruneResult contains deleted row counts for one traffic table.
type DatabaseTrafficPruneResult struct {
	Table       string `json:"table"`
	DeletedRows int64  `json:"deleted_rows"`
}

// ── Live ──────────────────────────────────────────────────────────────────────

// LiveResponse is returned by GET /users/{id}/live.
type LiveResponse struct {
	ActiveStreams int              `json:"active_streams"`
	ByNode        []LiveNodeResult `json:"by_node"`
	TopDomains    []TopDomain      `json:"top_domains"`
	ByConnection  []ConnSummary    `json:"by_connection"`
}

// LiveNodeResult is the per-node breakdown inside the live response.
type LiveNodeResult struct {
	Node    NodeRef      `json:"node"`
	Streams []LiveStream `json:"streams"`
	Error   string       `json:"error,omitempty"`
}

// NodeLiveResponse is returned by GET /nodes/{id}/live. Unlike the user live
// response it covers a single node and every user on it (no auth filter).
type NodeLiveResponse struct {
	ActiveStreams int                  `json:"active_streams"`
	ByUser        []NodeLiveUserResult `json:"by_user"`
	TopDomains    []TopDomain          `json:"top_domains"`
	ByConnection  []ConnSummary        `json:"by_connection"`
	Error         string               `json:"error,omitempty"`
}

// NodeLiveUserResult groups a node's live streams under one panel user. Streams
// whose auth string matches no panel user are grouped under an "unknown" entry.
type NodeLiveUserResult struct {
	User    UserRef      `json:"user"`
	Streams []LiveStream `json:"streams"`
}

// LiveStream is one active stream shown in live diagnostics.
type LiveStream struct {
	Connection    int64  `json:"connection"`
	Stream        int64  `json:"stream"`
	State         string `json:"state"`
	ReqAddr       string `json:"req_addr"`
	HookedReqAddr string `json:"hooked_req_addr"`
	Tx            int64  `json:"tx"`
	Rx            int64  `json:"rx"`
	InitialAt     string `json:"initial_at"`
	LastActiveAt  string `json:"last_active_at"`
	LifetimeSec   int64  `json:"lifetime_sec"`
	IdleSec       int64  `json:"idle_sec"`
}

// TopDomain is a domain aggregation entry in the live response.
type TopDomain struct {
	Domain  string  `json:"domain"`
	Streams int     `json:"streams"`
	Tx      int64   `json:"tx"`
	Rx      int64   `json:"rx"`
	IPMeta  *IPMeta `json:"ip_meta,omitempty"`
}

// IPMeta is MMDB-derived metadata for IP literal domain rows.
type IPMeta struct {
	IP          string `json:"ip"`
	ASN         string `json:"asn,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
	CountryName string `json:"country_name,omitempty"`
	IPInfoURL   string `json:"ipinfo_url,omitempty"`
}

// ConnSummary is a per-connection (device) summary in the live response.
type ConnSummary struct {
	Connection  int64  `json:"connection"`
	StreamCount int    `json:"stream_count"`
	Tx          int64  `json:"tx"`
	Rx          int64  `json:"rx"`
	TopDomain   string `json:"top_domain"`
}

// ── Config ────────────────────────────────────────────────────────────────────

// PanelConfigResponse is returned by GET /api/panel/config (no auth).
type PanelConfigResponse struct {
	APIURL          string `json:"api_url"`
	FrontendURL     string `json:"frontend_url"`
	PasskeysEnabled bool   `json:"passkeys_enabled"`
	Version         string `json:"version"`
	// AppName mirrors PocketBase Settings → Application Name. It is read live
	// so a rename in /_/ reaches the panel without a restart.
	AppName string `json:"app_name"`
	// Registration flags are read live from app_settings (runtime-mutable) so
	// the login/register pages can render the right entry points.
	RegistrationOpen          bool `json:"registration_open"`
	RegistrationRequireInvite bool `json:"registration_require_invite"`
	InvitationsEnabled        bool `json:"invitations_enabled"`
}

// ── Management API ────────────────────────────────────────────────────────────

// ManagementUserCreateRequest is the body for POST /api/mgmt/users.
type ManagementUserCreateRequest struct {
	Email string `json:"email"`
}

// ManagementUserCreateResponse confirms a user was created without echoing
// any credential. The integrator relies on the reset-password flow for access.
type ManagementUserCreateResponse struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

// ── Shared ────────────────────────────────────────────────────────────────────

// DeleteResponse is returned by DELETE endpoints.
type DeleteResponse struct {
	Deleted bool `json:"deleted"`
}

// ErrorResponse is a generic error envelope.
type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// ── Email Sendouts ────────────────────────────────────────────────────────────

// EmailSendoutContextResponse is what the composer needs before a Sendout is
// written: the template frame's inputs, SMTP availability and audience size.
type EmailSendoutContextResponse struct {
	AppName                string `json:"app_name"`
	FrontendURL            string `json:"frontend_url"`
	SMTPEnabled            bool   `json:"smtp_enabled"`
	EligibleRecipientCount int64  `json:"eligible_recipient_count"`
	RatePerMinute          int    `json:"rate_per_minute"`
}

// EmailSendoutRecipientCandidate is one active and Verified User offered by
// the single-recipient picker.
type EmailSendoutRecipientCandidate struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// EmailSendoutCreateRequest carries the browser-composed email. HTML and Text
// are sent unchanged; Content is the editor JSON kept for the record.
type EmailSendoutCreateRequest struct {
	Subject  string         `json:"subject"`
	Language string         `json:"language"`
	Audience string         `json:"audience"`
	UserID   string         `json:"user_id,omitempty"`
	HTML     string         `json:"html"`
	Text     string         `json:"text"`
	Content  map[string]any `json:"content"`
}

// EmailSendoutCounts groups Sendout Recipients by status; Pending includes the
// row being sent right now.
type EmailSendoutCounts struct {
	Total     int64 `json:"total"`
	Pending   int64 `json:"pending"`
	Sent      int64 `json:"sent"`
	Failed    int64 `json:"failed"`
	Skipped   int64 `json:"skipped"`
	Cancelled int64 `json:"cancelled"`
}

// EmailSendout is a Sendout without its content. Status is derived from the
// recipients: cancelled, sending, or completed.
type EmailSendout struct {
	ID             string             `json:"id"`
	Subject        string             `json:"subject"`
	Language       string             `json:"language"`
	Audience       string             `json:"audience"`
	Status         string             `json:"status"`
	Counts         EmailSendoutCounts `json:"counts"`
	CreatedByEmail string             `json:"created_by_email"`
	Created        string             `json:"created"`
	CancelledAt    *string            `json:"cancelled_at,omitempty"`
	Source         string             `json:"source"`
	AutomaticKind  *string            `json:"automatic_kind,omitempty"`
}

// EmailSendoutDetail adds the stored content to a Sendout.
type EmailSendoutDetail struct {
	EmailSendout
	HTML string `json:"html"`
	Text string `json:"text"`
}

// EmailSendoutRecipient is one Sendout Recipient. Email is the address of the
// latest delivery attempt (or of creation, if none yet). UserID is empty once
// the User is deleted.
type EmailSendoutRecipient struct {
	ID            string  `json:"id"`
	UserID        string  `json:"user_id"`
	Email         string  `json:"email"`
	Status        string  `json:"status"`
	Reason        *string `json:"reason,omitempty"`
	Attempts      int     `json:"attempts"`
	QueuedAt      string  `json:"queued_at"`
	LastAttemptAt *string `json:"last_attempt_at,omitempty"`
	SentAt        *string `json:"sent_at,omitempty"`
}

// EmailSendoutResendRequest selects failed recipients to requeue; an empty
// list means every failed recipient of the Sendout.
type EmailSendoutResendRequest struct {
	RecipientIDs []string `json:"recipient_ids,omitempty"`
}

type EmailSendoutResendResponse struct {
	Requeued int64 `json:"requeued"`
}

// ── OIDC Connected Apps ──────────────────────────────────────────────────────

// OIDCClient is a Connected App as admins see it. The client secret and its
// hash are never returned; only create and rotate responses carry the
// plaintext secret, once.
type OIDCClient struct {
	ID             string   `json:"id"`
	ClientID       string   `json:"client_id"`
	Name           string   `json:"name"`
	RedirectURIs   []string `json:"redirect_uris"`
	AllowedScopes  []string `json:"allowed_scopes"`
	RefreshEnabled bool     `json:"refresh_enabled"`
	SkipConsent    bool     `json:"skip_consent"`
	Enabled        bool     `json:"enabled"`
	LastUsedAt     *string  `json:"last_used_at,omitempty"`
	Created        string   `json:"created"`
	Updated        string   `json:"updated"`
}

// OIDCClientCreateRequest registers a Connected App. allowed_scopes defaults
// to openid and email, and enabled defaults to true.
type OIDCClientCreateRequest struct {
	Name           string   `json:"name"`
	RedirectURIs   []string `json:"redirect_uris"`
	AllowedScopes  []string `json:"allowed_scopes,omitempty"`
	RefreshEnabled *bool    `json:"refresh_enabled,omitempty"`
	SkipConsent    *bool    `json:"skip_consent,omitempty"`
	Enabled        *bool    `json:"enabled,omitempty"`
}

// OIDCClientUpdateRequest changes a Connected App. Omitted fields stay.
type OIDCClientUpdateRequest struct {
	Name           *string   `json:"name,omitempty"`
	RedirectURIs   *[]string `json:"redirect_uris,omitempty"`
	AllowedScopes  *[]string `json:"allowed_scopes,omitempty"`
	RefreshEnabled *bool     `json:"refresh_enabled,omitempty"`
	SkipConsent    *bool     `json:"skip_consent,omitempty"`
	Enabled        *bool     `json:"enabled,omitempty"`
}

// OIDCClientSecretResponse is returned on create and on secret rotation, the
// only places the plaintext client secret appears.
type OIDCClientSecretResponse struct {
	Client       OIDCClient `json:"client"`
	ClientSecret string     `json:"client_secret"`
}

// OIDCAuthorizationRequest describes a pending Connected App sign-in to the
// consent page.
type OIDCAuthorizationRequest struct {
	ClientName               string   `json:"client_name"`
	RedirectOrigin           string   `json:"redirect_origin"`
	Scopes                   []string `json:"scopes"`
	ConsentRequired          bool     `json:"consent_required"`
	ReauthenticationRequired bool     `json:"reauthentication_required"`
	PromptNone               bool     `json:"prompt_none"`
	ExpiresAt                string   `json:"expires_at"`
}

// OIDCAuthorizationDecision is where the browser goes after a decision.
type OIDCAuthorizationDecision struct {
	RedirectTo string `json:"redirect_to"`
}

// OIDCGrant is a Connected App a User has authorized. last_used_at is absent
// until the app first receives tokens.
type OIDCGrant struct {
	ID         string   `json:"id"`
	ClientName string   `json:"client_name"`
	Scopes     []string `json:"scopes"`
	Created    string   `json:"created"`
	LastUsedAt *string  `json:"last_used_at,omitempty"`
}

// ── Resource Links ────────────────────────────────────────────────────────────

// ResourceLink is the link a User sees. It never carries the target URL.
type ResourceLink struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	FaviconVersion string `json:"favicon_version"` // "" = no stored icon
}

// ManagedResourceLink is the admin view of a link, including fetch results and
// visit stats.
type ManagedResourceLink struct {
	ResourceLink
	URL           string `json:"url"`
	ManualTitle   string `json:"manual_title"`
	FetchedTitle  string `json:"fetched_title"`
	VisitCount    int64  `json:"visit_count"`
	LastVisitedAt string `json:"last_visited_at"` // "" = never
	Created       string `json:"created"`
}

// ResourceLinkCreateRequest is the body for POST /resource-links.
type ResourceLinkCreateRequest struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// ResourceLinkUpdateRequest is the body for PATCH /resource-links/{id}. An
// empty title clears the manual title.
type ResourceLinkUpdateRequest struct {
	URL   *string `json:"url,omitempty"`
	Title *string `json:"title,omitempty"`
}

// ResourceLinkOrderRequest is the body for PUT /resource-links/order.
type ResourceLinkOrderRequest struct {
	IDs []string `json:"ids"`
}

// ResourceLinkVisitResponse is the target a public visit resolves to.
type ResourceLinkVisitResponse struct {
	URL string `json:"url"`
}

// AutomaticEmailsResponse lists every Automatic Email Kind with the inputs the
// template editor needs for its preview frame.
type AutomaticEmailsResponse struct {
	SMTPEnabled bool                        `json:"smtp_enabled"`
	AppName     string                      `json:"app_name"`
	FrontendURL string                      `json:"frontend_url"`
	Kinds       []AutomaticEmailKindSummary `json:"kinds"`
}

// AutomaticEmailKindSummary is one Kind's switch and template state.
// ThresholdPercent is only present for low_allowance.
type AutomaticEmailKindSummary struct {
	Kind             string `json:"kind"`
	Enabled          bool   `json:"enabled"`
	ThresholdPercent *int   `json:"threshold_percent,omitempty"`
	Subject          string `json:"subject"`
	HasTemplate      bool   `json:"has_template"`
	Updated          string `json:"updated"`
}

// AutomaticEmailKindDetail adds the stored template body to a Kind.
type AutomaticEmailKindDetail struct {
	AutomaticEmailKindSummary
	HTML    string         `json:"html"`
	Text    string         `json:"text"`
	Content map[string]any `json:"content"`
}

type AutomaticEmailTemplateRequest struct {
	Subject string         `json:"subject"`
	HTML    string         `json:"html"`
	Text    string         `json:"text"`
	Content map[string]any `json:"content"`
}

type AutomaticEmailKindUpdateRequest struct {
	Enabled          *bool `json:"enabled,omitempty"`
	ThresholdPercent *int  `json:"threshold_percent,omitempty"`
}

// DailyTrafficReportResponse is the report's settings. Language and TimeZone
// are null until an admin first saves them. Recipients lists every eligible
// admin plus chosen recipients who are no longer eligible.
type DailyTrafficReportResponse struct {
	SMTPEnabled    bool                          `json:"smtp_enabled"`
	Enabled        bool                          `json:"enabled"`
	Language       *string                       `json:"language"`
	SendHour       int                           `json:"send_hour"`
	TimeZone       *string                       `json:"time_zone"`
	NextSendAt     *string                       `json:"next_send_at"`
	AutoDisabledAt *string                       `json:"auto_disabled_at"`
	Recipients     []DailyTrafficReportRecipient `json:"recipients"`
}

// DailyTrafficReportRecipient is an admin who is or can be a recipient.
type DailyTrafficReportRecipient struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Eligible bool   `json:"eligible"`
	Selected bool   `json:"selected"`
}

type DailyTrafficReportUpdateRequest struct {
	Enabled      *bool     `json:"enabled,omitempty"`
	Language     *string   `json:"language,omitempty"`
	SendHour     *int      `json:"send_hour,omitempty"`
	TimeZone     *string   `json:"time_zone,omitempty"`
	RecipientIDs *[]string `json:"recipient_ids,omitempty"`
}

type DailyTrafficReportTestRequest struct {
	Language string `json:"language"`
	TimeZone string `json:"time_zone"`
}

// AnnouncementSummary is the title-and-time view readers see in lists.
type AnnouncementSummary struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Created string `json:"created"`
}

// PinnedAnnouncementsResponse feeds the user page. HasPublished tells the
// page whether past announcements exist when nothing is pinned.
type PinnedAnnouncementsResponse struct {
	Items        []AnnouncementSummary `json:"items"`
	HasPublished bool                  `json:"has_published"`
}

// AnnouncementListResponse is one page of visible Announcements, newest first.
type AnnouncementListResponse struct {
	Items   []AnnouncementSummary `json:"items"`
	Total   int                   `json:"total"`
	Page    int                   `json:"page"`
	PerPage int                   `json:"per_page"`
}

// Announcement is the reader detail. HTML is sanitized on save.
type Announcement struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	HTML    string `json:"html"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// ManagedAnnouncement is a row of the admin list.
type ManagedAnnouncement struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pinned  bool   `json:"pinned"`
	Hidden  bool   `json:"hidden"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// ManagedAnnouncementDetail adds the editor document so the admin can keep
// editing. Content is the TipTap JSON the HTML was rendered from.
type ManagedAnnouncementDetail struct {
	ManagedAnnouncement
	HTML    string         `json:"html"`
	Content map[string]any `json:"content"`
}

// AnnouncementCreateRequest is the body for POST /announcements.
type AnnouncementCreateRequest struct {
	Title   string         `json:"title"`
	HTML    string         `json:"html"`
	Content map[string]any `json:"content"`
	Pinned  bool           `json:"pinned,omitzero"`
	Hidden  bool           `json:"hidden,omitzero"`
}

// AnnouncementUpdateRequest is the body for PATCH /announcements/{id}. HTML
// and Content must be sent together.
type AnnouncementUpdateRequest struct {
	Title   *string         `json:"title,omitempty"`
	HTML    *string         `json:"html,omitempty"`
	Content *map[string]any `json:"content,omitempty"`
	Pinned  *bool           `json:"pinned,omitempty"`
	Hidden  *bool           `json:"hidden,omitempty"`
}

// UploadedFile is a stored file. Path is relative and public, so anyone
// holding it can download the file without signing in.
type UploadedFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	MIME string `json:"mime"`
	Size int64  `json:"size"`
	Path string `json:"path"`
}

// ManagementAnnouncement is the Management API detail. Markdown is rendered
// from HTML on each read. The editor document is left out, because only the
// panel's editor can produce it.
type ManagementAnnouncement struct {
	ManagedAnnouncement
	HTML     string `json:"html"`
	Markdown string `json:"markdown"`
}

// ManagementAnnouncementListResponse is one page of every Announcement,
// hidden ones included, newest first.
type ManagementAnnouncementListResponse struct {
	Items   []ManagedAnnouncement `json:"items"`
	Total   int                   `json:"total"`
	Page    int                   `json:"page"`
	PerPage int                   `json:"per_page"`
}

// ManagementAnnouncementCreateRequest is the body for POST
// /api/mgmt/announcements. It takes exactly one of HTML and Markdown.
type ManagementAnnouncementCreateRequest struct {
	Title    string  `json:"title"`
	HTML     *string `json:"html,omitempty"`
	Markdown *string `json:"markdown,omitempty"`
	Pinned   bool    `json:"pinned,omitzero"`
	Hidden   bool    `json:"hidden,omitzero"`
}

// ManagementAnnouncementUpdateRequest is the body for PATCH
// /api/mgmt/announcements/{id}. It takes at most one of HTML and Markdown.
// ExpectedUpdated is the updated value the caller last read.
type ManagementAnnouncementUpdateRequest struct {
	Title           *string `json:"title,omitempty"`
	HTML            *string `json:"html,omitempty"`
	Markdown        *string `json:"markdown,omitempty"`
	Pinned          *bool   `json:"pinned,omitempty"`
	Hidden          *bool   `json:"hidden,omitempty"`
	ExpectedUpdated *string `json:"expected_updated,omitempty"`
}

// ManagementFile is an Uploaded File. Path is relative and public, so anyone
// holding it can download the file without signing in.
type ManagementFile struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	MIME    string `json:"mime"`
	Size    int64  `json:"size"`
	Path    string `json:"path"`
	Created string `json:"created"`
}

// ManagementFileListResponse is one page of Uploaded Files, newest first.
type ManagementFileListResponse struct {
	Items   []ManagementFile `json:"items"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	PerPage int              `json:"per_page"`
}

// ManagementFileUpdateRequest is the body for PATCH /api/mgmt/files/{id}.
type ManagementFileUpdateRequest struct {
	Name string `json:"name"`
}

// PanelSessionUser is the minimal authenticated user summary exposed by
// GET /api/panel/session.
type PanelSessionUser struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

// PanelSessionResponse describes the active panel session without revealing
// the HttpOnly JWT token.
type PanelSessionResponse struct {
	User PanelSessionUser `json:"user"`
	IAT  int64            `json:"iat"`
	EXP  int64            `json:"exp"`
}

// LogoutResponse is returned by POST /api/panel/logout.
type LogoutResponse struct {
	OK bool `json:"ok"`
}
