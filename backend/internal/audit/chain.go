package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/promiseledger/promiseledger/backend/internal/canonical"
)

type Event struct {
	AgreementID string
	ActorID     string
	Action      string
	EntityType  string
	EntityID    *string
	RequestID   string
	Metadata    map[string]any
	OccurredAt  time.Time
}
type Payload struct {
	SchemaVersion uint16         `json:"schema_version"`
	AgreementID   string         `json:"agreement_id"`
	ActorID       string         `json:"actor_id"`
	Action        string         `json:"action"`
	EntityType    string         `json:"entity_type"`
	EntityID      *string        `json:"entity_id"`
	RequestID     string         `json:"request_id"`
	OccurredAt    string         `json:"occurred_at"`
	PreviousHash  string         `json:"previous_hash"`
	Metadata      map[string]any `json:"metadata"`
}

func HashPayload(payload Payload) ([32]byte, []byte, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return [32]byte{}, nil, errors.New("audit payload is not serializable")
	}
	digest, canonicalBytes, err := canonical.Hash(encoded)
	if err != nil {
		return [32]byte{}, nil, err
	}
	return digest, canonicalBytes, nil
}

// Append requires the caller to already be inside the transaction for the
// corresponding domain mutation. The agreement row lock serializes chain appends.
func Append(ctx context.Context, tx pgx.Tx, event Event) (int64, [32]byte, error) {
	if event.AgreementID == "" || event.ActorID == "" || event.Action == "" || event.RequestID == "" {
		return 0, [32]byte{}, errors.New("audit event is missing required fields")
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	} else {
		event.OccurredAt = event.OccurredAt.UTC()
	}
	// PostgreSQL timestamptz stores microseconds; hash the value that survives storage.
	event.OccurredAt = event.OccurredAt.Truncate(time.Microsecond)
	var actorIsMember bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM public.memberships WHERE agreement_id=$1 AND user_id=$2)", event.AgreementID, event.ActorID).Scan(&actorIsMember); err != nil {
		return 0, [32]byte{}, err
	}
	if !actorIsMember {
		return 0, [32]byte{}, errors.New("audit actor is not a current agreement member")
	}
	var lockedAgreementID string
	if err := tx.QueryRow(ctx, "SELECT id::text FROM public.agreements WHERE id=$1 FOR UPDATE", event.AgreementID).Scan(&lockedAgreementID); err != nil {
		return 0, [32]byte{}, err
	}
	var sequence int64
	var prev []byte
	err := tx.QueryRow(ctx, "SELECT sequence_no,event_hash FROM public.audit_events WHERE agreement_id=$1 ORDER BY sequence_no DESC LIMIT 1", event.AgreementID).Scan(&sequence, &prev)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, [32]byte{}, err
	}
	if err == nil {
		sequence++
	} else {
		sequence = 1
	}
	prevHex := ""
	if len(prev) > 0 {
		prevHex = hex.EncodeToString(prev)
	}
	payload := Payload{SchemaVersion: 1, AgreementID: event.AgreementID, ActorID: event.ActorID, Action: event.Action, EntityType: event.EntityType, EntityID: event.EntityID, RequestID: event.RequestID, OccurredAt: event.OccurredAt.Format(time.RFC3339Nano), PreviousHash: prevHex, Metadata: event.Metadata}
	digest, _, err := HashPayload(payload)
	if err != nil {
		return 0, [32]byte{}, err
	}
	var metadata []byte
	if event.Metadata == nil {
		metadata = []byte("{}")
	} else {
		metadata, err = json.Marshal(event.Metadata)
		if err != nil {
			return 0, [32]byte{}, errors.New("audit metadata is not serializable")
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.audit_events(agreement_id,sequence_no,actor_id,action,entity_type,entity_id,request_id,payload_schema_version,metadata_json,occurred_at,prev_hash,event_hash) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8::jsonb,$9,$10,$11)`, event.AgreementID, sequence, event.ActorID, event.Action, event.EntityType, event.EntityID, event.RequestID, metadata, event.OccurredAt, nullableBytes(prev), digest[:])
	if err != nil {
		return 0, [32]byte{}, err
	}
	return sequence, digest, nil
}

func nullableBytes(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func VerifyChain(rows []Payload, hashes [][32]byte) error {
	if len(rows) != len(hashes) {
		return errors.New("audit row and hash counts differ")
	}
	var previous [32]byte
	for i, payload := range rows {
		wantPrevious := ""
		if i > 0 {
			wantPrevious = hex.EncodeToString(previous[:])
		}
		if payload.PreviousHash != wantPrevious {
			return errors.New("audit previous hash mismatch")
		}
		got, _, err := HashPayload(payload)
		if err != nil {
			return err
		}
		if got != hashes[i] {
			return errors.New("audit event hash mismatch")
		}
		previous = got
	}
	return nil
}

func Digest(data []byte) [32]byte { return sha256.Sum256(data) }
