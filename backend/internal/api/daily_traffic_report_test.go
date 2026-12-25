package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/sendouts"
)

func reportCall(t *testing.T, h *Handlers, method string, body any, auth *core.Record, handler func(*core.RequestEvent) error, out any) int {
	t.Helper()
	e, response := sendoutEvent(t, h.app, method, "/api/panel/daily-traffic-report", "", body, auth)
	if err := handler(e); err != nil {
		return sendoutAPIStatus(t, err)
	}
	if err := json.Unmarshal(response.Body.Bytes(), out); err != nil {
		t.Fatalf("decode %s: %v", response.Body, err)
	}
	return http.StatusOK
}

func TestDailyTrafficReportSettings(t *testing.T) {
	h, _, admin := newSendoutTestHandlers(t)
	other := newSendoutTestUser(t, h.app, "other@example.com", "active", true)
	other.Set("role", "admin")
	if err := h.app.Save(other); err != nil {
		t.Fatal(err)
	}
	newSendoutTestUser(t, h.app, "user@example.com", "active", true)

	var out DailyTrafficReportResponse
	reportCall(t, h, http.MethodGet, nil, admin, h.getDailyTrafficReport, &out)
	if out.Enabled || out.Language != nil || out.TimeZone != nil || out.NextSendAt != nil || out.SendHour != 9 || len(out.Recipients) != 2 {
		t.Fatalf("initial settings = %+v, want an unset report offering both admins", out)
	}

	enable := DailyTrafficReportUpdateRequest{Enabled: ptrTo(true), Language: ptrTo("en"), TimeZone: ptrTo("UTC"), RecipientIDs: &[]string{}}
	if got := reportCall(t, h, http.MethodPatch, enable, admin, h.updateDailyTrafficReport, &out); got != http.StatusBadRequest {
		t.Fatalf("enable without recipients = %d, want 400", got)
	}
	enable.RecipientIDs = &[]string{other.Id}
	if got := reportCall(t, h, http.MethodPatch, enable, admin, h.updateDailyTrafficReport, &out); got != http.StatusOK || !out.Enabled || out.NextSendAt == nil {
		t.Fatalf("enable = %d, %+v", got, out)
	}

	other.Set("role", "user")
	if err := h.app.Save(other); err != nil {
		t.Fatal(err)
	}
	out = DailyTrafficReportResponse{}
	reportCall(t, h, http.MethodGet, nil, admin, h.getDailyTrafficReport, &out)
	want := []DailyTrafficReportRecipient{
		{ID: admin.Id, Email: "admin@example.com", Eligible: true},
		{ID: other.Id, Email: "other@example.com", Selected: true},
	}
	if len(out.Recipients) != 2 || out.Recipients[0] != want[0] || out.Recipients[1] != want[1] {
		t.Fatalf("recipients = %+v, want %+v", out.Recipients, want)
	}
}

func TestDailyTrafficReportTestGoesToCallerOnly(t *testing.T) {
	h, notifier, admin := newSendoutTestHandlers(t)
	body := DailyTrafficReportTestRequest{Language: "zh-cn", TimeZone: "Asia/Shanghai"}
	var out EmailSendout
	if got := reportCall(t, h, http.MethodPost, body, admin, h.sendDailyTrafficReportTest, &out); got != http.StatusOK {
		t.Fatalf("test send = %d, want 200", got)
	}
	if out.Audience != sendouts.AudienceSingle || out.Counts.Total != 1 || out.AutomaticKind == nil || *out.AutomaticKind != "daily_traffic_report" || notifier.calls != 1 {
		t.Fatalf("test sendout = %+v, notified %d", out, notifier.calls)
	}
	if got := reportCall(t, h, http.MethodPost, DailyTrafficReportTestRequest{Language: "en", TimeZone: "Nowhere"}, admin, h.sendDailyTrafficReportTest, &out); got != http.StatusBadRequest {
		t.Fatalf("unknown time zone = %d, want 400", got)
	}
	h.app.Settings().SMTP.Enabled = false
	if got := reportCall(t, h, http.MethodPost, body, admin, h.sendDailyTrafficReportTest, &out); got != http.StatusServiceUnavailable {
		t.Fatalf("without SMTP = %d, want 503", got)
	}
}

func TestDailyTrafficReportRoutesAreAdminOnly(t *testing.T) {
	app := newMigratedTestApp(t)
	reader := newUsersTestRecord(t, app, "reader@example.com", "ReaderSecret")
	token, err := reader.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	mux := newAnnouncementMux(t, app)
	for method, path := range map[string]string{
		http.MethodGet:   "/api/panel/daily-traffic-report",
		http.MethodPatch: "/api/panel/daily-traffic-report",
		http.MethodPost:  "/api/panel/daily-traffic-report/test",
	} {
		if got := serveAs(mux, method, path, token); got != http.StatusForbidden {
			t.Errorf("%s %s as user = %d, want 403", method, path, got)
		}
	}
}
