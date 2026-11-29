package authorization

import (
	"context"
	"testing"
)

type fakeRepository struct{ byUserAgreement map[string]Membership }

func (r fakeRepository) Resolve(_ context.Context, user, agreement string) (Membership, error) {
	m, ok := r.byUserAgreement[user+":"+agreement]
	if !ok {
		return Membership{}, ErrForbidden
	}
	return m, nil
}

func TestRolesAreScopedToAgreement(t *testing.T) {
	repo := fakeRepository{byUserAgreement: map[string]Membership{
		"user-a:agreement-1": {AgreementID: "agreement-1", UserID: "user-a", Party: Client},
		"user-a:agreement-2": {AgreementID: "agreement-2", UserID: "user-a", Party: Provider},
	}}
	first, err := RequireMember(context.Background(), repo, "user-a", "agreement-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := RequireRole(first, Client); err != nil {
		t.Fatal(err)
	}
	if err := RequireRole(first, Provider); err == nil {
		t.Fatal("wrong role accepted")
	}
	second, err := RequireMember(context.Background(), repo, "user-a", "agreement-2")
	if err != nil {
		t.Fatal(err)
	}
	if err := RequireRole(second, Provider); err != nil {
		t.Fatal(err)
	}
	if _, err := RequireMember(context.Background(), repo, "user-a", "agreement-3"); err == nil {
		t.Fatal("cross-agreement lookup accepted")
	}
}

func TestRequireMemberRejectsRepositoryIdentityMismatch(t *testing.T) {
	repo := fakeRepository{byUserAgreement: map[string]Membership{"attacker:a": {AgreementID: "a", UserID: "victim", Party: Client}}}
	if _, err := RequireMember(context.Background(), repo, "attacker", "a"); err == nil {
		t.Fatal("repository identity mismatch accepted")
	}
}
