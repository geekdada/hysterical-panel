package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func newAuthCookieTestMux(t *testing.T, app core.App, public PanelConfigResponse, cookieDomain string) (*Handlers, http.Handler) {
	t.Helper()
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("new router: %v", err)
	}
	se := &core.ServeEvent{App: app, Router: r}
	h := Register(se, app, nil, nil, nil, nil, nil, public)
	h.SetCookieDomain(cookieDomain)
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("build mux: %v", err)
	}
	return h, mux
}

func findResponseCookie(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAuthCookieMatchesLongJWTLifetimeWithout7DayCap(t *testing.T) {
	app := newMigratedTestApp(t)
	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("find users collection: %v", err)
	}
	const thirtyDays = 30 * 24 * 60 * 60
	usersCol.AuthToken.Duration = thirtyDays
	if err := app.Save(usersCol); err != nil {
		t.Fatalf("save users collection: %v", err)
	}

	user := newUsersTestRecord(t, app, "cookie-30d@example.com", "CookieSecret30d")
	_, mux := newAuthCookieTestMux(t, app, PanelConfigResponse{FrontendURL: "https://panel.example.com"}, "")

	req := httptest.NewRequest(http.MethodPost, "/api/collections/users/auth-with-password",
		bytes.NewBufferString(`{"identity":"cookie-30d@example.com","password":"password12345"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}
	cookie := findResponseCookie(rec.Result(), authCookieName)
	if cookie == nil {
		t.Fatalf("missing %s Set-Cookie header", authCookieName)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("unexpected cookie attributes: %+v", cookie)
	}
	// Must match the 30-day JWT lifetime without any 7-day cap.
	if cookie.MaxAge < thirtyDays-10 || cookie.MaxAge > thirtyDays {
		t.Fatalf("cookie MaxAge = %d, want ~%d", cookie.MaxAge, thirtyDays)
	}

	// GET /api/panel/session authenticates purely from the HttpOnly cookie.
	sessReq := httptest.NewRequest(http.MethodGet, "/api/panel/session", nil)
	sessReq.AddCookie(&http.Cookie{Name: authCookieName, Value: cookie.Value})
	sessRec := httptest.NewRecorder()
	mux.ServeHTTP(sessRec, sessReq)
	if sessRec.Code != http.StatusOK {
		t.Fatalf("session status = %d body=%s", sessRec.Code, sessRec.Body.String())
	}
	var sess PanelSessionResponse
	if err := json.Unmarshal(sessRec.Body.Bytes(), &sess); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if sess.User.ID != user.Id || sess.User.Email != "cookie-30d@example.com" {
		t.Fatalf("unexpected session user: %+v", sess.User)
	}
	if sess.EXP-sess.IAT != thirtyDays {
		t.Fatalf("jwt lifetime = %d, want %d", sess.EXP-sess.IAT, thirtyDays)
	}
}

func TestAuthCookieRefreshAndLogoutAndLegacyUpgrade(t *testing.T) {
	app := newMigratedTestApp(t)
	user := newUsersTestRecord(t, app, "cookie-flow@example.com", "CookieSecretFlow")
	_, mux := newAuthCookieTestMux(t, app, PanelConfigResponse{FrontendURL: "https://panel.example.com"}, ".example.com")

	// Legacy JSON cookie format must keep working until refreshed.
	tok, err := user.NewAuthToken()
	if err != nil {
		t.Fatalf("new auth token: %v", err)
	}
	legacyJSON, _ := json.Marshal(map[string]any{"token": tok, "record": map[string]any{"id": user.Id}})
	legacyCookie := &http.Cookie{Name: authCookieName, Value: url.PathEscape(string(legacyJSON))}

	sessReq := httptest.NewRequest(http.MethodGet, "/api/panel/session", nil)
	sessReq.AddCookie(legacyCookie)
	sessRec := httptest.NewRecorder()
	mux.ServeHTTP(sessRec, sessReq)
	if sessRec.Code != http.StatusOK {
		t.Fatalf("legacy cookie session status = %d body=%s", sessRec.Code, sessRec.Body.String())
	}

	// Refresh via cookie rotates to raw JWT HttpOnly cookie with configured domain.
	time.Sleep(1100 * time.Millisecond)
	refReq := httptest.NewRequest(http.MethodPost, "/api/collections/users/auth-refresh", nil)
	refReq.Header.Set("Origin", "https://panel.example.com")
	refReq.Header.Set("Sec-Fetch-Site", "same-origin")
	refReq.AddCookie(legacyCookie)
	refRec := httptest.NewRecorder()
	mux.ServeHTTP(refRec, refReq)
	if refRec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d body=%s", refRec.Code, refRec.Body.String())
	}
	refCookie := findResponseCookie(refRec.Result(), authCookieName)
	if refCookie == nil || refCookie.Value == tok || !refCookie.HttpOnly || refCookie.Domain != "example.com" {
		t.Fatalf("unexpected refreshed cookie: %+v", refCookie)
	}

	// Logout clears the cookie even when presenting a garbage/expired cookie.
	outReq := httptest.NewRequest(http.MethodPost, "/api/panel/logout", nil)
	outReq.Header.Set("Origin", "https://panel.example.com")
	outReq.Header.Set("Sec-Fetch-Site", "same-origin")
	outReq.AddCookie(&http.Cookie{Name: authCookieName, Value: "not-a-valid-jwt"})
	outRec := httptest.NewRecorder()
	mux.ServeHTTP(outRec, outReq)
	if outRec.Code != http.StatusOK {
		t.Fatalf("logout status = %d body=%s", outRec.Code, outRec.Body.String())
	}
	cleared := findResponseCookie(outRec.Result(), authCookieName)
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected cleared cookie with MaxAge < 0, got %+v", cleared)
	}
}

func TestAuthCookieInvalidCookieDoesNotBreakPublicRoutesAndCSRFIsEnforced(t *testing.T) {
	app := newMigratedTestApp(t)
	user := newUsersTestRecord(t, app, "cookie-csrf@example.com", "CookieSecretCSRF")
	_, mux := newAuthCookieTestMux(t, app, PanelConfigResponse{FrontendURL: "https://panel.example.com"}, "")

	// Invalid cookie on public /api/panel/config must still succeed (not 401).
	cfgReq := httptest.NewRequest(http.MethodGet, "/api/panel/config", nil)
	cfgReq.AddCookie(&http.Cookie{Name: authCookieName, Value: "expired-or-bogus-token"})
	cfgRec := httptest.NewRecorder()
	mux.ServeHTTP(cfgRec, cfgReq)
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("public config with invalid cookie status = %d, want 200", cfgRec.Code)
	}

	// Cross-site mutating request authenticated via cookie must be rejected with 403.
	tok, err := user.NewAuthToken()
	if err != nil {
		t.Fatalf("new auth token: %v", err)
	}
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/collections/users/auth-refresh", nil)
	csrfReq.Header.Set("Origin", "https://evil.example.org")
	csrfReq.Header.Set("Sec-Fetch-Site", "cross-site")
	csrfReq.AddCookie(&http.Cookie{Name: authCookieName, Value: tok})
	csrfRec := httptest.NewRecorder()
	mux.ServeHTTP(csrfRec, csrfReq)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("cross-site cookie refresh status = %d, want 403", csrfRec.Code)
	}
}

func TestShouldAuthenticateFromCookieOAuthLinkHeader(t *testing.T) {
	loginReq := httptest.NewRequest(http.MethodPost, "/api/collections/users/auth-with-oauth2", nil)
	if shouldAuthenticateFromCookie(loginReq) {
		t.Fatal("oauth2 login without link header must not attach existing cookie auth")
	}
	linkReq := httptest.NewRequest(http.MethodPost, "/api/collections/users/auth-with-oauth2", nil)
	linkReq.Header.Set(oauthLinkHeader, "1")
	if !shouldAuthenticateFromCookie(linkReq) {
		t.Fatal("oauth2 link with header must attach cookie auth")
	}
}
