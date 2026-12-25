package migrations

import (
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

var (
	sendoutAudiences = []string{"single", "all"}
	recipientReasons = []string{"delivery_failed", "smtp_disabled", "interrupted", "user_ineligible", "user_deleted"}
)

// Daily Traffic Report (ADR-0017): one settings row, plus the values Email
// Sendouts need to carry a report to several administrators. The collection
// keeps nil API rules, so only the custom /api/panel routes can reach it.
func init() {
	m.Register(func(app core.App) error {
		if err := createDailyTrafficReport(app); err != nil {
			return err
		}
		return setSendoutReportValues(app,
			slices.Concat(automaticEmailKinds, []string{"daily_traffic_report"}),
			slices.Concat(sendoutAudiences, []string{"admins"}),
			slices.Concat(recipientReasons, []string{"not_admin"}),
		)
	}, func(app core.App) error {
		// Raw SQL bypasses cascade delete, so remove the recipients first.
		for _, query := range []string{
			"DELETE FROM email_sendout_recipients WHERE sendout IN (SELECT id FROM email_sendouts WHERE automatic_kind = 'daily_traffic_report')",
			"DELETE FROM email_sendouts WHERE automatic_kind = 'daily_traffic_report'",
		} {
			if _, err := app.DB().NewQuery(query).Execute(); err != nil {
				return err
			}
		}
		if err := setSendoutReportValues(app, automaticEmailKinds, sendoutAudiences, recipientReasons); err != nil {
			return err
		}
		report, err := app.FindCollectionByNameOrId("daily_traffic_report")
		if err != nil {
			return err
		}
		return app.Delete(report)
	})
}

func createDailyTrafficReport(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	maxHour := 23.0
	report := core.NewBaseCollection("daily_traffic_report")
	report.Fields.Add(&core.BoolField{Name: "enabled"})
	report.Fields.Add(&core.SelectField{Name: "language", MaxSelect: 1, Values: manualSendoutLanguages})
	report.Fields.Add(&core.NumberField{Name: "send_hour", OnlyInt: true, Max: &maxHour})
	report.Fields.Add(&core.TextField{Name: "time_zone", Max: 64})
	report.Fields.Add(&core.RelationField{Name: "recipients", MaxSelect: 999, CollectionId: users.Id})
	report.Fields.Add(&core.DateField{Name: "next_send_at"})
	report.Fields.Add(&core.DateField{Name: "auto_disabled_at"})
	report.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})
	if err := app.Save(report); err != nil {
		return err
	}
	row := core.NewRecord(report)
	row.Set("send_hour", 9)
	return app.Save(row)
}

func setSendoutReportValues(app core.App, kinds, audiences, reasons []string) error {
	sendouts, err := app.FindCollectionByNameOrId("email_sendouts")
	if err != nil {
		return err
	}
	if err := setSelectValues(sendouts, "automatic_kind", kinds); err != nil {
		return err
	}
	if err := setSelectValues(sendouts, "audience", audiences); err != nil {
		return err
	}
	if err := app.Save(sendouts); err != nil {
		return err
	}
	recipients, err := app.FindCollectionByNameOrId("email_sendout_recipients")
	if err != nil {
		return err
	}
	if err := setSelectValues(recipients, "reason", reasons); err != nil {
		return err
	}
	return app.Save(recipients)
}
