package panelserve

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestResolveCORSOrigin(t *testing.T) {
	explicit := map[string]struct{}{"https://panel.example.com": {}}

	if got, creds := resolveCORSOrigin("https://panel.example.com", explicit, false); got != "https://panel.example.com" || !creds {
		t.Fatalf("configured origin = (%q, %v), want (https://panel.example.com, true)", got, creds)
	}
	if got, creds := resolveCORSOrigin("https://evil.example.com", explicit, false); got != "" || creds {
		t.Fatalf("unknown origin = (%q, %v), want ('', false)", got, creds)
	}
	if got, creds := resolveCORSOrigin("http://localhost:3000", nil, true); got != "http://localhost:3000" || !creds {
		t.Fatalf("loopback wildcard = (%q, %v), want (http://localhost:3000, true)", got, creds)
	}
	if got, creds := resolveCORSOrigin("https://random.example.com", nil, true); got != "*" || creds {
		t.Fatalf("remote wildcard = (%q, %v), want (*, false)", got, creds)
	}
}

func TestPanelCORSMiddlewarePreflight(t *testing.T) {
	mw := newPanelCORSMiddleware([]string{"https://panel.example.com"}, 7200)
	req := httptest.NewRequest(http.MethodOptions, "/api/panel/session", nil)
	req.Header.Set("Origin", "https://panel.example.com")
	req.Header.Set("Access-Control-Request-Headers", "content-type, x-panel-oauth-link")
	rec := httptest.NewRecorder()
	e := &core.RequestEvent{}
	e.Request = req
	e.Response = rec

	if err := mw.Func(e); err != nil {
		t.Fatalf("middleware error: %v", err)
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://panel.example.com" {
		t.Fatalf("ACAO = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("ACAC = %q, want true", got)
	}
	if got := rec.Header().Get("Access-Control-Max-Age"); got != "7200" {
		t.Fatalf("ACMA = %q, want 7200", got)
	}
}
