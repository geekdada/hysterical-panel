package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

func TestNodeAuthLogsRawRequestBody(t *testing.T) {
	app := newMigratedTestApp(t)
	h := &Handlers{app: app}
	oversized := `{"auth":"` + strings.Repeat("x", 5000) + `"}`
	for body, want := range map[string]struct {
		status int
		logged string
	}{
		`{"addr":"192.0.2.1:1234","auth":"Nobody","tx":0}`: {http.StatusUnauthorized, `{"addr":"192.0.2.1:1234","auth":"Nobody","tx":0}`},
		`not json`: {http.StatusBadRequest, `not json`},
		oversized:  {http.StatusUnauthorized, oversized[:maxLoggedBodyBytes]},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/anytls/auth", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		e := &core.RequestEvent{App: app, Event: router.Event{Request: req, Response: response}}
		if err := h.anytlsAuth(e); err != nil {
			t.Fatal(err)
		}
		meta, _ := e.Get(apis.RequestEventKeyLogMeta).(map[string]any)
		if response.Code != want.status || meta["body"] != want.logged {
			t.Errorf("status = %d, logged = %q, want %d and %q", response.Code, meta["body"], want.status, want.logged)
		}
	}
}
