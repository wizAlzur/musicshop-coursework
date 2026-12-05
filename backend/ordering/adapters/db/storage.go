package db

import (
	"context"
	"embed"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/storage"
	"musicshop/ordering/core"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ pool *pgxpool.Pool }

func New(ctx context.Context, url string) (*Store, error) {
	p, err := storage.Open(ctx, url, migrations)
	return &Store{pool: p}, err
}
func (s *Store) Close() { s.pool.Close() }

const columns = `id::text,user_id::text,items,total_minor,currency,status,phase,coalesce(payment_id::text,''),confirmation_url,payment_message,created_at`

func scan(row pgx.Row) (core.Order, error) {
	var o core.Order
	var items []byte
	err := row.Scan(&o.ID, &o.UserID, &items, &o.TotalMinor, &o.Currency, &o.Status, &o.Phase, &o.PaymentID, &o.ConfirmationURL, &o.PaymentMessage, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, fault.New("not_found", "order not found")
	}
	if err == nil {
		err = json.Unmarshal(items, &o.Items)
	}
	return o, err
}
func (s *Store) Cart(ctx context.Context, user string) (core.Cart, error) {
	c := core.Cart{Currency: "RUB", Items: []core.Line{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return c, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO carts(user_id) VALUES($1) ON CONFLICT DO NOTHING`, user); err != nil {
		return c, err
	}
	if err = tx.QueryRow(ctx, `SELECT version FROM carts WHERE user_id=$1 FOR SHARE`, user).Scan(&c.Version); err != nil {
		return c, err
	}
	rows, err := tx.Query(ctx, `SELECT product_id::text,quantity FROM cart_items WHERE user_id=$1 ORDER BY product_id`, user)
	if err != nil {
		return c, err
	}
	for rows.Next() {
		var i core.Line
		if err = rows.Scan(&i.ProductID, &i.Quantity); err != nil {
			rows.Close()
			return c, err
		}
		c.Items = append(c.Items, i)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return c, err
	}
	return c, tx.Commit(ctx)
}
func (s *Store) MutateCart(ctx context.Context, user, product string, quantity, version int64, clear bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var actual int64
	if err = tx.QueryRow(ctx, `SELECT version FROM carts WHERE user_id=$1 FOR UPDATE`, user).Scan(&actual); err != nil {
		return err
	}
	if actual != version {
		return fault.New("conflict", "cart changed; refresh and retry")
	}
	if clear {
		_, err = tx.Exec(ctx, `DELETE FROM cart_items WHERE user_id=$1`, user)
	} else if quantity == 0 {
		_, err = tx.Exec(ctx, `DELETE FROM cart_items WHERE user_id=$1 AND product_id=$2`, user, product)
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO cart_items(user_id,product_id,quantity) VALUES($1,$2,$3) ON CONFLICT(user_id,product_id) DO UPDATE SET quantity=excluded.quantity`, user, product, quantity)
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE carts SET version=version+1 WHERE user_id=$1`, user); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *Store) CheckoutResult(ctx context.Context, user, key string) (core.Order, int64, error) {
	var id string
	var v int64
	err := s.pool.QueryRow(ctx, `SELECT order_id::text,cart_version FROM checkout_keys WHERE user_id=$1 AND key=$2`, user, key).Scan(&id, &v)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.Order{}, 0, fault.New("not_found", "checkout key not found")
	}
	if err != nil {
		return core.Order{}, 0, err
	}
	o, err := s.Order(ctx, user, id)
	return o, v, err
}
func (s *Store) CommitCheckout(ctx context.Context, user, key string, version int64, o core.Order) (core.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return o, err
	}
	defer tx.Rollback(ctx)
	var actual int64
	if err = tx.QueryRow(ctx, `SELECT version FROM carts WHERE user_id=$1 FOR UPDATE`, user).Scan(&actual); err != nil {
		return o, err
	}
	var oldID string
	var oldVersion int64
	err = tx.QueryRow(ctx, `SELECT order_id::text,cart_version FROM checkout_keys WHERE user_id=$1 AND key=$2`, user, key).Scan(&oldID, &oldVersion)
	if err == nil {
		if oldVersion != version {
			return o, fault.New("conflict", "idempotency key was used with different parameters")
		}
		old, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM orders WHERE id=$1`, oldID))
		if e != nil {
			return old, e
		}
		return old, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return o, err
	}
	if actual != version {
		return o, fault.New("conflict", "cart changed; checkout was not committed")
	}
	items, err := json.Marshal(o.Items)
	if err != nil {
		return o, err
	}
	o, err = scan(tx.QueryRow(ctx, `INSERT INTO orders(id,user_id,items,total_minor,currency,status,phase) VALUES($1,$2,$3,$4,$5,'pending_payment','new') RETURNING `+columns, o.ID, user, items, o.TotalMinor, o.Currency))
	if err != nil {
		return o, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO checkout_keys(user_id,key,cart_version,order_id) VALUES($1,$2,$3,$4)`, user, key, version, o.ID); err != nil {
		return o, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM cart_items WHERE user_id=$1`, user); err != nil {
		return o, err
	}
	if _, err = tx.Exec(ctx, `UPDATE carts SET version=version+1 WHERE user_id=$1`, user); err != nil {
		return o, err
	}
	return o, tx.Commit(ctx)
}
func (s *Store) Order(ctx context.Context, user, id string) (core.Order, error) {
	return scan(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM orders WHERE id=$1 AND user_id=$2`, id, user))
}
func (s *Store) Orders(ctx context.Context, user string) ([]core.Order, error) {
	items := []core.Order{}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM orders WHERE user_id=$1 ORDER BY created_at DESC,id LIMIT 100`, user)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	for rows.Next() {
		o, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, o)
	}
	return items, rows.Err()
}
func (s *Store) Activate(ctx context.Context, user, id string) (core.Order, error) {
	_, err := s.pool.Exec(ctx, `UPDATE orders SET status='processing_payment',phase='reserve',retry_after=now(),updated_at=now() WHERE id=$1 AND user_id=$2 AND status='pending_payment'`, id, user)
	if err != nil {
		return core.Order{}, err
	}
	return s.Order(ctx, user, id)
}
func (s *Store) Claim(ctx context.Context, id, token string) (core.Order, bool, error) {
	o, err := scan(s.pool.QueryRow(ctx, `UPDATE orders SET lease_token=$2,lease_until=now()+interval '30 seconds' WHERE id=$1 AND status='processing_payment' AND phase<>'manual_review' AND (lease_until IS NULL OR lease_until<now()) RETURNING `+columns, id, token))
	if fault.Code(err) == "not_found" {
		return o, false, nil
	}
	return o, err == nil, err
}
func (s *Store) Advance(ctx context.Context, id, token, phase, status string, p core.Payment, message string) error {
	result, err := s.pool.Exec(ctx, `UPDATE orders SET phase=$3,status=$4,payment_id=coalesce(nullif($5,'')::uuid,payment_id),confirmation_url=CASE WHEN $6<>'' THEN $6 ELSE confirmation_url END,payment_message=$7,retry_after=now()+interval '1 second',updated_at=now() WHERE id=$1 AND lease_token=$2 AND status='processing_payment'`, id, token, phase, status, p.ID, p.ConfirmationURL, message)
	if err == nil && result.RowsAffected() != 1 {
		return fault.New("conflict", "payment workflow lease was lost")
	}
	return err
}
func (s *Store) Release(ctx context.Context, id, token string) error {
	_, err := s.pool.Exec(ctx, `UPDATE orders SET lease_token=NULL,lease_until=NULL WHERE id=$1 AND lease_token=$2`, id, token)
	return err
}
func (s *Store) Pending(ctx context.Context, limit int) ([]string, error) {
	ids := []string{}
	rows, err := s.pool.Query(ctx, `SELECT id::text FROM orders WHERE status='processing_payment' AND phase<>'manual_review' AND retry_after<=now() AND (lease_until IS NULL OR lease_until<now()) ORDER BY retry_after LIMIT $1`, limit)
	if err != nil {
		return ids, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return ids, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
