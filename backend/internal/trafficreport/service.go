package trafficreport

import (
	"context"
	"log"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/sendouts"
)

const (
	checkInterval = 30 * time.Second
	// sendGrace covers a restart around the send time. Anything later waits for
	// the next day.
	sendGrace = 5 * time.Minute
)

// Notifier wakes the Sendout worker after rows are queued.
type Notifier interface{ Notify() }

type Service struct {
	app         core.App
	notifier    Notifier
	frontendURL string
}

func New(app core.App, notifier Notifier, frontendURL string) *Service {
	return &Service{app: app, notifier: notifier, frontendURL: frontendURL}
}

func (s *Service) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()
		for {
			if err := s.Tick(time.Now().UTC()); err != nil {
				log.Printf("[traffic-report] %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// Tick queues the report when its send time has come. Queueing and moving the
// next send share one transaction, so a failure is retried on the next tick
// and a success is never repeated.
func (s *Service) Tick(now time.Time) error {
	queued := false
	err := s.app.RunInTransaction(func(tx core.App) error {
		settings, err := Load(tx)
		if err != nil {
			return err
		}
		due := settings.GetDateTime("next_send_at").Time()
		if !settings.GetBool("enabled") || now.Before(due) {
			return nil
		}
		if err := scheduleNext(settings, now); err != nil {
			return err
		}
		if now.Sub(due) > sendGrace {
			log.Printf("[traffic-report] skipped the report due at %s", due.Format(time.RFC3339))
			return tx.Save(settings)
		}
		queued, err = s.queueDue(tx, settings, due, now)
		if err != nil {
			return err
		}
		return tx.Save(settings)
	})
	if err == nil && queued {
		s.notifier.Notify()
	}
	return err
}

// queueDue switches the report off instead when nobody can receive it.
func (s *Service) queueDue(tx core.App, settings *core.Record, due, now time.Time) (bool, error) {
	recipients, err := eligibleRecipients(tx, settings)
	if err != nil {
		return false, err
	}
	if len(recipients) == 0 {
		log.Printf("[traffic-report] disabled: no recipient is an active and verified admin")
		settings.Set("enabled", false)
		settings.Set("next_send_at", "")
		settings.Set("auto_disabled_at", now)
		return false, nil
	}
	draft, err := s.draft(tx, settings.GetString("language"), settings.GetString("time_zone"), due)
	if err != nil {
		return false, err
	}
	draft.Audience = sendouts.AudienceAdmins
	_, err = sendouts.Create(tx, draft, recipients, nil, now)
	return err == nil, err
}

// SendTest queues a report over the latest 24 whole hours to one admin without
// touching the stored settings.
func (s *Service) SendTest(admin *core.Record, language, timeZone string, now time.Time) (*core.Record, error) {
	if !slices.Contains(sendouts.Languages, language) {
		return nil, ErrInvalidLanguage
	}
	if !sendouts.EligibleAdmin(admin) {
		return nil, ErrInvalidRecipient
	}
	draft, err := s.draft(s.app, language, timeZone, now)
	if err != nil {
		return nil, err
	}
	draft.Audience = sendouts.AudienceSingle
	sendout, err := sendouts.Create(s.app, draft, []*core.Record{admin}, admin, now)
	if err != nil {
		return nil, err
	}
	s.notifier.Notify()
	return sendout, nil
}

func (s *Service) draft(app core.App, language, timeZone string, end time.Time) (sendouts.Draft, error) {
	location, err := loadLocation(timeZone)
	if err != nil {
		return sendouts.Draft{}, err
	}
	data, err := build(app, end)
	if err != nil {
		return sendouts.Draft{}, err
	}
	rendered, err := render(data, language, location, app.Settings().Meta.AppName, s.frontendURL)
	if err != nil {
		return sendouts.Draft{}, err
	}
	return sendouts.Draft{
		Subject:       rendered.Subject,
		HTML:          rendered.HTML,
		Text:          rendered.Text,
		Language:      language,
		Source:        sendouts.SourceAutomatic,
		AutomaticKind: sendouts.KindDailyTrafficReport,
	}, nil
}
