package db

import (
	"context"
	"embed"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/storage"
	"musicshop/payment/core"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ pool *pgxpool.Pool }

func New(ctx context.Context, url string) (*Store, error) {
	p, err := storage.Open(ctx, url, migrations)
	return &Store{pool: p}, err
}
func (s *Store) Close() { s.pool.Close() }

const columns = `id::text,order_id::text,amount_minor,currency,status,coalesce(provider_id,''),confirmation_url,idempotency_key,return_url,first_attempt_at`

func scan(row pgx.Row) (core.Operation, error) {
	var p core.Operation
	err := row.Scan(&p.ID, &p.OrderID, &p.AmountMinor, &p.Currency, &p.Status, &p.ProviderID, &p.ConfirmationURL, &p.IdempotencyKey, &p.ReturnURL, &p.FirstAttempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, fault.New("not_found", "payment not found")
	}
	return p, err
}
func (s *Store) Get(ctx context.Context, order string) (core.Operation, error) {
	return scan(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM payments WHERE order_id=$1`, order))
}
func (s *Store) GetOrCreate(ctx context.Context, p core.Operation) (core.Operation, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO payments(id,order_id,amount_minor,currency,status,idempotency_key,return_url) VALUES($1,$2,$3,$4,'creating',$5,$6) ON CONFLICT(order_id) DO NOTHING`, p.ID, p.OrderID, p.AmountMinor, p.Currency, p.IdempotencyKey, p.ReturnURL)
	if err != nil {
		return p, err
	}
	return s.Get(ctx, p.OrderID)
}
func (s *Store) Claim(ctx context.Context, order, token string) (core.Operation, bool, error) {
	p, err := scan(s.pool.QueryRow(ctx, `UPDATE payments SET lease_token=$2,lease_until=now()+interval '20 seconds',first_attempt_at=coalesce(first_attempt_at,now()) WHERE order_id=$1 AND provider_id IS NULL AND status='creating' AND (lease_until IS NULL OR lease_until<now()) RETURNING `+columns, order, token))
	if fault.Code(err) == "not_found" {
		p, e := s.Get(ctx, order)
		return p, false, e
	}
	return p, err == nil, err
}
func (s *Store) Release(ctx context.Context, order, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE payments SET lease_token=NULL,lease_until=NULL WHERE order_id=$1 AND lease_token=$2`, order, token)
	return err
}
func (s *Store) SaveCreated(ctx context.Context, order, token string, p core.ProviderPayment) (core.Operation, error) {
	v, err := scan(s.pool.QueryRow(ctx, `UPDATE payments SET provider_id=$3,status=$4,confirmation_url=$5,updated_at=now() WHERE order_id=$1 AND lease_token=$2 AND status='creating' RETURNING `+columns, order, token, p.ID, p.Status, p.ConfirmationURL))
	if fault.Code(err) == "not_found" {
		return core.Operation{}, fault.New("unavailable", "payment creation lease expired")
	}
	return v, err
}
func (s *Store) SaveStatus(ctx context.Context, order string, p core.ProviderPayment) (core.Operation, error) {
	_, err := s.pool.Exec(ctx, `UPDATE payments SET status=$3,updated_at=now() WHERE order_id=$1 AND provider_id=$2 AND status='pending'`, order, p.ID, p.Status)
	if err != nil {
		return core.Operation{}, err
	}
	return s.Get(ctx, order)
}
func (s *Store) Mark(ctx context.Context, order, token, status string) (core.Operation, error) {
	v, err := scan(s.pool.QueryRow(ctx, `UPDATE payments SET status=$3,updated_at=now() WHERE order_id=$1 AND lease_token=$2 AND provider_id IS NULL AND status='creating' RETURNING `+columns, order, token, status))
	if fault.Code(err) == "not_found" {
		return core.Operation{}, fault.New("unavailable", "payment operation changed")
	}
	return v, err
}
