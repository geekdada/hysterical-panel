package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/authstrings"
	"hysterical-panel/internal/token"
)

const (
	registerRateMax    = 10
	registerRateWindow = time.Hour
)

type registerInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

// registrationDecision derives, from the runtime settings, whether self-service
// registration is allowed and whether a valid invite code is required. The
// three flags form a strict hierarchy: open_registration is the master switch,
// invitations_enabled depends on it, and require_invite_for_open depends on
// invitations_enabled. The returned codeRequired also determines
// email-verification: code-backed signups are trusted (verified), the open
// no-code path must verify their email.
func registrationDecision(s settings) (allowed, codeRequired bool) {
	return s.OpenRegistration, s.OpenRegistration && s.RequireInviteForOpen
}

// generateUniqueAuthString mints a random Hysteria auth key, retrying on the
// (astronomically unlikely) chance of a collision with credential history.
func (h *Handlers) generateUniqueAuthString() (string, error) {
	return generateUniqueAuthString(h.app)
}

func generateUniqueAuthString(app core.App) (string, error) {
	for i := 0; i < 8; i++ {
		candidate, err := token.Alphanumeric(16)
		if err != nil {
			return "", err
		}
		if !authstrings.Exists(app, candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not generate a unique auth_string")
}

// register is the public self-service signup endpoint. Access and the
// email-verification requirement are governed entirely by the runtime settings;
// the client cannot influence role, status or auth_string.
func (h *Handlers) register(e *core.RequestEvent) error {
	if !h.registerLimit.allow(e.RealIP(), time.Now().UTC()) {
		return apis.NewTooManyRequestsError("too many registration attempts", nil)
	}

	var in registerInput
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	email := normalizeEmail(in.Email)
	if email == "" || in.Password == "" {
		return apis.NewBadRequestError("email and password are required", nil)
	}

	allowed, codeRequired := registrationDecision(h.loadSettings())
	if !allowed {
		return apis.NewForbiddenError("registration is disabled", nil)
	}

	var invite *core.Record
	if codeRequired {
		code := strings.TrimSpace(in.Code)
		if code == "" {
			return apis.NewBadRequestError("an invite code is required", nil)
		}
		inv, err := h.app.FindFirstRecordByFilter(
			"invitations",
			"code = {:c}",
			map[string]any{"c": code},
		)
		if err != nil || inv == nil {
			return apis.NewBadRequestError("invalid invite code", nil)
		}
		if ok, reason := inviteValid(inv, time.Now().UTC()); !ok {
			return apis.NewBadRequestError("invite code "+reason, nil)
		}
		invite = inv
	}

	// Code-backed signups are trusted; the open no-code path must verify email.
	verified := codeRequired
	if !verified && !h.smtpEnabled() {
		return apis.NewApiError(http.StatusServiceUnavailable, "registration is unavailable: email verification is not configured", nil)
	}

	authString, err := h.generateUniqueAuthString()
	if err != nil {
		return apis.NewBadRequestError("failed to provision account", err)
	}

	u, err := h.newUserRecord(newUserParams{
		Email:    email,
		Password: in.Password,
		Role:     "user",
		Status:   "active",
		Verified: verified,
	})
	if err != nil {
		return err
	}
	if err := h.saveNewUserWithAuthString(u, authString); err != nil {
		return apis.NewBadRequestError("failed to register (email may be taken)", err)
	}

	if invite != nil {
		invite.Set("used_count", invite.GetInt("used_count")+1)
		invite.Set("last_used_at", time.Now().UTC())
		if err := h.app.Save(invite); err != nil {
			log.Printf("[register] failed to record invite usage: %v", err)
		}
	}

	if !verified {
		if err := h.sendVerificationEmail(u); err != nil {
			// Roll back so no un-verifiable orphan account lingers.
			if delErr := h.app.Delete(u); delErr != nil {
				log.Printf("[register] failed to roll back user after email error: %v", delErr)
			}
			return apis.NewApiError(http.StatusServiceUnavailable, "could not send verification email", nil)
		}
		return ok(e, RegisterResponse{RequiresVerification: true, VerificationSent: true})
	}

	authToken, err := issueSessionToken(h.app, u)
	if err != nil {
		return apis.NewBadRequestError("failed to issue auth token", err)
	}
	saveLogin(h.app, u.Id, e.RealIP())
	h.setAuthCookie(e, authToken, u)
	record := panelUser(u, authString, h.ipLookup, h.loadIgnoredConnectionIPSet())
	return ok(e, RegisterResponse{Token: authToken, Record: &record})
}
