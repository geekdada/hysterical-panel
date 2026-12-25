package migrations_test

import (
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func TestDailyTrafficReportMigrationRevertsAndReapplies(t *testing.T) {
	app := migratedApp(t)
	runner := migrationRunnerThrough(t, app, "1730000043_create_daily_traffic_report.go")
	manual := saveSendoutWith(t, app, map[string]any{"source": "manual", "audience": "all"})
	report := saveSendoutWith(t, app, map[string]any{"source": "automatic", "audience": "admins", "automatic_kind": "daily_traffic_report"})

	if _, err := runner.Down(1); err != nil {
		t.Fatalf("revert: %v", err)
	}
	if _, err := app.FindRecordById("email_sendouts", report.Id); err == nil {
		t.Fatal("a report survived a schema that cannot represent it")
	}
	if _, err := app.FindRecordById("email_sendouts", manual.Id); err != nil {
		t.Fatalf("manual sendout lost on revert: %v", err)
	}
	if _, err := runner.Up(); err != nil {
		t.Fatalf("reapply: %v", err)
	}
	rows, err := app.FindAllRecords("daily_traffic_report")
	if err != nil || len(rows) != 1 || rows[0].GetBool("enabled") || rows[0].GetInt("send_hour") != 9 {
		t.Fatalf("settings rows = %v, err = %v, want one disabled row at 09:00", rows, err)
	}
}

func saveSendoutWith(t *testing.T, app core.App, fields map[string]any) *core.Record {
	t.Helper()
	collection, err := app.FindCollectionByNameOrId("email_sendouts")
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(collection)
	rec.Load(map[string]any{"subject": "Subject", "language": "en", "html": "<p>x</p>", "text": "x"})
	rec.Load(fields)
	if err := app.Save(rec); err != nil {
		t.Fatalf("save sendout: %v", err)
	}
	return rec
}
