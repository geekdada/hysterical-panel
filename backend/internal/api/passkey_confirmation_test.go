package api

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
)

const (
	confirmationTestEmail    = "confirm@example.com"
	confirmationTestPassword = "password12345" // set by newUsersTestRecord
	confirmationTestRPID     = "localhost"
	confirmationTestOrigin   = "http://localhost"
)

func TestPasswordLoginWithPasskeyCompletesAfterConfirmation(t *testing.T) {
	env := newConfirmationEnv(t, true)
	authenticator := env.enrollPasskey(t)

	challenge := env.requireConfirmation(t)
	if !reloadUser(t, env.app, env.user.Id).GetDateTime("last_login_at").IsZero() {
		t.Fatal("the password step recorded a sign-in before the Passkey Confirmation")
	}

	finish := env.finish(t, challenge.ChallengeID, authenticator.assert(t, challenge.Challenge, env.user.Id))
	responseToken(t, finish)
	if reloadUser(t, env.app, env.user.Id).GetDateTime("last_login_at").IsZero() {
		t.Fatal("the completed confirmation did not record a sign-in")
	}

	replay := env.finish(t, challenge.ChallengeID, authenticator.assert(t, challenge.Challenge, env.user.Id))
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("replayed challenge status = %d, want 400", replay.Code)
	}
}

func TestPasswordLoginSkipsConfirmationWithoutUsablePasskeys(t *testing.T) {
	t.Run("passkeys turned off for the deployment", func(t *testing.T) {
		env := newConfirmationEnv(t, true)
		env.enrollPasskey(t)
		env.h.passkeys = nil
		responseToken(t, env.passwordLogin(t))
	})

	t.Run("passkey registered for an earlier RP ID", func(t *testing.T) {
		env := newConfirmationEnv(t, true)
		env.enrollPasskey(t)
		records, err := env.h.passkeyCredentialRecordsForUser(env.user.Id)
		if err != nil || len(records) != 1 {
			t.Fatalf("passkey records = %d, err = %v", len(records), err)
		}
		records[0].Set("rp_id", "old.example.com")
		if err := env.app.Save(records[0]); err != nil {
			t.Fatalf("save passkey: %v", err)
		}
		responseToken(t, env.passwordLogin(t))
	})

	t.Run("no passkeys", func(t *testing.T) {
		env := newConfirmationEnv(t, true)
		responseToken(t, env.passwordLogin(t))
	})
}

func TestPasskeyConfirmationEndsWhenItCannotComplete(t *testing.T) {
	t.Run("failed assertion consumes the challenge", func(t *testing.T) {
		env := newConfirmationEnv(t, false)
		authenticator := env.enrollPasskey(t)
		challenge := env.requireConfirmation(t)

		stranger := newVirtualAuthenticator(t)
		failed := env.finish(t, challenge.ChallengeID, stranger.assert(t, challenge.Challenge, env.user.Id))
		if failed.Code != http.StatusBadRequest {
			t.Fatalf("foreign assertion status = %d, want 400", failed.Code)
		}
		retry := env.finish(t, challenge.ChallengeID, authenticator.assert(t, challenge.Challenge, env.user.Id))
		if retry.Code != http.StatusBadRequest {
			t.Fatalf("retry after failure status = %d, want 400", retry.Code)
		}
	})

	t.Run("password changed after the password step", func(t *testing.T) {
		env := newConfirmationEnv(t, false)
		authenticator := env.enrollPasskey(t)
		challenge := env.requireConfirmation(t)

		user := reloadUser(t, env.app, env.user.Id)
		user.SetPassword("another-password-123")
		if err := env.app.Save(user); err != nil {
			t.Fatalf("change password: %v", err)
		}
		finish := env.finish(t, challenge.ChallengeID, authenticator.assert(t, challenge.Challenge, env.user.Id))
		if finish.Code != http.StatusBadRequest {
			t.Fatalf("status after password change = %d, want 400", finish.Code)
		}
	})

	t.Run("last passkey removed after the password step", func(t *testing.T) {
		env := newConfirmationEnv(t, false)
		authenticator := env.enrollPasskey(t)
		challenge := env.requireConfirmation(t)

		records, err := env.h.passkeyCredentialRecordsForUser(env.user.Id)
		if err != nil {
			t.Fatalf("list passkeys: %v", err)
		}
		for _, record := range records {
			if err := env.app.Delete(record); err != nil {
				t.Fatalf("delete passkey: %v", err)
			}
		}
		finish := env.finish(t, challenge.ChallengeID, authenticator.assert(t, challenge.Challenge, env.user.Id))
		if finish.Code != http.StatusBadRequest {
			t.Fatalf("status after passkey removal = %d, want 400", finish.Code)
		}
	})
}

type confirmationEnv struct {
	app  core.App
	h    *Handlers
	user *core.Record
}

func newConfirmationEnv(t *testing.T, trackLogins bool) *confirmationEnv {
	t.Helper()
	app := newMigratedTestApp(t)
	passkeys, err := NewWebAuthn(confirmationTestRPID, []string{confirmationTestOrigin})
	if err != nil {
		t.Fatalf("NewWebAuthn: %v", err)
	}
	h := &Handlers{app: app, passkeys: passkeys}
	h.bindAuthGate()
	if trackLogins {
		h.bindLoginTracking()
	}
	user := newUsersTestRecord(t, app, confirmationTestEmail, "confirm-auth-string")
	return &confirmationEnv{app: app, h: h, user: user}
}

func (env *confirmationEnv) enrollPasskey(t *testing.T) *virtualAuthenticator {
	t.Helper()
	authenticator := newVirtualAuthenticator(t)
	credential := &webauthn.Credential{
		ID:              authenticator.credentialID,
		PublicKey:       authenticator.cosePublicKey(t),
		AttestationType: "none",
		Authenticator:   webauthn.Authenticator{AAGUID: make([]byte, 16)},
	}
	if _, err := env.h.storePasskeyCredential(env.user, credential, "Test passkey"); err != nil {
		t.Fatalf("store passkey: %v", err)
	}
	return authenticator
}

func (env *confirmationEnv) passwordLogin(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"identity": confirmationTestEmail, "password": confirmationTestPassword})
	return serveCollectionRequest(t, env.app, http.MethodPost, "/api/collections/users/auth-with-password", string(body), "")
}

type confirmationChallenge struct {
	ChallengeID string
	Challenge   string
}

func (env *confirmationEnv) requireConfirmation(t *testing.T) confirmationChallenge {
	t.Helper()
	rec := env.passwordLogin(t)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("password step status = %d body=%s, want 401", rec.Code, rec.Body.String())
	}
	var body struct {
		Message             string `json:"message"`
		Token               string `json:"token"`
		PasskeyConfirmation struct {
			ChallengeID string `json:"challenge_id"`
			Options     struct {
				Challenge string `json:"challenge"`
			} `json:"options"`
		} `json:"passkey_confirmation"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode password step: %v", err)
	}
	if body.Token != "" || body.Message != passkeyConfirmationMessage {
		t.Fatalf("password step body = %s", rec.Body.String())
	}
	challenge := confirmationChallenge{
		ChallengeID: body.PasskeyConfirmation.ChallengeID,
		Challenge:   body.PasskeyConfirmation.Options.Challenge,
	}
	if challenge.ChallengeID == "" || challenge.Challenge == "" {
		t.Fatalf("password step returned no challenge: %s", rec.Body.String())
	}
	return challenge
}

func (env *confirmationEnv) finish(t *testing.T, challengeID string, credential map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	r, err := apis.NewRouter(env.app)
	if err != nil {
		t.Fatalf("new router: %v", err)
	}
	r.POST("/api/panel/passkeys/confirmation/finish", env.h.passkeyConfirmationFinish)
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("build mux: %v", err)
	}
	body, _ := json.Marshal(map[string]any{"challenge_id": challengeID, "credential": credential})
	req := httptest.NewRequest(http.MethodPost, "/api/panel/passkeys/confirmation/finish", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// virtualAuthenticator signs WebAuthn assertions with an in-memory P-256 key.
type virtualAuthenticator struct {
	key          *ecdsa.PrivateKey
	credentialID []byte
}

func newVirtualAuthenticator(t *testing.T) *virtualAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		t.Fatalf("credential id: %v", err)
	}
	return &virtualAuthenticator{key: key, credentialID: id}
}

func (a *virtualAuthenticator) cosePublicKey(t *testing.T) []byte {
	t.Helper()
	raw, err := a.key.PublicKey.Bytes()
	if err != nil {
		t.Fatalf("public key bytes: %v", err)
	}
	encoded, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{
			KeyType:   int64(webauthncose.EllipticKey),
			Algorithm: int64(webauthncose.AlgES256),
		},
		Curve:  int64(webauthncose.P256),
		XCoord: raw[1:33],
		YCoord: raw[33:65],
	})
	if err != nil {
		t.Fatalf("encode COSE key: %v", err)
	}
	return encoded
}

func (a *virtualAuthenticator) assert(t *testing.T, challenge, userID string) map[string]any {
	t.Helper()
	clientData, _ := json.Marshal(map[string]string{
		"type":      "webauthn.get",
		"challenge": challenge,
		"origin":    confirmationTestOrigin,
	})
	rpIDHash := sha256.Sum256([]byte(confirmationTestRPID))
	const userPresentAndVerified = 0x01 | 0x04
	authData := append(rpIDHash[:], userPresentAndVerified)
	authData = binary.BigEndian.AppendUint32(authData, 1)
	clientDataHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(bytes.Clone(authData), clientDataHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	return map[string]any{
		"id":    b64(a.credentialID),
		"rawId": b64(a.credentialID),
		"type":  "public-key",
		"response": map[string]string{
			"clientDataJSON":    b64(clientData),
			"authenticatorData": b64(authData),
			"signature":         b64(signature),
			"userHandle":        b64([]byte(userID)),
		},
	}
}
