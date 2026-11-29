package authorization

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/promiseledger/promiseledger/backend/internal/database"
)

type Party string

const (
	Client   Party = "CLIENT"
	Provider Party = "PROVIDER"
)

var ErrForbidden = errors.New("agreement membership required")

type Membership struct {
	AgreementID string
	UserID      string
	Party       Party
}
type Repository interface {
	Resolve(context.Context, string, string) (Membership, error)
}
type PostgresRepository struct{ Pool *pgxpool.Pool }

func (r PostgresRepository) Resolve(ctx context.Context, actorID, agreementID string) (membership Membership, err error) {
	if r.Pool == nil || actorID == "" || agreementID == "" {
		return Membership{}, ErrForbidden
	}
	err = database.WithActor(ctx, r.Pool, actorID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT agreement_id::text,user_id::text,party FROM public.memberships WHERE agreement_id=$1 AND user_id=$2`, agreementID, actorID).Scan(&membership.AgreementID, &membership.UserID, &membership.Party)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}
		return err
	})
	if err != nil {
		return Membership{}, err
	}
	return membership, nil
}

func RequireMember(ctx context.Context, repo Repository, actorID, agreementID string) (Membership, error) {
	if repo == nil {
		return Membership{}, ErrForbidden
	}
	m, err := repo.Resolve(ctx, actorID, agreementID)
	if err != nil {
		return Membership{}, err
	}
	if m.UserID != actorID || m.AgreementID != agreementID || (m.Party != Client && m.Party != Provider) {
		return Membership{}, ErrForbidden
	}
	return m, nil
}

func RequireRole(m Membership, allowed ...Party) error {
	for _, role := range allowed {
		if m.Party == role {
			return nil
		}
	}
	return ErrForbidden
}

func (r PostgresRepository) IsMember(ctx context.Context, actorID, agreementID string) (bool, error) {
	_, err := r.Resolve(ctx, actorID, agreementID)
	if errors.Is(err, ErrForbidden) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
