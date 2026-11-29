package audit

import (
	"encoding/hex"
	"testing"
	"time"
)

func TestHashPayloadAndVerifyChain(t *testing.T) {
	first := Payload{SchemaVersion: 1, AgreementID: "a", ActorID: "u", Action: "created", EntityType: "agreement", RequestID: "r1", OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).Format(time.RFC3339Nano), Metadata: map[string]any{"source": "test"}}
	h1, _, err := HashPayload(first)
	if err != nil {
		t.Fatal(err)
	}
	second := Payload{SchemaVersion: 1, AgreementID: "a", ActorID: "u", Action: "updated", EntityType: "agreement", RequestID: "r2", OccurredAt: time.Date(2026, 1, 2, 3, 5, 5, 0, time.UTC).Format(time.RFC3339Nano), PreviousHash: hex.EncodeToString(h1[:]), Metadata: map[string]any{"revision": float64(2)}}
	h2, _, err := HashPayload(second)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyChain([]Payload{first, second}, [][32]byte{h1, h2}); err != nil {
		t.Fatal(err)
	}
	second.Action = "tampered"
	if err := VerifyChain([]Payload{first, second}, [][32]byte{h1, h2}); err == nil {
		t.Fatal("tampered event verified")
	}
}

func TestAuditHashChangesWithPreviousEvent(t *testing.T) {
	p := Payload{SchemaVersion: 1, AgreementID: "a", ActorID: "u", Action: "created", EntityType: "agreement", RequestID: "r", OccurredAt: time.Now().UTC().Format(time.RFC3339Nano), Metadata: map[string]any{}}
	a, _, err := HashPayload(p)
	if err != nil {
		t.Fatal(err)
	}
	p.PreviousHash = "aa"
	b, _, err := HashPayload(p)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("previous hash did not bind event")
	}
}
