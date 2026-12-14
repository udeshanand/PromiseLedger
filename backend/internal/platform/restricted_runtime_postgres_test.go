package platform

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

func applicationTestPool(t *testing.T, owner *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_RUNTIME_DATABASE_URL")
	if dsn == "" {
		return owner
	}
	if err := database.ValidateTestDatabaseURL(os.Getenv("TEST_DATABASE_URL")); err != nil {
		t.Fatal(err)
	}
	target, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid isolated runtime DSN")
	}
	conn, want := target.ConnConfig, owner.Config().ConnConfig
	if conn.Host != "127.0.0.1" || conn.Host != want.Host || conn.Port != want.Port || conn.Database != want.Database ||
		conn.User != "promiseledger_runtime" || len(conn.Fallbacks) != 0 || conn.TLSConfig != nil {
		t.Fatal("restricted tests must use the same isolated Docker database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runtime, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)
	if err := database.VerifyRuntime(ctx, runtime); err != nil {
		t.Fatal(err)
	}
	return runtime
}

func TestRestrictedRuntimeAdministrativeOperationsDenied(t *testing.T) {
	if os.Getenv("TEST_RUNTIME_DATABASE_URL") == "" {
		t.Skip("isolated restricted runtime rehearsal is opt-in")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if err := database.ValidateTestDatabaseURL(dsn); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	owner, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	pool := applicationTestPool(t, owner)
	for _, statement := range []string{
		"CREATE TABLE public.runtime_must_not_create (id int)",
		"ALTER TABLE public.agreements DISABLE ROW LEVEL SECURITY",
		"TRUNCATE public.user_ai_preferences",
		"UPDATE public.memberships SET user_id=user_id WHERE false",
		"UPDATE public.approvals SET content_hash=content_hash WHERE false",
		"SET ROLE promiseledger_test",
	} {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, statement)
		_ = tx.Rollback(ctx)
		var postgresErr *pgconn.PgError
		if !errors.As(err, &postgresErr) || postgresErr.Code != "42501" {
			t.Fatalf("expected insufficient privileges on %s; got %v", statement, err)
		}
	}
	var visible int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM public.agreements").Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("runtime without an actor saw %d agreements; error %v", visible, err)
	}
}
