package api

import (
	"errors"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"hysterical-panel/internal/token"
)

const (
	passkeySessionKindPasswordConfirmation = "password_confirmation"
	// passkeyConfirmationAuthMethod marks a password sign-in that a Passkey
	// Confirmation completed, so the password gate does not ask again.
	passkeyConfirmationAuthMethod = "password+passkey"
	passkeyConfirmationMessage    = "passkey confirmation required"
)

// errPasskeyConfirmationRequired stops the auth hook chain after the challenge
// response is written. Outer hooks see an error and record no sign-in, the same
// way PocketBase handles its own MFA step.
var errPasskeyConfirmationRequired = errors.New(passkeyConfirmationMessage)

// requirePasskeyConfirmation answers a correct password with a passkey
// challenge instead of a token when the User has Passkeys for the current RP.
func (h *Handlers) requirePasskeyConfirmation(e *core.RecordAuthRequestEvent) error {
	if !h.passkeysEnabled() || e.AuthMethod != core.MFAMethodPassword {
		return nil
	}
	waUser, err := h.confirmablePasskeyUser(e.Record)
	if err != nil {
		return apis.NewBadRequestError("failed to read passkeys", err)
	}
	if len(waUser.credentials) == 0 {
		return nil
	}
	h.deleteExpiredPasskeySessions()
	assertion, session, err := h.passkeys.BeginLogin(
		waUser,
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)
	if err != nil {
		return apis.NewBadRequestError("failed to start passkey verification", err)
	}
	challengeID, err := h.createPasskeySession(
		passkeySessionKindPasswordConfirmation,
		e.Record.Id,
		passwordConfirmationScope(e.Record),
		session,
	)
	if err != nil {
		return apis.NewBadRequestError("failed to store passkey challenge", err)
	}
	// Keys mirror PasskeyConfirmationRequired.
	if err := e.JSON(http.StatusUnauthorized, map[string]any{
		"status":  http.StatusUnauthorized,
		"message": passkeyConfirmationMessage,
		"data":    map[string]any{},
		"passkey_confirmation": map[string]any{
			"challenge_id": challengeID,
			"options":      assertion.Response,
		},
	}); err != nil {
		return err
	}
	return errPasskeyConfirmationRequired
}

// passkeyConfirmationFinish completes a password sign-in. The challenge is
// single-use, so a failed assertion sends the User back to the password step.
func (h *Handlers) passkeyConfirmationFinish(e *core.RequestEvent) error {
	if err := h.requirePasskeys(); err != nil {
		return err
	}
	if !h.passkeyLimit.allow(e.RealIP(), time.Now().UTC()) {
		return apis.NewTooManyRequestsError("too many passkey login attempts", nil)
	}
	in, err := bindPasskeyFinish(e)
	if err != nil {
		return err
	}
	record, session, err := h.takePasskeySession(in.ChallengeID, passkeySessionKindPasswordConfirmation)
	if err != nil {
		return err
	}
	waUser, err := h.passwordConfirmationUser(record)
	if err != nil {
		return err
	}
	credential, err := h.passkeys.FinishLogin(waUser, *session, passkeyCredentialRequest(e.Request, in.Credential))
	if err != nil {
		return apis.NewBadRequestError("passkey authentication failed", err)
	}
	if err := h.updatePasskeyCredential(waUser.record.Id, credential); err != nil {
		return apis.NewBadRequestError("failed to update passkey", err)
	}
	return apis.RecordAuthResponse(e, waUser.record, passkeyConfirmationAuthMethod, nil)
}

// passwordConfirmationUser reloads the User behind a confirmation challenge. A
// password change or the loss of every usable Passkey ends the challenge, and
// the User signs in again.
func (h *Handlers) passwordConfirmationUser(session *core.Record) (*webAuthnUser, error) {
	user, err := h.app.FindRecordById("users", session.GetString("user"))
	if err != nil {
		return nil, invalidPasskeyChallenge(err)
	}
	if session.GetString("scope") != passwordConfirmationScope(user) {
		return nil, invalidPasskeyChallenge(nil)
	}
	waUser, err := h.confirmablePasskeyUser(user)
	if err != nil {
		return nil, apis.NewBadRequestError("failed to read passkeys", err)
	}
	if len(waUser.credentials) == 0 {
		return nil, invalidPasskeyChallenge(nil)
	}
	return waUser, nil
}

// passwordConfirmationScope binds a challenge to the User's current token key,
// which PocketBase rotates whenever the password changes.
func passwordConfirmationScope(user *core.Record) string {
	return token.Sha256Hex(user.TokenKey())
}
