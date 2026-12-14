package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestPhase3MigrationSchemaAndReplay(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not configured; Phase 3 migration check skipped")
	}
	if err := ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("replaying migrations should be a no-op: %v", err)
	}
	var ledgerCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.schema_migrations`).Scan(&ledgerCount); err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 5 {
		t.Fatalf("migration ledger has %d rows, want 5", ledgerCount)
	}
	var domainTables int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name=ANY($1)`, []string{"profiles", "agreements", "memberships", "invitations", "versions", "terms", "approvals", "obligations", "submissions", "evidence", "payments", "correction_approvals", "documents", "disputes", "audit_events", "idempotency_keys", "closure_votes"}).Scan(&domainTables); err != nil {
		t.Fatal(err)
	}
	if domainTables != 17 {
		t.Fatalf("domain table count=%d want=17", domainTables)
	}
	for version, name := range map[string]string{
		"0001_foundation":           "migrations/0001_foundation.sql",
		"0002_phase3_closure_votes": "migrations/0002_phase3_closure_votes.sql",
		"0003_phase4b_private_ai":   "migrations/0003_phase4b_private_ai.sql",
		"0004_phase4c_byok":         "migrations/0004_phase4c_byok.sql",
		"0005_restricted_runtime":   "migrations/0005_restricted_runtime.sql",
	} {
		body, err := migrationFiles.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		var actual string
		if err := pool.QueryRow(ctx, `SELECT checksum FROM public.schema_migrations WHERE version=$1`, version).Scan(&actual); err != nil {
			t.Fatal(err)
		}
		if actual != hex.EncodeToString(sum[:]) {
			t.Fatalf("migration %s checksum mismatch", version)
		}
	}
	checks := map[string]string{
		"closure_votes table":          `SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name='closure_votes')`,
		"closure_votes RLS":            `SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid='public.closure_votes'::regclass`,
		"closure member policy":        `SELECT EXISTS(SELECT 1 FROM pg_policies WHERE schemaname='public' AND tablename='closure_votes' AND policyname='closure_votes_member')`,
		"closure immutability trigger": `SELECT EXISTS(SELECT 1 FROM pg_trigger WHERE tgrelid='public.closure_votes'::regclass AND tgname='closure_votes_immutable' AND NOT tgisinternal)`,
		"evidence obligation column":   `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='evidence' AND column_name='obligation_id')`,
		"evidence obligation FK":       `SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.evidence'::regclass AND conname='evidence_agreement_obligation_fk' AND contype='f')`,
		"evidence obligation index":    `SELECT EXISTS(SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname='evidence_obligation_idx')`,
		"closure primary key":          `SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='public.closure_votes'::regclass AND contype='p')`,
		"closure foreign keys":         `SELECT count(*)=2 FROM pg_constraint WHERE conrelid='public.closure_votes'::regclass AND contype='f'`,
	}
	for name, query := range checks {
		var present bool
		if err := pool.QueryRow(ctx, query).Scan(&present); err != nil || !present {
			t.Errorf("%s missing or invalid (present=%v, err=%v)", name, present, err)
		}
	}
}

func TestFreshDatabaseMigrationSequence(t *testing.T) {
	if os.Getenv("TEST_MIGRATION_SCENARIO") != "fresh" {
		t.Skip("set TEST_MIGRATION_SCENARIO=fresh to run the isolated fresh-install scenario")
	}
	url := os.Getenv("TEST_DATABASE_URL")
	if err := ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var existing int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema='public'`).Scan(&existing); err != nil {
		t.Fatal(err)
	}
	if existing != 0 {
		t.Fatalf("fresh-install scenario requires an empty dedicated database, found %d public tables", existing)
	}
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("fresh migration sequence: %v", err)
	}
	var ledger int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.schema_migrations`).Scan(&ledger); err != nil || ledger != 5 {
		t.Fatalf("fresh migration ledger rows=%d want=5 err=%v", ledger, err)
	}
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("replay fresh migrations: %v", err)
	}
}

func TestPhase2DataSurvivesPhase3Upgrade(t *testing.T) {
	if os.Getenv("TEST_MIGRATION_SCENARIO") != "upgrade" {
		t.Skip("set TEST_MIGRATION_SCENARIO=upgrade to run the isolated Phase 2 upgrade scenario")
	}
	url := os.Getenv("TEST_DATABASE_URL")
	if err := ValidateTestDatabaseURL(url); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var existing int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema='public'`).Scan(&existing); err != nil {
		t.Fatal(err)
	}
	if existing != 0 {
		t.Fatalf("upgrade scenario requires an empty dedicated database, found %d public tables", existing)
	}
	body, err := migrationFiles.ReadFile("migrations/0001_foundation.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(ctx, string(body)); err == nil {
		sum := sha256.Sum256(body)
		_, err = tx.Exec(ctx, `CREATE TABLE public.schema_migrations (version text PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO public.schema_migrations(version,checksum) VALUES('0001_foundation',$1)`, hex.EncodeToString(sum[:]))
		}
	}
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	const client = "123e4567-e89b-12d3-a456-426614174001"
	const provider = "123e4567-e89b-12d3-a456-426614174002"
	const agreement = "123e4567-e89b-12d3-a456-426614174003"
	const version = "123e4567-e89b-12d3-a456-426614174004"
	const term = "123e4567-e89b-12d3-a456-426614174005"
	const obligation = "123e4567-e89b-12d3-a456-426614174006"
	hash := make([]byte, 32)
	for i := range hash {
		hash[i] = 0xab
	}
	fixture, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO public.profiles(id,display_name) VALUES($1,'Synthetic Client'),($2,'Synthetic Provider')`, []any{client, provider}},
		{`INSERT INTO public.agreements(id,created_by,title,state,revision) VALUES($1,$2,'Synthetic Phase 2 Upgrade','DRAFT',5)`, []any{agreement, client}},
		{`INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT'),($1,$3,'PROVIDER')`, []any{agreement, client, provider}},
		{`INSERT INTO public.versions(id,agreement_id,version_no,change_type,state,canonical_json,author_id) VALUES($1,$2,1,'INITIAL','DRAFT','{"title":"Synthetic Phase 2 Upgrade"}',$3)`, []any{version, agreement, client}},
		{`INSERT INTO public.terms(id,agreement_id,version_id,stable_term_key,description,amount_minor) VALUES($1,$2,$3,'milestone','Synthetic accepted work',12500000)`, []any{term, agreement, version}},
		{`UPDATE public.versions SET state='PROPOSED',content_hash=$2,proposed_at=now() WHERE id=$1`, []any{version, hash}},
		{`INSERT INTO public.approvals(agreement_id,version_id,user_id,content_hash) VALUES($1,$2,$3,$4),($1,$2,$5,$4)`, []any{agreement, version, client, hash, provider}},
		{`UPDATE public.versions SET state='ACTIVE' WHERE id=$1`, []any{version}},
		{`UPDATE public.agreements SET state='ACTIVE',active_version_id=$2 WHERE id=$1`, []any{agreement, version}},
		{`INSERT INTO public.obligations(id,agreement_id,term_id,stable_term_key,state,accepted_at) VALUES($1,$2,$3,'milestone','ACCEPTED',now())`, []any{obligation, agreement, term}},
		{`INSERT INTO public.audit_events(agreement_id,sequence_no,actor_id,action,entity_type,request_id,metadata_json,event_hash) VALUES($1,1,$2,'phase2.fixture','agreement','upgrade-fixture','{"source":"synthetic"}',decode(repeat('ab',32),'hex'))`, []any{agreement, client}},
	}
	for i, statement := range statements {
		if _, err := fixture.Exec(ctx, statement.query, statement.args...); err != nil {
			_ = fixture.Rollback(ctx)
			t.Fatalf("seed representative Phase 2 data: %v", err)
		}
		if i == 4 || i == 6 {
			if err := fixture.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			fixture, err = pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := fixture.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	baseline := map[string]int{"profiles": 2, "agreements": 1, "memberships": 2, "versions": 1, "terms": 1, "approvals": 2, "obligations": 1, "audit_events": 1}
	for table, want := range baseline {
		var got int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.`+pgx.Identifier{table}.Sanitize()).Scan(&got); err != nil || got != want {
			t.Fatalf("baseline %s count=%d want=%d err=%v", table, got, want, err)
		}
	}
	prior := fstest.MapFS{}
	for _, name := range []string{"0001_foundation.sql", "0002_phase3_closure_votes.sql", "0003_phase4b_private_ai.sql"} {
		path := "migrations/" + name
		body, err := migrationFiles.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		prior[path] = &fstest.MapFile{Data: body}
	}
	if err := runMigrations(ctx, pool, prior); err != nil {
		t.Fatalf("apply migrations through 0003: %v", err)
	}
	// Model Supabase default grants before checking the effective browser privileges.
	if _, err := pool.Exec(ctx, `DO $$ BEGIN
		IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='anon') THEN CREATE ROLE anon NOLOGIN; END IF;
		IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='authenticated') THEN CREATE ROLE authenticated NOLOGIN; END IF;
		IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='service_role') THEN CREATE ROLE service_role NOLOGIN; END IF;
		END $$;
		ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO anon, authenticated;
		ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT EXECUTE ON FUNCTIONS TO anon, authenticated, service_role`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.user_ai_preferences(user_id,provider) VALUES($1,'ollama')`, client); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.ai_execution_runs(id,agreement_id,requester_id,operation,idempotency_key,model,source_sha256,source_start,schema_version,status)
		VALUES(gen_random_uuid(),$1,$2,'generate','upgrade-fixture','qwen2.5:3b',repeat('a',64),0,1,'admitted')`, agreement, client); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("apply Phase 4C and production migrations on top of 0003: %v", err)
	}
	var preserved bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.user_ai_preferences WHERE user_id=$1 AND provider='ollama')
		AND EXISTS(SELECT 1 FROM public.ai_execution_runs WHERE agreement_id=$2 AND requester_id=$1 AND provider='ollama' AND model='qwen2.5:3b')`,
		client, agreement).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("Phase 4B preferences and runs preserved=%v err=%v", preserved, err)
	}
	for _, role := range []string{"anon", "authenticated"} {
		for _, table := range []string{"public.agreement_ai_consents", "public.user_ai_dispatch_limits"} {
			var access bool
			if err := pool.QueryRow(ctx, `SELECT has_table_privilege($1,$2,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER')
				OR has_any_column_privilege($1,$2,'SELECT,INSERT,UPDATE,REFERENCES')`, role, table).Scan(&access); err != nil || access {
				t.Fatalf("unexpected effective access for %s to %s: access=%v err=%v", role, table, access, err)
			}
		}
	}
	for _, role := range []string{"anon", "authenticated", "service_role", "promiseledger_app"} {
		for _, name := range []string{"public.lock_invitation_for_redemption(bytea,text)", "public.lock_agreement_membership(uuid,boolean)", "public.report_participants(uuid)"} {
			var access bool
			if err := pool.QueryRow(ctx, `SELECT has_function_privilege($1,$2,'EXECUTE')`, role, name).Scan(&access); err != nil || access != (role == "promiseledger_app") {
				t.Fatalf("unexpected effective access for %s to %s: access=%v err=%v", role, name, access, err)
			}
		}
	}
	for table, want := range baseline {
		var got int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.`+pgx.Identifier{table}.Sanitize()).Scan(&got); err != nil || got != want {
			t.Fatalf("after upgrade %s count=%d want=%d err=%v", table, got, want, err)
		}
	}
	var preservedState string
	var preservedHash []byte
	if err := pool.QueryRow(ctx, `SELECT a.state, v.content_hash FROM public.agreements a JOIN public.versions v ON v.agreement_id=a.id AND v.id=a.active_version_id WHERE a.id=$1`, agreement).Scan(&preservedState, &preservedHash); err != nil {
		t.Fatal(err)
	}
	if preservedState != "ACTIVE" || string(preservedHash) != string(hash) {
		t.Fatalf("active agreement state/hash changed during upgrade: %s/%x", preservedState, preservedHash)
	}
}
