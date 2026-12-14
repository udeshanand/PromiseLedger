package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestFoundationMigrationIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; PostgreSQL migration integration check skipped")
	}
	if err := ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("apply foundation migration: %v", err)
	}
	var tables int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('profiles','agreements','memberships','invitations','versions','terms','approvals','obligations','payments','evidence','audit_events','idempotency_keys')`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 12 {
		t.Fatalf("expected 12 foundational tables, got %d", tables)
	}
	var rlsEnabled bool
	if err := pool.QueryRow(ctx, `SELECT relrowsecurity FROM pg_class WHERE oid='public.agreements'::regclass`).Scan(&rlsEnabled); err != nil {
		t.Fatal(err)
	}
	if !rlsEnabled {
		t.Fatal("agreement row-level security is not enabled")
	}
}

func TestBackendRoleRLSIsolation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; PostgreSQL RLS integration check skipped")
	}
	if err := ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var userA, userB, userC, agreementA, agreementB string
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&userA); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&userB); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&userC); err != nil {
		t.Fatal(err)
	}
	setup, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := setup.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic A') RETURNING id::text`, userA).Scan(&agreementA); err != nil {
		_ = setup.Rollback(ctx)
		t.Fatal(err)
	}
	if err := setup.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic B') RETURNING id::text`, userC).Scan(&agreementB); err != nil {
		_ = setup.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := setup.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT'),($1,$3,'PROVIDER'),($4,$5,'CLIENT')`, agreementA, userA, userB, agreementB, userC); err != nil {
		_ = setup.Rollback(ctx)
		t.Fatal(err)
	}
	if err := setup.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE promiseledger_app`); err != nil {
		t.Fatalf("could not set backend role: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id',$1,true)`, userA); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.agreements`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("backend role saw %d agreements, want 1", count)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.memberships WHERE agreement_id=$1`, agreementA).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("backend role saw %d memberships for its agreement, want both parties", count)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.memberships WHERE agreement_id=$1`, agreementB).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("backend role saw %d memberships for another agreement", count)
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.profiles WHERE id=$1`, userB).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("profile RLS exposed another user")
	}
	var bypass bool
	if err := tx.QueryRow(ctx, `SELECT rolbypassrls FROM pg_roles WHERE rolname='promiseledger_app'`).Scan(&bypass); err != nil {
		t.Fatal(err)
	}
	if bypass {
		t.Fatal("backend database role must not bypass RLS")
	}
	for _, role := range []string{"anon", "authenticated"} {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname=$1)`, role).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			continue
		}
		var permitted bool
		if err := tx.QueryRow(ctx, `SELECT has_table_privilege($1,'public.agreements','SELECT')`, role).Scan(&permitted); err != nil {
			t.Fatal(err)
		}
		if permitted {
			t.Fatalf("browser role %s can directly read agreements", role)
		}
	}
	if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
		t.Fatal(err)
	}
}
