package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

func TestUserCreationAndUpdateNormalizeEmails(t *testing.T) {
	app := newMigratedTestApp(t)
	h := &Handlers{
		app:           app,
		registerLimit: newPasskeyRateLimiter(registerRateMax, registerRateWindow),
	}

	// Admin createUser
	createEvent, createRes := jsonRequestEvent(t, app, http.MethodPost, "/api/panel/users", map[string]any{
		"email": "  Tangxiangyi0627@Gmail.COM  ",
	})
	if err := h.createUser(createEvent); err != nil {
		t.Fatalf("createUser: %v", err)
	}
	var created PanelUser
	if err := json.Unmarshal(createRes.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode createUser response: %v", err)
	}
	if created.Email != "tangxiangyi0627@gmail.com" {
		t.Fatalf("createUser email = %q, want tangxiangyi0627@gmail.com", created.Email)
	}

	// Case-only duplicate is rejected
	dupEvent, _ := jsonRequestEvent(t, app, http.MethodPost, "/api/panel/users", map[string]any{
		"email": "TANGXIANGYI0627@gmail.com",
	})
	if err := h.createUser(dupEvent); err == nil {
		t.Fatal("createUser accepted case-only duplicate email")
	}

	// Admin updateUser
	patchEvent, patchRes := jsonRequestEvent(t, app, http.MethodPatch, "/api/panel/users/"+created.ID, map[string]any{
		"email": "  Updated.User@Example.ORG ",
	})
	patchEvent.Request.SetPathValue("id", created.ID)
	if err := h.updateUser(patchEvent); err != nil {
		t.Fatalf("updateUser: %v", err)
	}
	var patched PanelUser
	if err := json.Unmarshal(patchRes.Body.Bytes(), &patched); err != nil {
		t.Fatalf("decode updateUser response: %v", err)
	}
	if patched.Email != "updated.user@example.org" {
		t.Fatalf("updateUser email = %q, want updated.user@example.org", patched.Email)
	}

	// Self-service registration
	settings, err := h.settingsRecord()
	if err != nil {
		t.Fatalf("settingsRecord: %v", err)
	}
	settings.Set("open_registration", true)
	settings.Set("invitations_enabled", true)
	settings.Set("require_invite_for_open", true)
	if err := app.Save(settings); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	invitations, err := app.FindCollectionByNameOrId("invitations")
	if err != nil {
		t.Fatalf("find invitations: %v", err)
	}
	invite := core.NewRecord(invitations)
	invite.Set("code", "NormInvite")
	invite.Set("max_uses", 1)
	if err := app.Save(invite); err != nil {
		t.Fatalf("save invite: %v", err)
	}

	regEvent, regRes := jsonRequestEvent(t, app, http.MethodPost, "/api/panel/register", map[string]any{
		"email":    "  Reg.User@Example.COM ",
		"password": "password12345",
		"code":     "NormInvite",
	})
	if err := h.register(regEvent); err != nil {
		t.Fatalf("register: %v", err)
	}
	var regResp RegisterResponse
	if err := json.Unmarshal(regRes.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if regResp.Record == nil || regResp.Record.Email != "reg.user@example.com" {
		t.Fatalf("register email = %+v, want reg.user@example.com", regResp.Record)
	}

	// Management API create and lookup
	mgmtCreateEvent, mgmtCreateRes := jsonRequestEvent(t, app, http.MethodPost, "/api/mgmt/users", map[string]any{
		"email": "  Mgmt.User@Example.COM ",
	})
	if err := h.mgmtCreateUser(mgmtCreateEvent); err != nil {
		t.Fatalf("mgmtCreateUser: %v", err)
	}
	var mgmtCreated ManagementUserCreateResponse
	if err := json.Unmarshal(mgmtCreateRes.Body.Bytes(), &mgmtCreated); err != nil {
		t.Fatalf("decode mgmtCreateUser response: %v", err)
	}
	if mgmtCreated.Email != "mgmt.user@example.com" {
		t.Fatalf("mgmtCreateUser email = %q, want mgmt.user@example.com", mgmtCreated.Email)
	}

	lookupRes := httptest.NewRecorder()
	lookupReq := httptest.NewRequest(http.MethodGet, "/api/mgmt/users?email=MGMT.USER@example.com", nil)
	if err := h.mgmtGetUser(&core.RequestEvent{App: app, Event: router.Event{Request: lookupReq, Response: lookupRes}}); err != nil {
		t.Fatalf("mgmtGetUser with uppercase email: %v", err)
	}
	var lookedUp PanelUser
	if err := json.Unmarshal(lookupRes.Body.Bytes(), &lookedUp); err != nil || lookedUp.ID != mgmtCreated.ID {
		t.Fatalf("mgmtGetUser body = %+v, err = %v", lookedUp, err)
	}
}

func TestUserHooksNormalizeEmailsOnRecordAPIAndSave(t *testing.T) {
	app := newMigratedTestApp(t)
	h := &Handlers{app: app}
	h.bindUserEmailNormalization()
	h.bindUserCreateAuthString()

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(users)
	rec.SetEmail("  Dashboard.User@Example.COM ")
	rec.SetPassword("password12345")
	rec.Set("role", "admin")
	rec.Set("status", "active")
	rec.SetVerified(true)

	createUserThroughRecordRequest(t, app, rec)
	if got := rec.Email(); got != "dashboard.user@example.com" {
		t.Fatalf("record request create email = %q, want dashboard.user@example.com", got)
	}

	rec.SetEmail("  Edited.Dashboard@Example.COM ")
	if err := app.Save(rec); err != nil {
		t.Fatalf("save updated user: %v", err)
	}
	if got := rec.Email(); got != "edited.dashboard@example.com" {
		t.Fatalf("OnRecordValidate update email = %q, want edited.dashboard@example.com", got)
	}
}
