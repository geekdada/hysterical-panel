package api

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
)

const (
	authCookieName         = "hp_auth"
	legacyAuthCookieName   = "pb_auth"
	oauthLinkHeader        = "X-Panel-OAuth-Link"
	authCookieMiddlewareID = "panelAuthCookie"
	// RFC 6265bis browser upper bound for cookie Max-Age (400 days).
	maxCookieAgeSeconds = 400 * 24 * 60 * 60
)

// authCookieResponseWriter emits Set-Cookie only when the underlying auth
// response succeeds with 2xx, preventing failed or challenge responses (such as
// 401 passkey confirmation) from writing a session cookie.
type authCookieResponseWriter struct {
	http.ResponseWriter
	wroteHeader bool
	onSuccess   func()
}

func (w *authCookieResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		if code >= 200 && code < 300 && w.onSuccess != nil {
			w.onSuccess()
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *authCookieResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *authCookieResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// SetCookieDomain sets the optional Domain attribute used for the HttpOnly auth cookie.
func (h *Handlers) SetCookieDomain(domain string) {
	h.cookieDomain = domain
}

// bindAuthCookie attaches an HttpOnly session cookie to every successful
// PocketBase users auth response (password, OTP, OAuth2, passkey, password
// change, and auth-refresh).
func (h *Handlers) bindAuthCookie() {
	h.app.OnRecordAuthRequest("users").Bind(&hook.Handler[*core.RecordAuthRequestEvent]{
		Priority: 100,
		Func: func(e *core.RecordAuthRequestEvent) error {
			orig := e.Response
			wrapped := &authCookieResponseWriter{
				ResponseWriter: orig,
				onSuccess: func() {
					if e.Token != "" {
						h.setAuthCookie(e.RequestEvent, e.Token, e.Record)
					}
				},
			}
			e.Response = wrapped
			defer func() { e.Response = orig }()
			return e.Next()
		},
	})
}

// authCookieMiddleware authenticates panel API and user refresh/link requests
// from the HttpOnly hp_auth cookie when no Authorization header is present.
func (h *Handlers) authCookieMiddleware() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id:       authCookieMiddlewareID,
		Priority: apis.DefaultLoadAuthTokenMiddlewarePriority - 1,
		Func: func(e *core.RequestEvent) error {
			if e.Auth != nil || e.Request.Header.Get("Authorization") != "" {
				return e.Next()
			}
			if !shouldAuthenticateFromCookie(e.Request) {
				return e.Next()
			}
			tok := extractAuthTokenFromCookies(e.Request)
			if tok == "" {
				return e.Next()
			}
			if isMutatingMethod(e.Request.Method) && !h.isTrustedCookieOrigin(e.Request) {
				return apis.NewForbiddenError("cross-site request rejected", nil)
			}
			record, err := e.App.FindAuthRecordByToken(tok, core.TokenTypeAuth)
			if err == nil && record != nil && record.Collection().Name == "users" {
				e.Auth = record
				e.Request.Header.Set("Authorization", "Bearer "+tok)
			}
			return e.Next()
		},
	}
}

func shouldAuthenticateFromCookie(r *http.Request) bool {
	p := r.URL.Path
	if p == "/api/collections/users/auth-refresh" {
		return true
	}
	if p == "/api/collections/users/auth-with-oauth2" {
		return r.Header.Get(oauthLinkHeader) == "1"
	}
	if !strings.HasPrefix(p, "/api/panel/") {
		return false
	}
	if p == "/api/panel/config" ||
		p == "/api/panel/register" ||
		p == "/api/panel/logout" ||
		p == "/api/panel/oauth2-redirect" ||
		strings.HasPrefix(p, "/api/panel/passkeys/login/") ||
		strings.HasPrefix(p, "/api/panel/passkeys/confirmation/") {
		return false
	}
	if strings.HasPrefix(p, "/api/panel/oidc/requests/") && strings.HasSuffix(p, "/abort") {
		return false
	}
	return true
}

// extractAuthTokenFromCookies reads the JWT from hp_auth (or legacy pb_auth).
// Supports both the raw JWT cookie format and the legacy JSON format
// {"token":"...","record":{...}} so existing signed-in users upgrade smoothly.
func extractAuthTokenFromCookies(r *http.Request) string {
	for _, name := range []string{authCookieName, legacyAuthCookieName} {
		c, err := r.Cookie(name)
		if err != nil || strings.TrimSpace(c.Value) == "" {
			continue
		}
		if tok := parseCookieAuthToken(c.Value); tok != "" {
			return tok
		}
	}
	return ""
}

func parseCookieAuthToken(raw string) string {
	val := strings.TrimSpace(raw)
	if val == "" {
		return ""
	}
	if strings.HasPrefix(val, "%7B") || strings.HasPrefix(val, "%7b") {
		if decoded, err := url.PathUnescape(val); err == nil {
			val = strings.TrimSpace(decoded)
		}
	}
	if strings.HasPrefix(val, "{") {
		var legacy struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal([]byte(val), &legacy); err == nil {
			return strings.TrimSpace(legacy.Token)
		}
		return ""
	}
	return val
}

func (h *Handlers) setAuthCookie(e *core.RequestEvent, jwtToken string, user *core.Record) {
	secure := isHTTPSRequest(e.Request)
	maxAge := authCookieMaxAge(jwtToken, user, time.Now())
	http.SetCookie(e.Response, &http.Cookie{
		Name:     authCookieName,
		Value:    jwtToken,
		Path:     "/",
		Domain:   h.cookieDomain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	// Clear the legacy PocketBase cookie name on upgrade.
	http.SetCookie(e.Response, expiredCookie(legacyAuthCookieName, h.cookieDomain, false, secure))
	if h.cookieDomain != "" {
		http.SetCookie(e.Response, expiredCookie(legacyAuthCookieName, "", false, secure))
	}
}

func (h *Handlers) clearAuthCookies(e *core.RequestEvent) {
	secure := isHTTPSRequest(e.Request)
	http.SetCookie(e.Response, expiredCookie(authCookieName, h.cookieDomain, true, secure))
	http.SetCookie(e.Response, expiredCookie(legacyAuthCookieName, h.cookieDomain, false, secure))
	if h.cookieDomain != "" {
		http.SetCookie(e.Response, expiredCookie(authCookieName, "", true, secure))
		http.SetCookie(e.Response, expiredCookie(legacyAuthCookieName, "", false, secure))
	}
}

func expiredCookie(name, domain string, httpOnly, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		HttpOnly: httpOnly,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func authCookieMaxAge(jwtToken string, user *core.Record, now time.Time) int {
	_, exp := parseJWTBounds(jwtToken)
	var remaining int64
	if exp > 0 {
		remaining = exp - now.Unix()
	} else if user != nil {
		remaining = user.Collection().AuthToken.Duration
	}
	if remaining <= 0 {
		return 0
	}
	if remaining > maxCookieAgeSeconds {
		return maxCookieAgeSeconds
	}
	return int(remaining)
}

func parseJWTBounds(jwtToken string) (int64, int64) {
	claims, err := security.ParseUnverifiedJWT(jwtToken)
	if err != nil {
		return 0, 0
	}
	return jwtInt64Claim(claims, "iat"), jwtInt64Claim(claims, "exp")
}

func jwtInt64Claim(claims map[string]any, key string) int64 {
	raw, ok := claims[key]
	if !ok {
		return 0
	}
	switch v := raw.(type) {
	case float64:
		return int64(math.Floor(v))
	case int64:
		return v
	case json.Number:
		n, _ := v.Int64()
		return n
	default:
		return 0
	}
}

func isHTTPSRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := firstCommaValue(r.Header.Get("X-Forwarded-Proto"))
	return strings.EqualFold(proto, "https")
}

func firstCommaValue(raw string) string {
	if i := strings.IndexByte(raw, ','); i >= 0 {
		raw = raw[:i]
	}
	return strings.TrimSpace(raw)
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (h *Handlers) isTrustedCookieOrigin(r *http.Request) bool {
	if sfs := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))); sfs != "" {
		if sfs != "same-origin" && sfs != "same-site" && sfs != "none" {
			return false
		}
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	if origin == requestOrigin(r) {
		return true
	}
	if h.publicConfig.FrontendURL != "" && origin == h.publicConfig.FrontendURL {
		return true
	}
	if h.publicConfig.APIURL != "" && origin == h.publicConfig.APIURL {
		return true
	}
	if h.publicConfig.FrontendURL == "" && isLoopbackHost(originHostname(origin)) && isLoopbackHost(hostWithoutPort(r.Host)) {
		return true
	}
	return false
}

func requestOrigin(r *http.Request) string {
	scheme := "http"
	if isHTTPSRequest(r) {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func originHostname(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func hostWithoutPort(hostport string) string {
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		return host
	}
	return strings.Trim(hostport, "[]")
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// getSession returns the signed-in user's non-secret session metadata and JWT
// timing bounds so SSR and the client can schedule sliding renewal without
// reading the HttpOnly token.
func (h *Handlers) getSession(e *core.RequestEvent) error {
	iat, exp := parseJWTBounds(bearerToken(e.Request))
	if iat == 0 && exp > 0 {
		if duration := e.Auth.Collection().AuthToken.Duration; duration > 0 {
			iat = exp - duration
		}
	}
	e.Response.Header().Set("Cache-Control", "private, no-store")
	return ok(e, PanelSessionResponse{
		User: PanelSessionUser{
			ID:     e.Auth.Id,
			Email:  e.Auth.Email(),
			Role:   e.Auth.GetString("role"),
			Status: e.Auth.GetString("status"),
		},
		IAT: iat,
		EXP: exp,
	})
}

// logout expires the HttpOnly session cookie. Public so browsers with an
// expired or invalid cookie can always sign out cleanly.
func (h *Handlers) logout(e *core.RequestEvent) error {
	if !h.isTrustedCookieOrigin(e.Request) {
		return apis.NewForbiddenError("cross-site request rejected", nil)
	}
	h.clearAuthCookies(e)
	e.Response.Header().Set("Cache-Control", "private, no-store")
	return ok(e, LogoutResponse{OK: true})
}
