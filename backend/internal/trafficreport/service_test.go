package trafficreport

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/sendouts"
	_ "hysterical-panel/migrations"
)

type countingNotifier struct{ calls int }

func (n *countingNotifier) Notify() { n.calls++ }

type fixture struct {
	t        *testing.T
	app      core.App
	service  *Service
	notifier *countingNotifier
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	t.Cleanup(func() { _ = app.ResetBootstrapState() })
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if err := app.RunAllMigrations(); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	notifier := &countingNotifier{}
	return &fixture{t: t, app: app, notifier: notifier, service: New(app, notifier, "https://panel.example")}
}

func (f *fixture) save(collection string, fields map[string]any) *core.Record {
	f.t.Helper()
	col, err := f.app.FindCollectionByNameOrId(collection)
	if err != nil {
		f.t.Fatal(err)
	}
	rec := core.NewRecord(col)
	rec.Load(fields)
	if collection == "users" {
		rec.SetRandomPassword()
	}
	if err := f.app.Save(rec); err != nil {
		f.t.Fatalf("save %s: %v", collection, err)
	}
	return rec
}

func (f *fixture) user(email, role string) *core.Record {
	return f.save("users", map[string]any{"email": email, "role": role, "status": "active", "verified": true})
}

func (f *fixture) node(name string, enabled bool) *core.Record {
	return f.save("nodes", map[string]any{"name": name, "api_url": "http://127.0.0.1:1", "api_secret": "sealed", "enabled": enabled})
}

func (f *fixture) traffic(user, node *core.Record, hour time.Time, tx, rx int64) {
	f.save("traffic_hourly", map[string]any{"user": user.Id, "node": node.Id, "bucket": hour, "tx": tx, "rx": rx})
}

func (f *fixture) set(rec *core.Record, field string, value any) {
	f.t.Helper()
	rec.Set(field, value)
	if err := f.app.Save(rec); err != nil {
		f.t.Fatal(err)
	}
}

// enable switches the report on for 09:00 in Shanghai, which is 01:00 UTC.
func (f *fixture) enable(now time.Time, recipients ...*core.Record) error {
	ids := []string{}
	for _, r := range recipients {
		ids = append(ids, r.Id)
	}
	enabled, language, zone, hour := true, "zh-cn", "Asia/Shanghai", 9
	_, err := Update(f.app, Change{Enabled: &enabled, Language: &language, TimeZone: &zone, SendHour: &hour, RecipientIDs: &ids}, now)
	return err
}

func (f *fixture) tick(at time.Time) {
	f.t.Helper()
	if err := f.service.Tick(at); err != nil {
		f.t.Fatalf("tick: %v", err)
	}
}

func (f *fixture) settings() *core.Record {
	f.t.Helper()
	rec, err := Load(f.app)
	if err != nil {
		f.t.Fatal(err)
	}
	return rec
}

func (f *fixture) sendouts() []*core.Record {
	f.t.Helper()
	rows, err := f.app.FindRecordsByFilter(sendouts.SendoutsCollection, "", "created", 0, 0)
	if err != nil {
		f.t.Fatal(err)
	}
	return rows
}

func (f *fixture) recipientEmails(sendoutID string) []string {
	f.t.Helper()
	rows, err := f.app.FindRecordsByFilter(sendouts.RecipientsCollection, "sendout = {:id}", "email", 0, 0, dbx.Params{"id": sendoutID})
	if err != nil {
		f.t.Fatal(err)
	}
	emails := []string{}
	for _, row := range rows {
		emails = append(emails, row.GetString("email"))
	}
	return emails
}

var (
	enabledAt = time.Date(2026, 12, 24, 2, 0, 0, 0, time.UTC)
	firstDue  = time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)
)

func TestTickQueuesOncePerDayToEligibleAdmins(t *testing.T) {
	f := newFixture(t)
	first, second, demoted := f.user("a@example.com", "admin"), f.user("b@example.com", "admin"), f.user("c@example.com", "admin")
	if err := f.enable(enabledAt, first, second, demoted); err != nil {
		t.Fatal(err)
	}
	f.set(demoted, "role", "user")

	f.tick(firstDue.Add(-time.Second))
	if n := len(f.sendouts()); n != 0 {
		t.Fatalf("sendouts before the send time = %d, want 0", n)
	}
	f.tick(firstDue.Add(20 * time.Second))
	f.tick(firstDue.Add(50 * time.Second))
	rows := f.sendouts()
	if len(rows) != 1 || f.notifier.calls != 1 {
		t.Fatalf("sendouts = %d, notified = %d, want one each", len(rows), f.notifier.calls)
	}
	if got := f.recipientEmails(rows[0].Id); !slices.Equal(got, []string{"a@example.com", "b@example.com"}) {
		t.Fatalf("recipients = %v, want only current admins", got)
	}
	if rows[0].GetString("audience") != "admins" || rows[0].GetString("source") != "automatic" || rows[0].GetString("language") != "zh-cn" {
		t.Fatalf("sendout = %v", rows[0].PublicExport())
	}

	// A skipped recipient stays chosen and receives reports again once eligible.
	f.set(demoted, "role", "admin")
	f.tick(firstDue.Add(24 * time.Hour))
	rows = f.sendouts()
	if len(rows) != 2 || len(f.recipientEmails(rows[1].Id)) != 3 {
		t.Fatalf("sendouts after two days = %d, want a second one to all three admins", len(rows))
	}
}

func TestTickSkipsAMissedReport(t *testing.T) {
	f := newFixture(t)
	if err := f.enable(enabledAt, f.user("a@example.com", "admin")); err != nil {
		t.Fatal(err)
	}
	f.tick(firstDue.Add(2 * time.Hour))
	if n := len(f.sendouts()); n != 0 {
		t.Fatalf("sendouts = %d, want the missed report skipped", n)
	}
	if next := f.settings().GetDateTime("next_send_at").Time(); !next.Equal(firstDue.Add(24 * time.Hour)) {
		t.Fatalf("next_send_at = %v, want the next day", next)
	}
	f.tick(firstDue.Add(24*time.Hour + 4*time.Minute))
	if n := len(f.sendouts()); n != 1 {
		t.Fatalf("sendouts = %d, want a slightly late report sent", n)
	}
}

func TestTickTurnsOffWithoutEligibleRecipients(t *testing.T) {
	f := newFixture(t)
	deleted, disabled := f.user("a@example.com", "admin"), f.user("b@example.com", "admin")
	if err := f.enable(enabledAt, deleted, disabled); err != nil {
		t.Fatal(err)
	}
	if err := f.app.Delete(deleted); err != nil {
		t.Fatal(err)
	}
	f.set(disabled, "status", "disabled")
	if !f.settings().GetBool("enabled") {
		t.Fatal("report turned off before its send time")
	}

	f.tick(firstDue)
	settings := f.settings()
	if settings.GetBool("enabled") || settings.GetDateTime("auto_disabled_at").IsZero() || len(f.sendouts()) != 0 {
		t.Fatalf("settings = %v, want the report off and nothing queued", settings.PublicExport())
	}
	if got := settings.GetStringSlice("recipients"); !slices.Equal(got, []string{disabled.Id}) {
		t.Fatalf("recipients = %v, want the disabled admin kept and the deleted one gone", got)
	}
	if err := f.enable(firstDue, disabled); !errors.Is(err, ErrNoRecipient) {
		t.Fatalf("enable without an eligible recipient = %v, want ErrNoRecipient", err)
	}
	f.set(disabled, "status", "active")
	if err := f.enable(firstDue, disabled); err != nil {
		t.Fatal(err)
	}
	if !f.settings().GetDateTime("auto_disabled_at").IsZero() {
		t.Fatal("auto_disabled_at kept after switching the report back on")
	}
}

func TestUpdateValidatesAndReschedules(t *testing.T) {
	f := newFixture(t)
	admin, user := f.user("a@example.com", "admin"), f.user("u@example.com", "user")
	if err := f.enable(enabledAt, user); !errors.Is(err, ErrInvalidRecipient) {
		t.Fatalf("non-admin recipient = %v, want ErrInvalidRecipient", err)
	}
	on := true
	if _, err := Update(f.app, Change{Enabled: &on}, enabledAt); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("enable before setup = %v, want ErrIncomplete", err)
	}
	if err := f.enable(enabledAt, admin); err != nil {
		t.Fatal(err)
	}
	for _, zone := range []string{"", "Local", "Mars/Base"} {
		if _, err := Update(f.app, Change{TimeZone: &zone}, enabledAt); !errors.Is(err, ErrInvalidTimeZone) {
			t.Errorf("time zone %q = %v, want ErrInvalidTimeZone", zone, err)
		}
	}
	badHour, badLanguage := 24, "fr"
	if _, err := Update(f.app, Change{SendHour: &badHour}, enabledAt); !errors.Is(err, ErrInvalidSendHour) {
		t.Errorf("hour 24 = %v, want ErrInvalidSendHour", err)
	}
	if _, err := Update(f.app, Change{Language: &badLanguage}, enabledAt); !errors.Is(err, ErrInvalidLanguage) {
		t.Errorf("language fr = %v, want ErrInvalidLanguage", err)
	}

	// At the send time itself, a language edit must not push the report a day out.
	english := "en"
	settings, err := Update(f.app, Change{Language: &english}, firstDue.Add(time.Second))
	if err != nil || !settings.GetDateTime("next_send_at").Time().Equal(firstDue) {
		t.Fatalf("next_send_at = %v, err = %v, want unchanged", settings.GetString("next_send_at"), err)
	}
	hour := 8
	settings, err = Update(f.app, Change{SendHour: &hour}, firstDue)
	if want := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC); err != nil || !settings.GetDateTime("next_send_at").Time().Equal(want) {
		t.Fatalf("next_send_at = %v, err = %v, want %v", settings.GetString("next_send_at"), err, want)
	}
}

func TestNextSendAtKeepsLocalHourAcrossDaylightSaving(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	// Clocks move forward on 2026-03-29, so 09:00 is 08:00 UTC before and 07:00 after.
	before := nextSendAt(time.Date(2026, 3, 27, 12, 0, 0, 0, time.UTC), 9, berlin)
	after := nextSendAt(before, 9, berlin)
	if before.Hour() != 8 || after.Hour() != 7 || after.Day() != 29 {
		t.Fatalf("next sends = %v, %v", before, after)
	}
}

func TestBuildCoversTwentyFourHoursAndEveryNodeWithTraffic(t *testing.T) {
	f := newFixture(t)
	running, disabled, deleted := f.node("running", true), f.node("stopped", false), f.node("removed", true)
	f.set(deleted, "deleted_at", firstDue)
	f.node("idle", true)
	from := firstDue.Add(-24 * time.Hour)
	for i := int64(1); i <= 11; i++ {
		user := f.user(string(rune('a'+i))+"@example.com", "user")
		f.traffic(user, running, from, i*10, i*10)
	}
	heavy := f.user("heavy@example.com", "user")
	f.traffic(heavy, disabled, firstDue.Add(-time.Hour), 3000, 0)
	f.traffic(heavy, deleted, from.Add(time.Hour), 0, 2000)
	f.traffic(heavy, running, from.Add(-time.Hour), 1<<40, 0)
	f.traffic(heavy, running, firstDue, 1<<40, 0)

	r, err := build(f.app, firstDue.Add(40*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != (usage{Tx: 660 + 3000, Rx: 660 + 2000}) {
		t.Fatalf("total = %+v, want only the 24 hours before the send time", r.Total)
	}
	names, sum := []string{}, usage{}
	for _, n := range r.Nodes {
		names = append(names, n.Name+string(n.State))
		sum = sum.plus(n.usage)
	}
	if !slices.Equal(names, []string{"stoppeddisabled", "removeddeleted", "running"}) || sum != r.Total {
		t.Fatalf("nodes = %v, sum = %+v", names, sum)
	}
	if len(r.TopUsers) != 10 || r.TopUsers[0].Name != "heavy@example.com" || r.TopUsers[0].Total() != 5000 || r.TopUsers[9].Total() != 60 {
		t.Fatalf("top users = %+v", r.TopUsers)
	}
}

func TestRenderEscapesNamesAndShowsLocalPeriod(t *testing.T) {
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	r := report{
		From: firstDue.Add(-24 * time.Hour), To: firstDue, Total: usage{Tx: 1024, Rx: 2048},
		Nodes: []row{{Name: "<b>node</b>", State: nodeDisabled, usage: usage{Tx: 1024, Rx: 2048}}},
	}
	for language, want := range map[string][]string{
		"en":    {"Daily traffic report 2026-12-25", "(disabled)", "No user traffic in this period."},
		"zh-cn": {"每日流量报告 2026-12-25", "(已停用)", "此时间范围内无用户流量。"},
	} {
		got, err := render(r, language, shanghai, "Panel", "https://panel.example")
		if err != nil {
			t.Fatal(err)
		}
		if got.Subject != want[0] {
			t.Errorf("%s subject = %q", language, got.Subject)
		}
		for name, body := range map[string]string{"html": got.HTML, "text": got.Text} {
			for _, part := range append(want[1:], "2026-12-24 09:00 – 2026-12-25 09:00 (Asia/Shanghai)", "3.0 KiB", "https://panel.example") {
				if !strings.Contains(body, part) {
					t.Errorf("%s %s lacks %q:\n%s", language, name, part, body)
				}
			}
		}
		if strings.Contains(got.HTML, "<b>node</b>") || !strings.Contains(got.HTML, "&lt;b&gt;node&lt;/b&gt;") {
			t.Errorf("%s html does not escape the node name", language)
		}
	}
}
