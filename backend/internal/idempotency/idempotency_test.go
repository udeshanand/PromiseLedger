package idempotency

import "testing"

func TestFingerprintScopesOperationAndPayload(t *testing.T) {
	a := Fingerprint("create", []byte(`{"title":"one"}`))
	b := Fingerprint("create", []byte(`{"title":"one"}`))
	c := Fingerprint("update", []byte(`{"title":"one"}`))
	d := Fingerprint("create", []byte(`{"title":"two"}`))
	if a != b {
		t.Fatal("same operation and payload should fingerprint identically")
	}
	if a == c || a == d {
		t.Fatal("different operation or payload should change fingerprint")
	}
}
