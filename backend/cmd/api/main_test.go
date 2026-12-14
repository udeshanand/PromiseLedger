package main

import "testing"

func TestValidateMigrationTarget(t *testing.T) {
	url := "postgres://owner:synthetic@db.example.test:5432/postgres?sslmode=require"
	for _, test := range []struct {
		name, raw, host, port, db, user string
		valid                           bool
	}{
		{"exact target", url, "db.example.test", "5432", "postgres", "owner", true},
		{"missing migration URL", "", "db.example.test", "5432", "postgres", "owner", false},
		{"missing expected host", url, "", "5432", "postgres", "owner", false},
		{"wrong host", url, "other.example.test", "5432", "postgres", "owner", false},
		{"wrong port", url, "db.example.test", "6543", "postgres", "owner", false},
		{"wrong database", url, "db.example.test", "5432", "other", "owner", false},
		{"wrong user", url, "db.example.test", "5432", "postgres", "other", false},
		{"fallback host", "postgres://owner:synthetic@db.example.test:5432,other.example.test:5432/postgres?sslmode=require", "db.example.test", "5432", "postgres", "owner", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateMigrationTarget(test.raw, test.host, test.port, test.db, test.user)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v error=%v", test.valid, err)
			}
		})
	}
}
