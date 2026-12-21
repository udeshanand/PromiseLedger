package platform

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPhase3PostgresAmendmentMemberReadLifecycle(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	call := func(actor, method, path, key string, body any, want int) map[string]any {
		t.Helper()
		if key != "" {
			key = "r8-fixture-" + key
		}
		status, result, _ := request(actor, method, path, key, body)
		if status != want {
			t.Fatalf("%s %s: HTTP %d want %d: %v", method, path, status, want, result)
		}
		return result
	}
	created := call(client, http.MethodPost, "/api/v1/agreements", "r8-create-agreement", map[string]string{"title": "Synthetic R8", "party": "CLIENT"}, 201)
	agreement := created["id"].(string)
	base := "/api/v1/agreements/" + agreement
	revision := func() int64 { return phase3Revision(t, ctx, pool, agreement) }
	read := func(actor string) []versionView {
		t.Helper()
		result := call(actor, http.MethodGet, base+"/versions", "", nil, 200)
		raw, err := json.Marshal(result["items"])
		if err != nil {
			t.Fatal(err)
		}
		var versions []versionView
		if err := json.Unmarshal(raw, &versions); err != nil {
			t.Fatal(err)
		}
		return versions
	}
	initial := read(client)
	if len(initial) != 1 || initial[0].State != "DRAFT" || initial[0].ChangeType != "INITIAL" {
		t.Fatalf("initial read: %+v", initial)
	}
	v1 := initial[0].ID
	// Seed only the second synthetic membership; version and execution transitions use HTTP.
	if _, err := pool.Exec(ctx, `INSERT INTO public.memberships(agreement_id,user_id,party) VALUES($1,$2,'PROVIDER')`, agreement, provider); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.agreements SET state='NEGOTIATING' WHERE id=$1`, agreement); err != nil {
		t.Fatal(err)
	}
	firstDue := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	oldDue := time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	newDue := oldDue.AddDate(0, 0, 7)
	terms := []termInput{
		{StableTermKey: "DELIVERABLE-1", Description: "Synthetic design", AcceptanceCriteria: []string{"Review design"}, DueAt: &firstDue, ReviewDays: 2, PaymentDueDays: 3, AmountMinor: 800000},
		{StableTermKey: "DELIVERABLE-2", Description: "Synthetic final delivery", AcceptanceCriteria: []string{"Review final work"}, DueAt: &oldDue, ReviewDays: 2, PaymentDueDays: 3, AmountMinor: 1200000},
	}
	v1Path := base + "/versions/" + v1
	call(client, http.MethodPut, v1Path, "r8-edit", map[string]any{"expected_revision": revision(), "terms": terms}, 200)
	proposed := call(client, http.MethodPost, v1Path+"/propose", "r8-propose-initial", map[string]any{"expected_revision": revision()}, 200)
	for i, actor := range []string{client, provider} {
		call(actor, http.MethodPost, v1Path+"/approve", []string{"r8-v1-client", "r8-v1-provider"}[i], map[string]any{"agreement_id": agreement, "version_id": v1, "canonical_schema_version": 1, "content_hash": proposed["content_hash"], "expected_revision": revision()}, 200)
	}
	var first, second, evidence string
	for key, target := range map[string]*string{"DELIVERABLE-1": &first, "DELIVERABLE-2": &second} {
		if err := pool.QueryRow(ctx, `SELECT id::text FROM public.obligations WHERE agreement_id=$1 AND stable_term_key=$2`, agreement, key).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,'synthetic/r8/'||gen_random_uuid()::text,'r8-proof.txt',decode(repeat('ab',32),'hex'),8,'text/plain',$3) RETURNING id::text`, agreement, first, provider).Scan(&evidence); err != nil {
		t.Fatal(err)
	}
	submission := call(provider, http.MethodPost, "/api/v1/obligations/"+first+"/submissions", "r8-submit", map[string]any{"note": "Synthetic accepted delivery", "evidence_ids": []string{evidence}}, 201)
	call(client, http.MethodPost, "/api/v1/submissions/"+submission["id"].(string)+"/review", "r8-accept", map[string]string{"decision": "ACCEPTED"}, 200)
	payment := call(client, http.MethodPost, "/api/v1/obligations/"+first+"/payments", "r8-payment", map[string]any{"amount_minor": 800000, "currency": "INR", "reference": "Synthetic R8"}, 201)
	call(provider, http.MethodPost, "/api/v1/payments/"+payment["id"].(string)+"/confirm", "r8-confirm", map[string]string{"decision": "CONFIRM"}, 200)
	before := read(client)[0]
	updated := append([]termInput(nil), terms...)
	updated[1].DueAt = &newDue
	proposal := call(provider, http.MethodPost, base+"/amendments", "r8-amendment", map[string]any{"expected_revision": revision(), "terms": updated}, 201)
	v2, hash := proposal["id"].(string), proposal["content_hash"].(string)
	_, expectedHash, err := canonicalContent(agreement, client, provider, updated)
	if err != nil || hash != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("amendment hash mismatch: %v", err)
	}
	for _, actor := range []string{client, provider} {
		status, _, report := request(actor, http.MethodGet, base+"/report", "", nil)
		if status != 200 || !strings.Contains(report, "Version 2 · AMENDMENT · PROPOSED") || !strings.Contains(report, hash) {
			t.Fatalf("report missing proposal, HTTP %d", status)
		}
	}
	t.Log("authorized proposal persisted and both member reports contain exact V2 hash")
	checkVersions := func(v1State, v2State string, approvals int) {
		t.Helper()
		left, right := read(client), read(provider)
		if len(left) != 2 || !reflect.DeepEqual(left, right) {
			t.Fatalf("member version reads: CLIENT=%d PROVIDER=%d, want two identical versions", len(left), len(right))
		}
		old, next := left[0], left[1]
		if old.ID != v1 || old.ChangeType != "INITIAL" || old.State != v1State ||
			!reflect.DeepEqual(old.Terms, before.Terms) || !reflect.DeepEqual(old.ContentHash, before.ContentHash) ||
			!reflect.DeepEqual(old.Approvals, before.Approvals) || next.ID != v2 || next.ChangeType != "AMENDMENT" ||
			next.VersionNo != 2 || next.ParentID == nil || *next.ParentID != v1 || next.AuthorID != provider ||
			next.State != v2State || next.ContentHash == nil || *next.ContentHash != hash ||
			!reflect.DeepEqual(next.Terms, updated) || len(next.Approvals) != approvals {
			t.Fatalf("unexpected lifecycle version read: %+v", left)
		}
		if approvals == 1 && next.Approvals[0] != client || approvals == 2 && !reflect.DeepEqual(next.Approvals, before.Approvals) {
			t.Fatalf("unexpected approving members: %v", next.Approvals)
		}
	}
	checkVersions("ACTIVE", "PROPOSED", 0)
	call(outsider, http.MethodGet, base+"/versions", "", nil, 404)
	approval := func(rev int64, digest string) map[string]any {
		return map[string]any{"expected_revision": rev, "content_hash": digest}
	}
	approvePath := "/api/v1/amendments/" + v2 + "/approve"
	snapshot := func() string {
		t.Helper()
		var result string
		if err := pool.QueryRow(ctx, `SELECT jsonb_build_object(
            'agreement',(SELECT to_jsonb(a) FROM public.agreements a WHERE id=$1),
            'versions',(SELECT jsonb_agg(to_jsonb(v) ORDER BY version_no) FROM public.versions v WHERE agreement_id=$1),
            'terms',(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM public.terms t WHERE agreement_id=$1),
            'approvals',(SELECT jsonb_agg(to_jsonb(a) ORDER BY version_id,user_id) FROM public.approvals a WHERE agreement_id=$1),
            'obligations',(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM public.obligations o WHERE agreement_id=$1),
            'submissions',(SELECT jsonb_agg(to_jsonb(s) ORDER BY id) FROM public.submissions s WHERE agreement_id=$1),
            'evidence',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM public.evidence e WHERE agreement_id=$1),
            'payments',(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM public.payments p WHERE agreement_id=$1),
            'events',(SELECT jsonb_agg(to_jsonb(e) ORDER BY sequence_no) FROM public.audit_events e WHERE agreement_id=$1),
            'keys',(SELECT jsonb_agg(to_jsonb(k) ORDER BY actor_id,operation,key) FROM public.idempotency_keys k WHERE actor_id IN ($2,$3,$4))
        )::text`, agreement, client, provider, outsider).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	beforeDenied := snapshot()
	preRevision := revision()
	call(client, http.MethodPost, base+"/amendments", "r8-duplicate-proposal", map[string]any{"expected_revision": preRevision, "terms": updated}, 409)
	call(outsider, http.MethodPost, approvePath, "r8-outsider-approve", approval(preRevision, hash), 404)
	call(client, http.MethodPost, approvePath, "r8-stale-approve", approval(preRevision-1, hash), 409)
	call(client, http.MethodPost, approvePath, "r8-wrong-hash", approval(preRevision, strings.Repeat("00", 32)), 409)
	call(client, http.MethodPost, "/api/v1/amendments/"+v1+"/approve", "r8-wrong-version", approval(preRevision, hash), 404)
	call(client, http.MethodPost, v1Path+"/approve", "r8-initial-reapprove", map[string]any{"agreement_id": agreement, "version_id": v1, "canonical_schema_version": 1, "content_hash": proposed["content_hash"], "expected_revision": preRevision}, 409)
	if snapshot() != beforeDenied {
		t.Fatal("rejected operations changed the persisted agreement or history")
	}
	checkVersions("ACTIVE", "PROPOSED", 0)
	call(client, http.MethodPost, approvePath, "r8-first-approve", approval(revision(), hash), 200)
	checkVersions("ACTIVE", "PROPOSED", 1)
	if detail := call(provider, http.MethodGet, base, "", nil, 200); detail["active_version_id"] != v1 {
		t.Fatal("unilateral approval replaced V1")
	}
	call(provider, http.MethodPost, approvePath, "r8-final-approve", approval(revision(), hash), 200)
	checkVersions("SUPERSEDED", "ACTIVE", 2)
	if detail := call(client, http.MethodGet, base, "", nil, 200); detail["active_version_id"] != v2 {
		t.Fatal("bilateral approval did not activate V2")
	}
	finalRevision := revision()
	beforeDenied = snapshot()
	call(client, http.MethodPost, approvePath, "r8-repeat-approve", approval(finalRevision, hash), 409)
	if snapshot() != beforeDenied {
		t.Fatal("repeat approval changed the persisted agreement or history")
	}
	var valid bool
	if err := pool.QueryRow(ctx, `SELECT
        (SELECT count(*) FROM public.obligations WHERE agreement_id=$1)=2
        AND EXISTS(SELECT 1 FROM public.obligations o JOIN public.terms t ON t.id=o.term_id
            WHERE o.id=$2 AND o.state='ACCEPTED' AND t.version_id=$4 AND t.amount_minor=800000)
        AND EXISTS(SELECT 1 FROM public.obligations o JOIN public.terms t ON t.id=o.term_id
            WHERE o.id=$3 AND o.state='PENDING' AND t.version_id=$5 AND t.due_at=$6 AND t.amount_minor=1200000)
        AND EXISTS(SELECT 1 FROM public.evidence WHERE id=$7 AND obligation_id=$2 AND submission_id=$8)
        AND EXISTS(SELECT 1 FROM public.payments WHERE id=$9 AND obligation_id=$2 AND state='CONFIRMED' AND amount_minor=800000)
        AND (SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action='amendment.proposed')=1
        AND (SELECT count(*) FROM public.audit_events WHERE agreement_id=$1 AND action='amendment.approved')=2`,
		agreement, first, second, v1, v2, newDue, evidence, submission["id"], payment["id"]).Scan(&valid); err != nil || !valid {
		t.Fatalf("amendment history/settlement reconciliation failed: %v", err)
	}
	third := call(provider, http.MethodPost, base+"/amendments", "r8-next-amendment", map[string]any{"expected_revision": revision(), "terms": updated}, 201)
	withdrawPath := "/api/v1/amendments/" + third["id"].(string) + "/withdraw"
	call(client, http.MethodPost, withdrawPath, "r8-wrong-withdraw", nil, 403)
	call(provider, http.MethodPost, withdrawPath, "r8-withdraw", nil, 200)
	versions := read(client)
	if len(versions) != 3 || versions[0].State != "SUPERSEDED" || versions[1].State != "ACTIVE" || versions[2].State != "WITHDRAWN" || !reflect.DeepEqual(versions, read(provider)) {
		t.Fatalf("historical version ordering or state incorrect: %+v", versions)
	}
	// A withdrawn amendment must not block another proposal, and an activated
	// amendment must remain in history when a later amendment supersedes it.
	laterDue := newDue.AddDate(0, 0, 7)
	laterTerms := append([]termInput(nil), updated...)
	laterTerms[1].DueAt = &laterDue
	fourth := call(provider, http.MethodPost, base+"/amendments", "r8-later-amendment", map[string]any{"expected_revision": revision(), "terms": laterTerms}, 201)
	fourthPath := "/api/v1/amendments/" + fourth["id"].(string) + "/approve"
	call(client, http.MethodPost, fourthPath, "r8-later-client", approval(revision(), fourth["content_hash"].(string)), 200)
	call(provider, http.MethodPost, fourthPath, "r8-later-provider", approval(revision(), fourth["content_hash"].(string)), 200)
	final := read(client)
	if len(final) != 4 || final[0].State != "SUPERSEDED" || final[1].State != "SUPERSEDED" ||
		final[2].State != "WITHDRAWN" || final[3].State != "ACTIVE" || final[3].ParentID == nil || *final[3].ParentID != v2 ||
		!reflect.DeepEqual(final[1].ContentHash, versions[1].ContentHash) || !reflect.DeepEqual(final[1].Terms, updated) ||
		!reflect.DeepEqual(final, read(provider)) {
		t.Fatalf("later activation did not preserve ordered amendment history: %+v", final)
	}
}
