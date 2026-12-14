package platform

import (
	"github.com/promiseledger/promiseledger/backend/internal/audit"
	"net/http"
	"strings"
	"testing"
)

func TestPhase3PostgresAmendmentPreservesEvidenceAndPaymentHistory(t *testing.T) {
	for _, history := range []string{"evidence", "payment"} {
		for _, amendment := range []string{"remove", "change"} {
			t.Run(history+"/"+amendment, func(t *testing.T) {
				ctx, pool, request := phase3PostgresHarness(t)
				client, provider, _ := phase3PostgresUsers(t, ctx, pool)
				agreement, originalVersion, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
				var historicalID string
				if history == "evidence" {
					err := pool.QueryRow(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,'synthetic/history/'||gen_random_uuid()::text,'history.txt',decode(repeat('ab',32),'hex'),42,'text/plain',$3) RETURNING id::text`, agreement, obligation, provider).Scan(&historicalID)
					if err != nil {
						t.Fatal(err)
					}
				} else {
					if _, err := pool.Exec(ctx, `UPDATE public.obligations SET state='ACCEPTED',accepted_at=now() WHERE id=$1`, obligation); err != nil {
						t.Fatal(err)
					}
					status, payment, _ := request(client, http.MethodPost, "/api/v1/obligations/"+obligation+"/payments", "history-payment-report", map[string]any{"amount_minor": 25000, "currency": "INR", "reference": "synthetic historical payment"})
					if status != http.StatusCreated {
						t.Fatalf("payment report status=%d response=%v", status, payment)
					}
					historicalID = payment["id"].(string)
					status, _, _ = request(provider, http.MethodPost, "/api/v1/payments/"+historicalID+"/confirm", "history-payment-confirm", map[string]any{"decision": "CONFIRM"})
					if status != http.StatusOK {
						t.Fatalf("payment confirm status=%d", status)
					}
				}
				terms := []map[string]any{{"stable_term_key": "delivery", "description": "Changed historical delivery", "acceptance_criteria": []string{"New check"}, "amount_minor": 62500}}
				if amendment == "remove" {
					terms = []map[string]any{{"stable_term_key": "followup", "description": "New independent work", "acceptance_criteria": []string{"Check"}, "amount_minor": 12500}}
				}
				status, proposal, _ := request(client, http.MethodPost, "/api/v1/agreements/"+agreement+"/amendments", "history-proposal-001", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": terms})
				if status != http.StatusCreated {
					t.Fatalf("proposal status=%d response=%v", status, proposal)
				}
				proposedVersion, hash := proposal["id"].(string), proposal["content_hash"].(string)
				status, _, _ = request(client, http.MethodPost, "/api/v1/amendments/"+proposedVersion+"/approve", "history-first-approval", map[string]any{"content_hash": hash, "expected_revision": phase3Revision(t, ctx, pool, agreement)})
				if status != http.StatusOK {
					t.Fatalf("first approval status=%d", status)
				}
				var priorTerm, priorState, priorDescription, priorVersion string
				var priorApprovalCount, priorEventCount int
				if err := pool.QueryRow(ctx, `SELECT o.term_id::text,o.state,t.description,a.active_version_id::text,(SELECT count(*) FROM public.approvals WHERE version_id=$3),(SELECT count(*) FROM public.audit_events WHERE agreement_id=$1) FROM public.obligations o JOIN public.terms t ON t.id=o.term_id JOIN public.agreements a ON a.id=o.agreement_id WHERE o.agreement_id=$1 AND o.id=$2`, agreement, obligation, proposedVersion).Scan(&priorTerm, &priorState, &priorDescription, &priorVersion, &priorApprovalCount, &priorEventCount); err != nil {
					t.Fatal(err)
				}
				if priorVersion != originalVersion || priorApprovalCount != 1 {
					t.Fatalf("invalid pre-activation state version=%s approvals=%d", priorVersion, priorApprovalCount)
				}
				status, _, _ = request(provider, http.MethodPost, "/api/v1/amendments/"+proposedVersion+"/approve", "history-final-approval", map[string]any{"content_hash": hash, "expected_revision": phase3Revision(t, ctx, pool, agreement)})
				var term, state, description, activeVersion, proposalState string
				var approvals, events, historyCount int
				query := `SELECT count(*) FROM public.evidence WHERE id=$1 AND agreement_id=$2 AND obligation_id=$3`
				if history == "payment" {
					query = `SELECT count(*) FROM public.payments WHERE id=$1 AND agreement_id=$2 AND obligation_id=$3 AND amount_minor=25000 AND state='CONFIRMED'`
				}
				if err := pool.QueryRow(ctx, query, historicalID, agreement, obligation).Scan(&historyCount); err != nil {
					t.Fatal(err)
				}
				if err := pool.QueryRow(ctx, `SELECT o.term_id::text,o.state,t.description,a.active_version_id::text,v.state,(SELECT count(*) FROM public.approvals WHERE version_id=$3),(SELECT count(*) FROM public.audit_events WHERE agreement_id=$1) FROM public.obligations o JOIN public.terms t ON t.id=o.term_id JOIN public.agreements a ON a.id=o.agreement_id JOIN public.versions v ON v.id=$3 WHERE o.agreement_id=$1 AND o.id=$2`, agreement, obligation, proposedVersion).Scan(&term, &state, &description, &activeVersion, &proposalState, &approvals, &events); err != nil {
					t.Fatal(err)
				}
				if historyCount != 1 || term != priorTerm || state != priorState || description != priorDescription {
					t.Fatalf("history changed: linked rows=%d term=%s state=%s description=%q", historyCount, term, state, description)
				}
				if amendment == "change" {
					if status != http.StatusConflict || activeVersion != originalVersion || proposalState != "PROPOSED" || approvals != priorApprovalCount || events != priorEventCount {
						t.Fatalf("failed activation was not atomic: status=%d active=%s proposal=%s approvals=%d events=%d", status, activeVersion, proposalState, approvals, events)
					}
				} else if status != http.StatusOK || activeVersion != proposedVersion || proposalState != "ACTIVE" || approvals != 2 || events != priorEventCount+1 {
					t.Fatalf("historical removal activation status=%d active=%s proposal=%s approvals=%d events=%d", status, activeVersion, proposalState, approvals, events)
				}
			})
		}
	}
}

func TestPhase3PostgresReportReconcilesPersistedHistoryAndOmitsPrivateFields(t *testing.T) {
	ctx, pool, request := phase3PostgresHarness(t)
	client, provider, outsider := phase3PostgresUsers(t, ctx, pool)
	agreement, originalVersion, obligation := phase3ActiveFixture(t, ctx, pool, client, provider)
	if _, err := pool.Exec(ctx, `UPDATE public.profiles SET display_name=CASE id WHEN $1 THEN 'Client <PRIVATE>' ELSE 'Provider & Partner' END WHERE id IN ($1,$2)`, client, provider); err != nil {
		t.Fatal(err)
	}
	post := func(actor, path, key string, body any, want int) map[string]any {
		t.Helper()
		status, result, _ := request(actor, http.MethodPost, path, key, body)
		if status != want {
			t.Fatalf("POST %s status=%d want=%d response=%v", path, status, want, result)
		}
		return result
	}
	first := post(provider, "/api/v1/obligations/"+obligation+"/submissions", "report-submit-first", map[string]any{"note": "First <untrusted> draft"}, http.StatusCreated)
	post(client, "/api/v1/submissions/"+first["id"].(string)+"/review", "report-review-first", map[string]any{"decision": "REVISION_REQUESTED", "reason": "Please revise & retry"}, http.StatusOK)
	second := post(provider, "/api/v1/obligations/"+obligation+"/submissions", "report-submit-second", map[string]any{"note": "Final synthetic delivery"}, http.StatusCreated)
	post(client, "/api/v1/submissions/"+second["id"].(string)+"/review", "report-review-second", map[string]any{"decision": "ACCEPTED"}, http.StatusOK)
	var evidenceID string
	if err := pool.QueryRow(ctx, `INSERT INTO public.evidence(agreement_id,obligation_id,submission_id,private_object_key,original_filename,sha256,size_bytes,media_type,uploaded_by) VALUES($1,$2,$3,'PRIVATE_STORAGE_PATH_SENTINEL/'||gen_random_uuid()::text,'evidence <review>.txt',decode(repeat('ab',32),'hex'),42,'text/plain',$4) RETURNING id::text`, agreement, obligation, second["id"], provider).Scan(&evidenceID); err != nil {
		t.Fatal(err)
	}
	var evidenceAssociation int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.evidence WHERE id=$1 AND agreement_id=$2 AND obligation_id=$3 AND submission_id=$4 AND original_filename='evidence <review>.txt'`, evidenceID, agreement, obligation, second["id"]).Scan(&evidenceAssociation); err != nil || evidenceAssociation != 1 {
		t.Fatalf("persisted evidence association count=%d error=%v", evidenceAssociation, err)
	}
	original := post(client, "/api/v1/obligations/"+obligation+"/payments", "report-payment-original", map[string]any{"amount_minor": 30000, "currency": "INR", "reference": "original invoice"}, http.StatusCreated)
	originalPayment := original["id"].(string)
	post(provider, "/api/v1/payments/"+originalPayment+"/confirm", "report-payment-dispute", map[string]any{"decision": "DISPUTE"}, http.StatusOK)
	correction := post(client, "/api/v1/payments/"+originalPayment+"/corrections", "report-payment-correction", map[string]any{"amount_minor": 25000, "currency": "INR", "reference": "corrected invoice"}, http.StatusCreated)
	correctedPayment, correctionHash := correction["id"].(string), correction["content_hash"].(string)
	for _, actor := range []string{client, provider} {
		post(actor, "/api/v1/payments/"+correctedPayment+"/correction-approvals", "report-correction-approve", map[string]any{"content_hash": correctionHash}, http.StatusOK)
	}
	post(provider, "/api/v1/payments/"+correctedPayment+"/confirm", "report-correction-confirm", map[string]any{"decision": "CONFIRM"}, http.StatusOK)
	terms := []map[string]any{{"stable_term_key": "delivery", "description": "Build <script>synthetic</script>", "acceptance_criteria": []string{"Synthetic check"}, "amount_minor": 50000}}
	proposal := post(client, "/api/v1/agreements/"+agreement+"/amendments", "report-amend-propose", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement), "terms": terms}, http.StatusCreated)
	newVersion, amendmentHash := proposal["id"].(string), proposal["content_hash"].(string)
	for _, actor := range []string{client, provider} {
		post(actor, "/api/v1/amendments/"+newVersion+"/approve", "report-amend-approve", map[string]any{"content_hash": amendmentHash, "expected_revision": phase3Revision(t, ctx, pool, agreement)}, http.StatusOK)
	}
	for _, actor := range []string{client, provider} {
		post(actor, "/api/v1/agreements/"+agreement+"/close", "report-closure-vote", map[string]any{"expected_revision": phase3Revision(t, ctx, pool, agreement)}, http.StatusOK)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = audit.Append(ctx, tx, audit.Event{AgreementID: agreement, ActorID: client, Action: "fixture.private_metadata", EntityType: "agreement", RequestID: "synthetic-report-fixture", Metadata: map[string]any{"credential": "PRIVATE_CREDENTIAL_SENTINEL", "token": "PRIVATE_TOKEN_SENTINEL", "internal": "PRIVATE_AUDIT_SENTINEL"}})
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var agreementState, activeVersion, obligationState, originalState, correctedState, originalTermVersion string
	var amount, confirmed, paymentCount, submissionCount, voteCount, versionCount, eventCount int
	if err := pool.QueryRow(ctx, `SELECT a.state,a.active_version_id::text,o.state,v.id::text,t.amount_minor,(SELECT COALESCE(sum(amount_minor),0) FROM public.payments WHERE obligation_id=$2 AND state='CONFIRMED'),(SELECT count(*) FROM public.payments WHERE obligation_id=$2),(SELECT count(*) FROM public.submissions WHERE obligation_id=$2),(SELECT count(*) FROM public.closure_votes WHERE agreement_id=$1 AND version_id=a.active_version_id),(SELECT count(*) FROM public.versions WHERE agreement_id=$1),(SELECT count(*) FROM public.audit_events WHERE agreement_id=$1) FROM public.agreements a JOIN public.obligations o ON o.id=$2 JOIN public.terms t ON t.id=o.term_id JOIN public.versions v ON v.id=t.version_id WHERE a.id=$1`, agreement, obligation).Scan(&agreementState, &activeVersion, &obligationState, &originalTermVersion, &amount, &confirmed, &paymentCount, &submissionCount, &voteCount, &versionCount, &eventCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.payments WHERE id=$1`, originalPayment).Scan(&originalState); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT state FROM public.payments WHERE id=$1 AND replacement_of_payment_id=$2`, correctedPayment, originalPayment).Scan(&correctedState); err != nil {
		t.Fatal(err)
	}
	if agreementState != "COMPLETED" || activeVersion != newVersion || obligationState != "ACCEPTED" || originalTermVersion != originalVersion || amount != 50000 || confirmed != 25000 || paymentCount != 2 || submissionCount != 2 || voteCount != 2 || versionCount != 2 || eventCount < 10 || originalState != "DISPUTED" || correctedState != "CONFIRMED" {
		t.Fatalf("persisted report fixture inconsistent: agreement=%s active=%s obligation=%s amount=%d confirmed=%d payments=%d submissions=%d votes=%d versions=%d events=%d states=%s/%s", agreementState, activeVersion, obligationState, amount, confirmed, paymentCount, submissionCount, voteCount, versionCount, eventCount, originalState, correctedState)
	}
	for _, actor := range []string{client, provider} {
		status, _, html := request(actor, http.MethodGet, "/api/v1/agreements/"+agreement+"/report", "", nil)
		if status != http.StatusOK {
			t.Fatalf("participant report status=%d", status)
		}
		for _, expected := range []string{"Client &lt;PRIVATE&gt;", "Provider &amp; Partner", "Version 1 · INITIAL · SUPERSEDED", "Version 2 · AMENDMENT · ACTIVE", "Build &lt;script&gt;synthetic&lt;/script&gt;", "ACCEPTED", "Revision 1", "REVISION_REQUESTED", "Revision 2", "First &lt;untrusted&gt; draft", "Please revise &amp; retry", "evidence &lt;review&gt;.txt", "500.00 INR", "250.00 INR", "300.00 INR · DISPUTED", "250.00 INR · CONFIRMED", "replacement of " + originalPayment, "COMPLETED · 2 of 2 closure votes", "fixture.private_metadata"} {
			if !strings.Contains(html, expected) {
				t.Errorf("report missing expected persisted value %q", expected)
			}
		}
		for _, private := range []string{"PRIVATE_STORAGE_PATH_SENTINEL", "PRIVATE_CREDENTIAL_SENTINEL", "PRIVATE_TOKEN_SENTINEL", "PRIVATE_AUDIT_SENTINEL", "metadata_json", "private_object_key", "correction_request_hash"} {
			if strings.Contains(html, private) {
				t.Errorf("report exposed private field %q", private)
			}
		}
	}
	if status, _, _ := request(outsider, http.MethodGet, "/api/v1/agreements/"+agreement+"/report", "", nil); status != http.StatusNotFound {
		t.Fatalf("unrelated report status=%d want 404", status)
	}
	var eventsAfterReport int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events WHERE agreement_id=$1`, agreement).Scan(&eventsAfterReport); err != nil || eventsAfterReport != eventCount {
		t.Fatalf("report read changed audit count from %d to %d: %v", eventCount, eventsAfterReport, err)
	}
}
