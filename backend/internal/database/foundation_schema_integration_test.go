package database

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/audit"
	"github.com/promiseledger/promiseledger/backend/internal/idempotency"
)

type foundationFixture struct {
	agreementID  string
	clientID     string
	providerID   string
	obligationID string
	versionID    string
}

func openIntegrationPool(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	connectionString := os.Getenv("TEST_DATABASE_URL")
	if connectionString == "" {
		t.Skip("TEST_DATABASE_URL is not configured; PostgreSQL integration check skipped")
	}
	if err := ValidateTestDatabaseURL(connectionString); err != nil {
		t.Fatalf("unsafe TEST_DATABASE_URL: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	pool, err := NewPool(ctx, connectionString)
	if err != nil {
		t.Fatalf("connect to dedicated TEST_DATABASE_URL: %v", err)
	}
	if err := RunMigrations(ctx, pool); err != nil {
		pool.Close()
		t.Fatalf("apply foundation migration: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool, ctx
}

func seedFoundationFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool) foundationFixture {
	t.Helper()
	var f foundationFixture
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&f.clientID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&f.providerID); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic Phase 1 integration fixture') RETURNING id::text`, f.clientID).Scan(&f.agreementID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT'),($1,$3,'PROVIDER')`, f.agreementID, f.clientID, f.providerID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.versions(agreement_id,version_no,change_type,author_id) VALUES($1,1,'INITIAL',$2) RETURNING id::text`, f.agreementID, f.clientID).Scan(&f.versionID); err != nil {
		t.Fatal(err)
	}
	var termID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.terms(agreement_id,version_id,stable_term_key,description,amount_minor,currency) VALUES($1,$2,'milestone-1','Synthetic milestone',10000,'INR') RETURNING id::text`, f.agreementID, f.versionID).Scan(&termID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.versions SET state='PROPOSED',canonical_json='{"terms":[]}'::jsonb,content_hash=decode(repeat('ab',32),'hex'),proposed_at=now() WHERE id=$1`, f.versionID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.obligations(agreement_id,term_id,stable_term_key) VALUES($1,$2,'milestone-1') RETURNING id::text`, f.agreementID, termID).Scan(&f.obligationID); err != nil {
		t.Fatal(err)
	}
	return f
}

func actorTransaction(ctx context.Context, pool *pgxpool.Pool, actorID string) (pgx.Tx, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE promiseledger_app`); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id',$1,true)`, actorID); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	return tx, nil
}

func TestPaymentGuardEnforcesRolesCorrectionAndConfirmedCap(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	f := seedFoundationFixture(t, ctx, pool)
	var firstID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.payments(agreement_id,obligation_id,reported_by,amount_minor,currency) VALUES($1,$2,$3,6000,'INR') RETURNING id::text`, f.agreementID, f.obligationID, f.clientID).Scan(&firstID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.payments SET state='CONFIRMED',confirmed_by=$2,confirmed_at=now() WHERE id=$1`, firstID, f.providerID); err != nil {
		t.Fatal(err)
	}
	var secondID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.payments(agreement_id,obligation_id,reported_by,amount_minor,currency) VALUES($1,$2,$3,5000,'INR') RETURNING id::text`, f.agreementID, f.obligationID, f.clientID).Scan(&secondID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.payments SET state='CONFIRMED',confirmed_by=$2,confirmed_at=now() WHERE id=$1`, secondID, f.providerID); err == nil {
		t.Fatal("confirmed total above obligation amount was accepted")
	}
	var pending string
	if err := pool.QueryRow(ctx, `INSERT INTO public.payments(agreement_id,obligation_id,reported_by,amount_minor,currency) VALUES($1,$2,$3,1000,'INR') RETURNING id::text`, f.agreementID, f.obligationID, f.clientID).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.payments SET state='DISPUTED',disputed_by=$2,disputed_at=now() WHERE id=$1`, pending, f.providerID); err != nil {
		t.Fatal(err)
	}
	var replacement string
	if err := pool.QueryRow(ctx, `INSERT INTO public.payments(agreement_id,obligation_id,reported_by,amount_minor,currency,state,replacement_of_payment_id,correction_request_hash) VALUES($1,$2,$3,1000,'INR','PENDING_CORRECTION_APPROVAL',$4,decode(repeat('cd',32),'hex')) RETURNING id::text`, f.agreementID, f.obligationID, f.clientID, pending).Scan(&replacement); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.correction_approvals(agreement_id,payment_id,user_id,request_hash) VALUES($1,$2,$3,decode(repeat('cd',32),'hex')),($1,$2,$4,decode(repeat('cd',32),'hex'))`, f.agreementID, replacement, f.clientID, f.providerID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.payments SET state='REPORTED' WHERE id=$1`, replacement); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.terms SET description='rewritten' WHERE version_id=$1`, f.versionID); err == nil {
		t.Fatal("proposed version terms were mutable")
	}
}

func TestAgreementMembershipCompositeUniquenessAndRollback(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	var clientID, providerID, otherID, agreementID, otherAgreementID string
	for _, target := range []*string{&clientID, &providerID, &otherID} {
		if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic membership fixture') RETURNING id::text`, clientID).Scan(&agreementID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT')`, agreementID, clientID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT')`, agreementID, providerID); err == nil {
		t.Fatal("duplicate party role was accepted")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreementID, clientID); err == nil {
		t.Fatal("duplicate agreement membership by user was accepted")
	}

	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic other agreement') RETURNING id::text`, otherID).Scan(&otherAgreementID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT')`, otherAgreementID, otherID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.invitations(agreement_id,intended_email,party,created_by,token_digest,expires_at) VALUES($1,'synthetic@example.invalid','PROVIDER',$2,decode(repeat('ab',32),'hex'),now()+interval '1 hour')`, agreementID, otherID); err == nil {
		t.Fatal("cross-agreement invitation creator was accepted")
	}

	var rollbackUser string
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&rollbackUser); err != nil {
		t.Fatal(err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var rolledBackAgreement string
	if err := tx.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'rolled back fixture') RETURNING id::text`, rollbackUser).Scan(&rolledBackAgreement); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT')`, rolledBackAgreement, rollbackUser); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.agreements WHERE id=$1)`, rolledBackAgreement).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("rolled back agreement remained visible")
	}
}

func TestConcurrentMembershipRoleUniqueness(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	var clientID, providerA, providerB, agreementID string
	for _, target := range []*string{&clientID, &providerA, &providerB} {
		if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	setup, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := setup.QueryRow(ctx, `INSERT INTO public.agreements(created_by,title) VALUES($1,'synthetic concurrent membership fixture') RETURNING id::text`, clientID).Scan(&agreementID); err != nil {
		_ = setup.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := setup.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'CLIENT')`, agreementID, clientID); err != nil {
		_ = setup.Rollback(ctx)
		t.Fatal(err)
	}
	if err := setup.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	first, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := pool.Begin(ctx)
	if err != nil {
		_ = first.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := first.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreementID, providerA); err != nil {
		_ = first.Rollback(ctx)
		_ = second.Rollback(ctx)
		t.Fatal(err)
	}
	secondInsert := make(chan error, 1)
	go func() {
		_, err := second.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreementID, providerB)
		secondInsert <- err
	}()
	time.Sleep(75 * time.Millisecond)
	if err := first.Commit(ctx); err != nil {
		_ = second.Rollback(ctx)
		t.Fatal(err)
	}
	if err := <-secondInsert; err == nil {
		_ = second.Rollback(ctx)
		t.Fatal("concurrent duplicate party role was accepted")
	}
	if err := second.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
		t.Fatal(err)
	}
}

func TestIdempotencyReplayConflictAndConcurrentReservation(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	f := seedFoundationFixture(t, ctx, pool)
	var calls atomic.Int32
	run := func(tx pgx.Tx, request []byte, pause time.Duration) (idempotency.Result, error) {
		return idempotency.Run(ctx, tx, f.clientID, "create-agreement", "same-request-key-0001", request, func(context.Context) (json.RawMessage, error) {
			calls.Add(1)
			if pause > 0 {
				time.Sleep(pause)
			}
			return json.RawMessage(`{"resource_id":"fixture"}`), nil
		})
	}
	tx, err := actorTransaction(ctx, pool, f.clientID)
	if err != nil {
		t.Fatal(err)
	}
	first, err := run(tx, []byte(`{"title":"same"}`), 0)
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err = actorTransaction(ctx, pool, f.clientID)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := run(tx, []byte(`{"title":"same"}`), 0)
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	var firstBody, replayBody map[string]any
	if json.Unmarshal(first.Metadata, &firstBody) != nil || json.Unmarshal(replayed.Metadata, &replayBody) != nil || !reflect.DeepEqual(firstBody, replayBody) || !replayed.Replayed {
		_ = tx.Rollback(ctx)
		t.Fatalf("unexpected replay: %+v", replayed)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err = actorTransaction(ctx, pool, f.clientID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := run(tx, []byte(`{"title":"different"}`), 0); !errors.Is(err, idempotency.ErrConflict) {
		_ = tx.Rollback(ctx)
		t.Fatalf("expected conflict, got %v", err)
	}
	_ = tx.Rollback(ctx)
	if calls.Load() != 1 {
		t.Fatalf("callback executed %d times, want once", calls.Load())
	}

	// A new key is exercised concurrently so the database's unique reservation serializes the retry.
	var actorID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.profiles(id) VALUES(gen_random_uuid()) RETURNING id::text`).Scan(&actorID); err != nil {
		t.Fatal(err)
	}
	var concurrentCalls atomic.Int32
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tx, err := actorTransaction(ctx, pool, actorID)
			if err != nil {
				errs <- err
				return
			}
			_, err = idempotency.Run(ctx, tx, actorID, "concurrent-op", "concurrent-key-0001", []byte(`{"x":1}`), func(context.Context) (json.RawMessage, error) {
				concurrentCalls.Add(1)
				time.Sleep(75 * time.Millisecond)
				return json.RawMessage(`{"ok":true}`), nil
			})
			if err != nil {
				_ = tx.Rollback(ctx)
				errs <- err
				return
			}
			errs <- tx.Commit(ctx)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if concurrentCalls.Load() != 1 {
		t.Fatalf("concurrent callback ran %d times, want once", concurrentCalls.Load())
	}
	cleanupTx, err := actorTransaction(ctx, pool, actorID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cleanupTx.Exec(ctx, `INSERT INTO public.idempotency_keys(actor_id,operation,key,request_fingerprint,sanitized_response_metadata,created_at,expires_at) VALUES($1,'expired-op','expired-key-0001',decode(repeat('ef',32),'hex'),'{}'::jsonb,now()-interval '48 hours',now()-interval '24 hours')`, actorID); err != nil {
		_ = cleanupTx.Rollback(ctx)
		t.Fatal(err)
	}
	removed, err := idempotency.CleanupExpired(ctx, cleanupTx, 50)
	if err != nil {
		_ = cleanupTx.Rollback(ctx)
		t.Fatal(err)
	}
	if removed != 1 {
		_ = cleanupTx.Rollback(ctx)
		t.Fatalf("cleanup removed %d expired records, want one", removed)
	}
	if err := cleanupTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestAuditConcurrentAppendSerializesChain(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	f := seedFoundationFixture(t, ctx, pool)
	var wg sync.WaitGroup
	sequences := make(chan int64, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			tx, err := actorTransaction(ctx, pool, f.clientID)
			if err != nil {
				errs <- err
				return
			}
			requestID := fmt.Sprintf("synthetic-request-%d", n)
			seq, _, err := audit.Append(ctx, tx, audit.Event{AgreementID: f.agreementID, ActorID: f.clientID, Action: "integration.test", EntityType: "agreement", RequestID: requestID, Metadata: map[string]any{"fixture": true}})
			if err != nil {
				_ = tx.Rollback(ctx)
				errs <- err
				return
			}
			if err := tx.Commit(ctx); err != nil {
				errs <- err
				return
			}
			sequences <- seq
		}(i)
	}
	wg.Wait()
	close(errs)
	close(sequences)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var got []int64
	for seq := range sequences {
		got = append(got, seq)
	}
	if len(got) != 2 || got[0]+got[1] != 3 {
		t.Fatalf("unexpected concurrent audit sequences: %v", got)
	}
	rows, err := pool.Query(ctx, `SELECT agreement_id::text,actor_id::text,action,entity_type,entity_id::text,request_id,payload_schema_version,metadata_json::text,occurred_at,prev_hash,event_hash FROM public.audit_events WHERE agreement_id=$1 ORDER BY sequence_no`, f.agreementID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var payloads []audit.Payload
	var hashes [][32]byte
	for rows.Next() {
		var p audit.Payload
		var entityID *string
		var version uint16
		var metadata string
		var occurredAt time.Time
		var prev, hash []byte
		if err := rows.Scan(&p.AgreementID, &p.ActorID, &p.Action, &p.EntityType, &entityID, &p.RequestID, &version, &metadata, &occurredAt, &prev, &hash); err != nil {
			t.Fatal(err)
		}
		p.EntityID = entityID
		p.SchemaVersion = version
		p.OccurredAt = occurredAt.UTC().Format(time.RFC3339Nano)
		if err := json.Unmarshal([]byte(metadata), &p.Metadata); err != nil {
			t.Fatal(err)
		}
		if len(prev) > 0 {
			p.PreviousHash = hex.EncodeToString(prev)
		}
		var digest [32]byte
		copy(digest[:], hash)
		payloads = append(payloads, p)
		hashes = append(hashes, digest)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if err := audit.VerifyChain(payloads, hashes); err != nil {
		t.Fatalf("concurrent audit chain did not verify: %v", err)
	}
}
