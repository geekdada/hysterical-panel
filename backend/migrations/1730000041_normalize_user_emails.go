package migrations

import (
	"fmt"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/dbutils"
)

// Normalize existing user emails (trim + lowercase) and make the users email
// unique index case-insensitive so existing users can keep signing in regardless
// of input casing.
func init() {
	m.Register(normalizeExistingUserEmails, func(app core.App) error {
		// Normalized emails stay valid after rollback; only restore the index.
		return setUsersEmailIndexCollation(app, "")
	})
}

type userEmailRow struct {
	ID    string `db:"id"`
	Email string `db:"email"`
}

type userEmailUpdate struct {
	id         string
	normalized string
}

func normalizeExistingUserEmails(app core.App) error {
	var rows []userEmailRow
	if err := app.DB().NewQuery("SELECT id, email FROM users ORDER BY created ASC, id ASC").All(&rows); err != nil {
		return err
	}

	updates, err := planUserEmailNormalizations(rows)
	if err != nil {
		return err
	}
	for _, u := range updates {
		_, err := app.DB().NewQuery("UPDATE users SET email = {:email} WHERE id = {:id}").Bind(dbx.Params{
			"email": u.normalized,
			"id":    u.id,
		}).Execute()
		if err != nil {
			return fmt.Errorf("normalize email for user %s: %w", u.id, err)
		}
	}

	return setUsersEmailIndexCollation(app, "nocase")
}

func planUserEmailNormalizations(rows []userEmailRow) ([]userEmailUpdate, error) {
	seen := make(map[string]userEmailRow, len(rows))
	var updates []userEmailUpdate
	for _, row := range rows {
		normalized := strings.ToLower(strings.TrimSpace(row.Email))
		if normalized != "" {
			if prev, dup := seen[normalized]; dup {
				return nil, fmt.Errorf("cannot normalize user emails: %q (user %s) conflicts with %q (user %s)", row.Email, row.ID, prev.Email, prev.ID)
			}
			seen[normalized] = row
		}
		if row.Email != normalized {
			updates = append(updates, userEmailUpdate{id: row.ID, normalized: normalized})
		}
	}
	return updates, nil
}

func setUsersEmailIndexCollation(app core.App, collate string) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	emailIndex, ok := dbutils.FindSingleColumnUniqueIndex(users.Indexes, core.FieldNameEmail)
	if !ok || strings.EqualFold(emailIndex.Columns[0].Collate, collate) {
		return nil
	}
	emailIndex.Columns[0].Collate = collate
	users.RemoveIndex(emailIndex.IndexName)
	users.Indexes = append(users.Indexes, emailIndex.Build())
	return app.Save(users)
}
