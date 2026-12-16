package api

import (
	"fmt"
	"math"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/authstrings"
	"hysterical-panel/internal/token"
)

type userInput struct {
	Email      *string `json:"email"`
	Password   *string `json:"password"`
	AuthString *string `json:"auth_string"`
	Role       *string `json:"role"`
	Status     *string `json:"status"`
	Remark     *string `json:"remark"`
}

func (h *Handlers) currentAuthString(userID string) (string, error) {
	load := func() (string, time.Duration, error) {
		val, err := authstrings.CurrentValue(h.app, userID)
		if err != nil {
			return "", 0, err
		}
		return val, cacheCurrentAuthTTL, nil
	}
	if h.cache == nil {
		v, _, err := load()
		return v, err
	}
	return h.cache.currentAuth.GetOrLoad(userID, userID, load)
}

func (h *Handlers) currentAuthStrings(userIDs []string) (map[string]string, error) {
	return h.currentAuthStringsWithFetch(userIDs, func(missing []string) (map[string]string, error) {
		return authstrings.CurrentByUserIDs(h.app, missing)
	})
}

func (h *Handlers) currentAuthStringsWithFetch(
	userIDs []string,
	fetch func(missing []string) (map[string]string, error),
) (map[string]string, error) {
	out := make(map[string]string, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	var missing []string
	var startGen uint64
	if h.cache == nil {
		missing = userIDs
	} else {
		for _, id := range userIDs {
			if val, ok := h.cache.currentAuth.Get(id); ok {
				out[id] = val
			} else {
				missing = append(missing, id)
			}
		}
		if len(missing) > 0 {
			startGen = h.cache.currentAuth.Generation()
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	fetched, err := fetch(missing)
	if err != nil {
		return nil, err
	}
	for id, val := range fetched {
		out[id] = val
		if h.cache != nil {
			h.cache.currentAuth.SetIfGeneration(id, val, cacheCurrentAuthTTL, startGen)
		}
	}
	return out, nil
}

func (h *Handlers) getUser(e *core.RequestEvent) error {
	u, err := h.app.FindRecordById("users", e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("user not found", err)
	}
	authString, err := h.currentAuthString(u.Id)
	if err != nil {
		return apis.NewBadRequestError("failed to load auth string", err)
	}
	ignored := h.loadIgnoredConnectionIPSet()
	public := publicUser(u, authString, h.ipLookup, ignored)
	onlineDevices, err := h.onlineDevicesForUser(u.Id)
	if err != nil {
		return apis.NewBadRequestError("failed to load online devices", err)
	}
	if e.Auth != nil && e.Auth.GetString("role") == "admin" {
		public["remark"] = u.GetString("remark")
	}
	public["online_devices"] = onlineDevices
	lastLoginIP, recentLoginIPs := loginIPsFromRecord(u, h.ipLookup)
	public["last_login_at"] = u.GetString("last_login_at")
	public["last_login_ip"] = lastLoginIP
	public["recent_login_ips"] = recentLoginIPs
	return ok(e, public)
}

func (h *Handlers) onlineDevicesForUser(userID string) (*int64, error) {
	nodes, err := h.nodesForUser(userID)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		zero := int64(0)
		return &zero, nil
	}

	visibleNodeIDs := make(map[string]struct{}, len(nodes))
	hasObservation := false
	for _, node := range nodes {
		visibleNodeIDs[node.Id] = struct{}{}
		if !node.GetDateTime("online_devices_observed_at").IsZero() {
			hasObservation = true
		}
	}
	if !hasObservation {
		return nil, nil
	}

	counts, err := h.app.FindRecordsByFilter(
		"online_device_counts",
		"user = {:user}",
		"",
		0,
		0,
		map[string]any{"user": userID},
	)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, count := range counts {
		if _, visible := visibleNodeIDs[count.GetString("node")]; !visible {
			continue
		}
		value := int64(count.GetInt("count"))
		if value < 0 || value > math.MaxInt64-total {
			return nil, fmt.Errorf("invalid stored online device count")
		}
		total += value
	}
	return &total, nil
}

// newUserParams carries resolved field values for a new users record. Callers
// resolve their own inputs (client-supplied vs system-generated) and any
// role/status validation first; this helper only builds the record with the
// shared defaults (normalized email, zeroed usage counters). The record is
// returned unsaved so callers keep their own Save error message and side effects.
type newUserParams struct {
	Email    string
	Password string
	Role     string
	Status   string
	Verified bool
}

func normalizeEmail(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func (h *Handlers) newUserRecord(p newUserParams) (*core.Record, error) {
	coll, err := h.app.FindCollectionByNameOrId("users")
	if err != nil {
		return nil, err
	}
	u := core.NewRecord(coll)
	u.SetEmail(normalizeEmail(p.Email))
	u.SetPassword(p.Password)
	u.SetVerified(p.Verified)
	u.Set("role", p.Role)
	u.Set("status", p.Status)
	u.Set("subscription_required", true)
	u.Set("used_tx", 0)
	u.Set("used_rx", 0)
	return u, nil
}

func (h *Handlers) saveNewUserWithAuthString(u *core.Record, authString string) error {
	return h.app.RunInTransaction(func(txApp core.App) error {
		if err := txApp.Save(u); err != nil {
			return err
		}
		_, err := authstrings.CreateCurrent(txApp, u.Id, authString)
		return err
	})
}

// createUser provisions a user. Only email is required: an admin can quick-create
// an account by email alone, in which case the password and auth_string are
// system-generated (the same scheme as self-registration and the management API).
// Callers may still supply an explicit password and/or auth_string. Accounts are
// always created verified, defaulting to role=user / status=active.
func (h *Handlers) createUser(e *core.RequestEvent) error {
	var in userInput
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	email := ""
	if in.Email != nil {
		email = normalizeEmail(*in.Email)
	}
	if email == "" {
		return apis.NewBadRequestError("email is required", nil)
	}
	role := strOr(in.Role, "user")
	if !validUserRole(role) {
		return apis.NewBadRequestError("role must be admin or user", nil)
	}
	status := strOr(in.Status, "active")
	if !validUserStatus(status) {
		return apis.NewBadRequestError("status must be active or disabled", nil)
	}

	password := ""
	if in.Password != nil {
		password = *in.Password
	}
	if password == "" {
		generated, err := token.Alphanumeric(24)
		if err != nil {
			return apis.NewBadRequestError("failed to provision account", err)
		}
		password = generated
	}

	authString := ""
	if in.AuthString != nil {
		authString = strings.TrimSpace(*in.AuthString)
	}
	if authString == "" {
		generated, err := h.generateUniqueAuthString()
		if err != nil {
			return apis.NewBadRequestError("failed to provision account", err)
		}
		authString = generated
	}

	u, err := h.newUserRecord(newUserParams{
		Email:    email,
		Password: password,
		Role:     role,
		Status:   status,
		Verified: true,
	})
	if err != nil {
		return err
	}
	if err := h.saveNewUserWithAuthString(u, authString); err != nil {
		return apis.NewBadRequestError("failed to create user (email or auth_string may be taken)", err)
	}
	ignored := h.loadIgnoredConnectionIPSet()
	return ok(e, publicUser(u, authString, h.ipLookup, ignored))
}

func (h *Handlers) updateUser(e *core.RequestEvent) error {
	u, err := h.app.FindRecordById("users", e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("user not found", err)
	}
	var in userInput
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	// Capture the pre-mutation status so we can detect an active -> disabled
	// transition after Save. That transition and an Auth String change both
	// trigger a best-effort /kick fan-out to drop currently-established
	// sessions; node client auth already denies the reconnect.
	wasActive := u.GetString("status") == "active"
	currentAuthString, err := authstrings.CurrentValue(h.app, u.Id)
	if err != nil {
		return apis.NewBadRequestError("failed to load auth string", err)
	}
	if in.Email != nil {
		u.SetEmail(normalizeEmail(*in.Email))
	}
	if in.Password != nil && *in.Password != "" {
		u.SetPassword(*in.Password)
	}
	var nextAuthString *string
	if in.AuthString != nil {
		trimmed := strings.TrimSpace(*in.AuthString)
		if trimmed == "" {
			return apis.NewBadRequestError("auth_string cannot be empty", nil)
		}
		if trimmed != currentAuthString {
			nextAuthString = &trimmed
		}
	}
	if in.Role != nil {
		if !validUserRole(*in.Role) {
			return apis.NewBadRequestError("role must be admin or user", nil)
		}
		u.Set("role", *in.Role)
	}
	if in.Status != nil {
		if !validUserStatus(*in.Status) {
			return apis.NewBadRequestError("status must be active or disabled", nil)
		}
		u.Set("status", *in.Status)
	}
	if in.Remark != nil {
		u.Set("remark", *in.Remark)
	}
	if err := h.app.RunInTransaction(func(txApp core.App) error {
		if err := txApp.Save(u); err != nil {
			return err
		}
		if nextAuthString != nil {
			_, err := authstrings.Rotate(txApp, u.Id, *nextAuthString)
			return err
		}
		return nil
	}); err != nil {
		return apis.NewBadRequestError("failed to update user", err)
	}
	if nextAuthString != nil {
		currentAuthString = *nextAuthString
	}
	if nextAuthString != nil || (wasActive && u.GetString("status") == "disabled") {
		h.KickAsync(u.Id)
	}
	ignored := h.loadIgnoredConnectionIPSet()
	public := publicUser(u, currentAuthString, h.ipLookup, ignored)
	onlineDevices, err := h.onlineDevicesForUser(u.Id)
	if err != nil {
		return apis.NewBadRequestError("failed to load online devices", err)
	}
	public["remark"] = u.GetString("remark")
	public["online_devices"] = onlineDevices
	return ok(e, public)
}

func (h *Handlers) deleteUser(e *core.RequestEvent) error {
	u, err := h.app.FindRecordById("users", e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("user not found", err)
	}
	if err := h.app.Delete(u); err != nil {
		return apis.NewBadRequestError("failed to delete user", err)
	}
	return ok(e, map[string]any{"deleted": true})
}

// resetUserAuthString rotates a user's Hysteria auth key. The new value is
// server-generated (the client never supplies one) and the existing usage
// counters / traffic history are preserved. The retired key stops authenticating
// but remains available for legacy Node Client ID attribution. Nodes never
// re-check established sessions, so the rotation kicks the User ID. The new key
// is not deployed to any client yet, so the kick only drops old-key sessions.
func (h *Handlers) resetUserAuthString(e *core.RequestEvent) error {
	u, err := h.app.FindRecordById("users", e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("user not found", err)
	}
	authString, err := h.generateUniqueAuthString()
	if err != nil {
		return apis.NewBadRequestError("failed to reset auth key", err)
	}
	if err := h.app.RunInTransaction(func(txApp core.App) error {
		_, err := authstrings.Rotate(txApp, u.Id, authString)
		return err
	}); err != nil {
		return apis.NewBadRequestError("failed to reset auth key", err)
	}
	h.KickAsync(u.Id)
	ignored := h.loadIgnoredConnectionIPSet()
	return ok(e, publicUser(u, authString, h.ipLookup, ignored))
}

func strOr(p *string, def string) string {
	if p != nil && *p != "" {
		return *p
	}
	return def
}

// validUserRole mirrors the users.role select values. Keep in sync with the
// migration that defines the field.
func validUserRole(s string) bool {
	return s == "admin" || s == "user"
}

// validUserStatus mirrors the users.status select values. Keep in sync with the
// migration that defines the field.
func validUserStatus(s string) bool {
	return s == "active" || s == "disabled"
}
