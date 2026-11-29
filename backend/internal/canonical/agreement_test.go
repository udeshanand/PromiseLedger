package canonical

import (
	"bytes"
	"testing"
)

func TestCanonicalizeEquivalentJSON(t *testing.T) {
	left := []byte(`{"z":[1,2,{"b":true,"a":null}],"name":"Cafe\u0301","amount_minor":50000}`)
	right := []byte(`{"amount_minor":50000,"name":"Café","z":[1.0,2,{"a":null,"b":true}]}`)
	a, err := Canonicalize(left)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Canonicalize(right)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("canonical forms differ:\n%s\n%s", a, b)
	}
	d1, _, err := Hash(left)
	if err != nil {
		t.Fatal(err)
	}
	d2, _, err := Hash(right)
	if err != nil {
		t.Fatal(err)
	}
	if d1 != d2 {
		t.Fatal("equivalent payload hashes differ")
	}
}

func TestCanonicalizePreservesArrayOrderAndContentChanges(t *testing.T) {
	a, _, err := Hash([]byte(`{"terms":["one","two"]}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := Hash([]byte(`{"terms":["two","one"]}`))
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := Hash([]byte(`{"terms":["one","three"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a == c || b == c {
		t.Fatal("changed array content/order did not change hash")
	}
}

func TestCanonicalizeRejectsInvalidAmbiguousAndUnsafeInput(t *testing.T) {
	for _, input := range []string{`{`, `[]`, `{"a":1,"a":2}`, `{"e\u0301":1,"é":2}`, `{"amount_minor":9007199254740992}`} {
		if _, err := Canonicalize([]byte(input)); err == nil {
			t.Errorf("expected rejection for %s", input)
		}
	}
}
