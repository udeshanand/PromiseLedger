package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrConflict = errors.New("idempotency key was reused with a different request")

type Result struct {
	Metadata json.RawMessage
	Replayed bool
}
type Execute func(context.Context) (json.RawMessage, error)

// CleanupExpired deletes a bounded batch of expired keys. Run it in a
// transaction using the actor-scoped application role or a maintenance role
// with explicit permission; SKIP LOCKED avoids blocking active replays.
func CleanupExpired(ctx context.Context, tx pgx.Tx, batchSize int) (int64, error) {
	if tx == nil || batchSize < 1 || batchSize > 1000 {
		return 0, errors.New("invalid idempotency cleanup request")
	}
	tag, err := tx.Exec(ctx, `WITH expired AS (
		SELECT actor_id,operation,key FROM public.idempotency_keys
		WHERE expires_at<=now() ORDER BY expires_at LIMIT $1 FOR UPDATE SKIP LOCKED
	) DELETE FROM public.idempotency_keys k USING expired e
	WHERE k.actor_id=e.actor_id AND k.operation=e.operation AND k.key=e.key`, batchSize)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func Fingerprint(operation string, request []byte) [32]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("promiseledger-idempotency-v1\x00"))
	_, _ = h.Write([]byte(operation))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(request)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Run reserves the scoped key, executes work in the caller's transaction, and
// stores only caller-sanitized JSON response metadata for 24 hours.
func Run(ctx context.Context, tx pgx.Tx, actorID, operation, key string, request []byte, execute Execute) (Result, error) {
	if actorID == "" || operation == "" || key == "" || len(key) < 8 || len(key) > 200 || execute == nil {
		return Result{}, errors.New("invalid idempotency request")
	}
	fingerprint := Fingerprint(operation, request)
	var insertedFingerprint []byte
	err := tx.QueryRow(ctx, `INSERT INTO public.idempotency_keys(actor_id,operation,key,request_fingerprint,sanitized_response_metadata,created_at,expires_at) VALUES($1,$2,$3,$4,'{}'::jsonb,now(),now()+interval '24 hours') ON CONFLICT(actor_id,operation,key) DO NOTHING RETURNING request_fingerprint`, actorID, operation, key, fingerprint[:]).Scan(&insertedFingerprint)
	if err == nil {
		metadata, err := execute(ctx)
		if err != nil {
			return Result{}, err
		}
		if len(metadata) == 0 {
			metadata = []byte("{}")
		}
		if !validMetadata(metadata) {
			return Result{}, errors.New("idempotency response metadata must be a JSON object")
		}
		_, err = tx.Exec(ctx, `UPDATE public.idempotency_keys SET sanitized_response_metadata=$4::jsonb WHERE actor_id=$1 AND operation=$2 AND key=$3`, actorID, operation, key, metadata)
		if err != nil {
			return Result{}, err
		}
		return Result{Metadata: metadata}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Result{}, fmt.Errorf("reserve idempotency key: %w", err)
	}
	var existingFingerprint []byte
	var metadata []byte
	var expired bool
	err = tx.QueryRow(ctx, `SELECT request_fingerprint,sanitized_response_metadata,expires_at<=now() FROM public.idempotency_keys WHERE actor_id=$1 AND operation=$2 AND key=$3 FOR UPDATE`, actorID, operation, key).Scan(&existingFingerprint, &metadata, &expired)
	if err != nil {
		return Result{}, err
	}
	if expired {
		if _, err = tx.Exec(ctx, `DELETE FROM public.idempotency_keys WHERE actor_id=$1 AND operation=$2 AND key=$3`, actorID, operation, key); err != nil {
			return Result{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO public.idempotency_keys(actor_id,operation,key,request_fingerprint,sanitized_response_metadata,created_at,expires_at) VALUES($1,$2,$3,$4,'{}'::jsonb,now(),now()+interval '24 hours')`, actorID, operation, key, fingerprint[:])
		if err != nil {
			return Result{}, err
		}
		metadata, err = execute(ctx)
		if err != nil {
			return Result{}, err
		}
		if len(metadata) == 0 {
			metadata = []byte("{}")
		}
		if !validMetadata(metadata) {
			return Result{}, errors.New("idempotency response metadata must be a JSON object")
		}
		_, err = tx.Exec(ctx, `UPDATE public.idempotency_keys SET sanitized_response_metadata=$4::jsonb WHERE actor_id=$1 AND operation=$2 AND key=$3`, actorID, operation, key, metadata)
		if err != nil {
			return Result{}, err
		}
		return Result{Metadata: metadata}, nil
	}
	if len(existingFingerprint) != len(fingerprint) || subtle.ConstantTimeCompare(existingFingerprint, fingerprint[:]) != 1 {
		return Result{}, ErrConflict
	}
	return Result{Metadata: append(json.RawMessage(nil), metadata...), Replayed: true}, nil
}

func validMetadata(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return false
	}
	var object map[string]json.RawMessage
	return json.Unmarshal(trimmed, &object) == nil && object != nil
}
