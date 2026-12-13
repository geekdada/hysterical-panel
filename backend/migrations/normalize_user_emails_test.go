package migrations_test

import (
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const normalizeUserEmailsMigration = "1730000041_normalize_user_emails.go"

func TestNormalizeUserEmailsMigration(t *testing.T) {
	app := migratedApp(t)
	runner := migrationRunnerThrough(t, app, normalizeUserEmailsMigration)
	if _, err := runner.Down(1); err != nil {
		t.Fatalf("revert migration: %v", err)
	}

	mixed := seedMigrationUser(t, app, "Tangxiangyi0627@gmail.com")
	padded := seedMigrationUser(t, app, "Alice@Example.COM")
	if _, err := app.DB().NewQuery("UPDATE users SET email = {:email} WHERE id = {:id}").Bind(dbx.Params{
		"email": "  Alice@Example.COM  ",
		"id":    padded.Id,
	}).Execute(); err != nil {
		t.Fatalf("seed padded email: %v", err)
	}
	clean := seedMigrationUser(t, app, "already-clean@example.com")
	originalTokenKey := mixed.TokenKey()

	if _, err := runner.Up(); err != nil {
		t.Fatalf("apply migration: %v", err)
	}

	cases := []struct {
		id   string
		want string
	}{
		{mixed.Id, "tangxiangyi0627@gmail.com"},
		{padded.Id, "alice@example.com"},
		{clean.Id, "already-clean@example.com"},
	}
	for _, tc := range cases {
		rec, err := app.FindRecordById("users", tc.id)
		if err != nil {
			t.Fatalf("find user %s: %v", tc.id, err)
		}
		if got := rec.Email(); got != tc.want {
			t.Fatalf("user %s email = %q, want %q", tc.id, got, tc.want)
		}
	}

	reloadedMixed, err := app.FindRecordById("users", mixed.Id)
	if err != nil {
		t.Fatalf("reload mixed user: %v", err)
	}
	if reloadedMixed.TokenKey() != originalTokenKey {
		t.Fatal("migration rotated tokenKey and invalidated existing sessions")
	}

	// Case-insensitive lookup keeps working when migrated users sign in with their old casing.
	found, err := app.FindAuthRecordByEmail("users", "Tangxiangyi0627@gmail.com")
	if err != nil || found.Id != mixed.Id {
		t.Fatalf("FindAuthRecordByEmail with original casing: rec=%v err=%v", found, err)
	}

	// The NOCASE unique index rejects case-only duplicates at the database layer.
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	dup := core.NewRecord(users)
	dup.SetEmail("TANGXIANGYI0627@gmail.com")
	dup.SetPassword("password12345")
	dup.Set("role", "user")
	dup.Set("status", "active")
	if err := app.Save(dup); err == nil {
		t.Fatal("expected NOCASE unique index to reject case-only duplicate email")
	}
}

func TestNormalizeUserEmailsMigrationFailsOnCaseCollision(t *testing.T) {
	app := migratedApp(t)
	runner := migrationRunnerThrough(t, app, normalizeUserEmailsMigration)
	if _, err := runner.Down(1); err != nil {
		t.Fatalf("revert migration: %v", err)
	}

	first := seedMigrationUser(t, app, "Conflict@Example.com")
	second := seedMigrationUser(t, app, "conflict@example.com")

	_, err := runner.Up()
	if err == nil {
		t.Fatal("expected migration to fail when two users collide after normalization")
	}
	if !strings.Contains(err.Error(), first.Id) || !strings.Contains(err.Error(), second.Id) {
		t.Fatalf("error %q should mention conflicting user IDs %s and %s", err.Error(), first.Id, second.Id)
	}
}

func seedMigrationUser(t *testing.T, app core.App, email string) *core.Record {
	t.Helper()
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	user := core.NewRecord(users)
	user.SetEmail(email)
	user.SetPassword("password12345")
	user.Set("role", "user")
	user.Set("status", "active")
	if err := app.Save(user); err != nil {
		t.Fatalf("save user %q: %v", email, err)
	}
	return user
}
