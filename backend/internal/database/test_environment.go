package database

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

var approvedTestDatabases = map[string]bool{
	"promiseledger_test":    true,
	"promiseledger_fresh":   true,
	"promiseledger_upgrade": true,
}

// ValidateTestDatabaseURL rejects anything except the dedicated loopback test role and databases.
func ValidateTestDatabaseURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("TEST_DATABASE_URL is required")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return errors.New("TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	if u.User == nil || u.User.Username() != "promiseledger_test" {
		return errors.New("TEST_DATABASE_URL must use the dedicated promiseledger_test role")
	}
	if password, ok := u.User.Password(); !ok || password == "" {
		return errors.New("TEST_DATABASE_URL must include the dedicated test password")
	}
	host := strings.Trim(u.Hostname(), "[]")
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("TEST_DATABASE_URL must target loopback only")
	}
	if _, err := strconv.Atoi(u.Port()); err != nil {
		return errors.New("TEST_DATABASE_URL must specify an explicit local port")
	}
	if !approvedTestDatabases[strings.TrimPrefix(u.Path, "/")] {
		return fmt.Errorf("TEST_DATABASE_URL database name %q is not approved for destructive tests", strings.TrimPrefix(u.Path, "/"))
	}
	if u.RawQuery != "sslmode=disable" || u.Fragment != "" {
		return errors.New("TEST_DATABASE_URL must use only sslmode=disable and no URL fragment")
	}
	return nil
}
