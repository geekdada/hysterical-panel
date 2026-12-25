package api

import (
	"net/http"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestPocketBaseAdminURLStaysOutOfPublicConfig(t *testing.T) {
	h := &Handlers{app: newMigratedTestApp(t)}
	h.SetPocketBaseAdminURL("http://10.0.0.5:8090/_/")
	for name, tc := range map[string]struct {
		handler func(*core.RequestEvent) error
		want    bool
	}{
		"admin settings": {h.getSettings, true},
		"public config":  {h.handlePanelConfig, false},
	} {
		e, response := sendoutEvent(t, h.app, http.MethodGet, "/", "", nil, nil)
		if err := tc.handler(e); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := strings.Contains(response.Body.String(), "10.0.0.5"); got != tc.want {
			t.Errorf("%s contains the dashboard address = %v, want %v", name, got, tc.want)
		}
	}
}
