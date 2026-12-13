package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Allow passkey_sessions to hold the challenge of a Passkey Confirmation that
// follows a correct password.
func init() {
	m.Register(func(app core.App) error {
		return setPasskeySessionKinds(app, "login", "registration", "sensitive_field_reveal", "password_confirmation")
	}, func(app core.App) error {
		if _, err := app.DB().NewQuery("DELETE FROM passkey_sessions WHERE kind = 'password_confirmation'").Execute(); err != nil {
			return err
		}
		return setPasskeySessionKinds(app, "login", "registration", "sensitive_field_reveal")
	})
}

func setPasskeySessionKinds(app core.App, kinds ...string) error {
	sessions, err := app.FindCollectionByNameOrId("passkey_sessions")
	if err != nil {
		return err
	}
	kind, ok := sessions.Fields.GetByName("kind").(*core.SelectField)
	if !ok {
		return fmt.Errorf("passkey_sessions.kind is not a select field")
	}
	kind.Values = kinds
	return app.Save(sessions)
}
