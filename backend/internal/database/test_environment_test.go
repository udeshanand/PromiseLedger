package database

import "testing"

func TestValidateTestDatabaseURLFailsClosed(t *testing.T) {
	valid := "postgres://promiseledger_test:test-only@127.0.0.1:55432/promiseledger_test?sslmode=disable"
	if err := ValidateTestDatabaseURL(valid); err != nil {
		t.Fatalf("valid isolated URL rejected: %v", err)
	}
	for _, invalid := range []string{
		"",
		"postgres://promiseledger_test:test-only@db.example.test:55432/promiseledger_test?sslmode=disable",
		"postgres://promiseledger_test:test-only@127.0.0.1:55432/postgres?sslmode=disable",
		"postgres://postgres:secret@127.0.0.1:55432/promiseledger_test?sslmode=disable",
		"postgres://promiseledger_test:test-only@127.0.0.1:55432/promiseledger_test?sslmode=require",
		"postgres://promiseledger_test:test-only@localhost:55432/promiseledger_test,promiseledger_fresh?sslmode=disable",
	} {
		if err := ValidateTestDatabaseURL(invalid); err == nil {
			t.Errorf("unsafe test database URL accepted: %q", invalid)
		}
	}
}
