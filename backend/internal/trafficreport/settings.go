package trafficreport

import (
	"errors"
	"slices"
	"time"

	// The runtime image has no zoneinfo files.
	_ "time/tzdata"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/sendouts"
)

const collectionName = "daily_traffic_report"

var (
	ErrInvalidLanguage  = errors.New("language must be en or zh-cn")
	ErrInvalidSendHour  = errors.New("send_hour must be between 0 and 23")
	ErrInvalidTimeZone  = errors.New("time_zone must be an IANA time zone")
	ErrInvalidRecipient = errors.New("recipients must be active and verified admins")
	ErrNoRecipient      = errors.New("choose at least one active and verified admin")
	ErrIncomplete       = errors.New("language and time_zone are required before enabling")
)

// Change holds the settings to replace; nil fields keep their value.
type Change struct {
	Enabled      *bool
	Language     *string
	SendHour     *int
	TimeZone     *string
	RecipientIDs *[]string
}

// Load returns the only settings row.
func Load(app core.App) (*core.Record, error) {
	return app.FindFirstRecordByFilter(collectionName, "")
}

// Update validates and stores a change. The next send moves only when the
// report is switched on or its schedule changes.
func Update(app core.App, change Change, now time.Time) (*core.Record, error) {
	var saved *core.Record
	err := app.RunInTransaction(func(tx core.App) error {
		settings, err := Load(tx)
		if err != nil {
			return err
		}
		if err := applyRecipients(tx, settings, change.RecipientIDs); err != nil {
			return err
		}
		scheduleChanged, err := applySchedule(settings, change)
		if err != nil {
			return err
		}
		if err := applyEnabled(tx, settings, change.Enabled, scheduleChanged, now); err != nil {
			return err
		}
		saved = settings
		return tx.Save(settings)
	})
	return saved, err
}

// applyRecipients lets a stored recipient stay after losing eligibility, but
// only eligible admins can be added.
func applyRecipients(app core.App, settings *core.Record, ids *[]string) error {
	if ids == nil {
		return nil
	}
	current := settings.GetStringSlice("recipients")
	for _, id := range *ids {
		if slices.Contains(current, id) {
			continue
		}
		user, err := app.FindRecordById("users", id)
		if err != nil || !sendouts.EligibleAdmin(user) {
			return ErrInvalidRecipient
		}
	}
	settings.Set("recipients", *ids)
	return nil
}

func applySchedule(settings *core.Record, change Change) (bool, error) {
	if change.Language != nil {
		if !slices.Contains(sendouts.Languages, *change.Language) {
			return false, ErrInvalidLanguage
		}
		settings.Set("language", *change.Language)
	}
	hour, zone := settings.GetInt("send_hour"), settings.GetString("time_zone")
	if change.SendHour != nil {
		if *change.SendHour < 0 || *change.SendHour > 23 {
			return false, ErrInvalidSendHour
		}
		settings.Set("send_hour", *change.SendHour)
	}
	if change.TimeZone != nil {
		if _, err := loadLocation(*change.TimeZone); err != nil {
			return false, err
		}
		settings.Set("time_zone", *change.TimeZone)
	}
	return hour != settings.GetInt("send_hour") || zone != settings.GetString("time_zone"), nil
}

func applyEnabled(app core.App, settings *core.Record, enabled *bool, scheduleChanged bool, now time.Time) error {
	wasEnabled := settings.GetBool("enabled")
	if enabled != nil {
		settings.Set("enabled", *enabled)
	}
	if !settings.GetBool("enabled") {
		settings.Set("next_send_at", "")
		return nil
	}
	if settings.GetString("language") == "" || settings.GetString("time_zone") == "" {
		return ErrIncomplete
	}
	recipients, err := eligibleRecipients(app, settings)
	if err != nil {
		return err
	}
	if len(recipients) == 0 {
		return ErrNoRecipient
	}
	if wasEnabled && !scheduleChanged {
		return nil
	}
	settings.Set("auto_disabled_at", "")
	return scheduleNext(settings, now)
}

func scheduleNext(settings *core.Record, now time.Time) error {
	location, err := loadLocation(settings.GetString("time_zone"))
	if err != nil {
		return err
	}
	settings.Set("next_send_at", nextSendAt(now, settings.GetInt("send_hour"), location))
	return nil
}

// nextSendAt returns the first occurrence of the local hour after now.
func nextSendAt(now time.Time, hour int, location *time.Location) time.Time {
	local := now.In(location)
	next := time.Date(local.Year(), local.Month(), local.Day(), hour, 0, 0, 0, location)
	if !next.After(now) {
		next = time.Date(local.Year(), local.Month(), local.Day()+1, hour, 0, 0, 0, location)
	}
	return next.UTC()
}

// loadLocation rejects the two names Go accepts that are not IANA zones.
func loadLocation(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, ErrInvalidTimeZone
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, ErrInvalidTimeZone
	}
	return location, nil
}

func eligibleRecipients(app core.App, settings *core.Record) ([]*core.Record, error) {
	users, err := app.FindRecordsByIds("users", settings.GetStringSlice("recipients"))
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(users, func(user *core.Record) bool { return !sendouts.EligibleAdmin(user) }), nil
}
