package db

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"musicshop/catalog/core"
	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/storage"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ pool *pgxpool.Pool }

func New(ctx context.Context, url string) (*Store, error) {
	p, err := storage.Open(ctx, url, migrations)
	return &Store{pool: p}, err
}
func (s *Store) Close() { s.pool.Close() }

const columns = `id::text,name,description,image_url,price_minor,currency,stock,reserved,stock-reserved,version`

func scan(row pgx.Row) (core.Product, error) {
	var p core.Product
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.ImageURL, &p.PriceMinor, &p.Currency, &p.Stock, &p.Reserved, &p.Available, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, fault.New("not_found", "product not found")
	}
	return p, err
}
func (s *Store) Get(ctx context.Context, id string) (core.Product, error) {
	return scan(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM products WHERE id=$1 AND active`, id))
}
func (s *Store) GetMany(ctx context.Context, ids []string) ([]core.Product, error) {
	items := []core.Product{}
	if len(ids) == 0 {
		return items, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM products WHERE id=ANY($1::uuid[]) AND active ORDER BY id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}
func (s *Store) List(ctx context.Context, q string, limit, offset int) (core.ProductPage, error) {
	q = strings.ToLower(q)
	result := core.ProductPage{Items: []core.Product{}}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM products WHERE active AND strpos(search_text,$1)>0`, q).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM products WHERE active AND strpos(search_text,$1)>0 ORDER BY created_at,id LIMIT $2 OFFSET $3`, q, limit, offset)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, p)
	}
	return result, rows.Err()
}
func (s *Store) Create(ctx context.Context, p core.Product) (core.Product, error) {
	return scan(s.pool.QueryRow(ctx, `INSERT INTO products(id,name,description,image_url,price_minor,currency,stock,search_text) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING `+columns, p.ID, p.Name, p.Description, p.ImageURL, p.PriceMinor, p.Currency, p.Stock, strings.ToLower(p.Name+" "+p.Description)))
}
func (s *Store) Update(ctx context.Context, p core.Product, version int64) (core.Product, error) {
	updated, err := scan(s.pool.QueryRow(ctx, `UPDATE products SET name=$2,description=$3,image_url=$4,price_minor=$5,currency=$6,stock=$7,version=version+1,search_text=$9 WHERE id=$1 AND active AND version=$8 AND reserved<=$7 RETURNING `+columns, p.ID, p.Name, p.Description, p.ImageURL, p.PriceMinor, p.Currency, p.Stock, version, strings.ToLower(p.Name+" "+p.Description)))
	if fault.Code(err) == "not_found" {
		if _, e := s.Get(ctx, p.ID); e != nil {
			return core.Product{}, e
		}
		return core.Product{}, fault.New("conflict", "product changed or stock is below reserved quantity")
	}
	return updated, err
}
func (s *Store) Reserve(ctx context.Context, order string, items []core.Item, hash string) (core.Reservation, error) {
	result := core.Reservation{OrderID: order}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, order); err != nil {
		return result, err
	}
	var existingHash string
	err = tx.QueryRow(ctx, `SELECT request_hash,status FROM reservations WHERE order_id=$1`, order).Scan(&existingHash, &result.Status)
	if err == nil {
		if existingHash != hash {
			return result, fault.New("conflict", "reservation parameters differ")
		}
		return result, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	ids := make([]string, 0, len(items))
	requested := map[string]int64{}
	for _, i := range items {
		ids = append(ids, i.ProductID)
		requested[i.ProductID] = i.Quantity
	}
	rows, err := tx.Query(ctx, `SELECT id::text,stock-reserved FROM products WHERE id=ANY($1::uuid[]) AND active ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return result, err
	}
	count := 0
	enough := true
	for rows.Next() {
		var id string
		var available int64
		if err = rows.Scan(&id, &available); err != nil {
			rows.Close()
			return result, err
		}
		count++
		if available < requested[id] {
			enough = false
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	enough = enough && count == len(items)
	result.Status = "rejected"
	if enough {
		result.Status = "reserved"
	}
	body, _ := json.Marshal(items)
	if _, err = tx.Exec(ctx, `INSERT INTO reservations(order_id,request_hash,request_items,status) VALUES($1,$2,$3,$4)`, order, hash, body, result.Status); err != nil {
		return result, err
	}
	if enough {
		for _, i := range items {
			if _, err = tx.Exec(ctx, `UPDATE products SET reserved=reserved+$2,version=version+1 WHERE id=$1`, i.ProductID, i.Quantity); err != nil {
				return result, err
			}
			if _, err = tx.Exec(ctx, `INSERT INTO reservation_items(order_id,product_id,quantity) VALUES($1,$2,$3)`, order, i.ProductID, i.Quantity); err != nil {
				return result, err
			}
		}
	}
	return result, tx.Commit(ctx)
}
func (s *Store) Finalize(ctx context.Context, order, target string) (core.Reservation, error) {
	result := core.Reservation{OrderID: order}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, order); err != nil {
		return result, err
	}
	err = tx.QueryRow(ctx, `SELECT status FROM reservations WHERE order_id=$1 FOR UPDATE`, order).Scan(&result.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, fault.New("not_found", "reservation not found")
	}
	if err != nil {
		return result, err
	}
	if err = core.CanFinalize(result.Status, target); err != nil {
		return result, err
	}
	if result.Status != "reserved" {
		return result, tx.Commit(ctx)
	}
	rows, err := tx.Query(ctx, `SELECT p.id::text,i.quantity FROM products p JOIN reservation_items i ON p.id=i.product_id WHERE i.order_id=$1 ORDER BY p.id FOR UPDATE OF p`, order)
	if err != nil {
		return result, err
	}
	var items []core.Item
	for rows.Next() {
		var i core.Item
		if err = rows.Scan(&i.ProductID, &i.Quantity); err != nil {
			rows.Close()
			return result, err
		}
		items = append(items, i)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	for _, i := range items {
		query := `UPDATE products SET reserved=reserved-$2,version=version+1 WHERE id=$1`
		if target == "confirmed" {
			query = `UPDATE products SET stock=stock-$2,reserved=reserved-$2,version=version+1 WHERE id=$1`
		}
		if _, err = tx.Exec(ctx, query, i.ProductID, i.Quantity); err != nil {
			return result, err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE reservations SET status=$2,updated_at=now() WHERE order_id=$1`, order, target); err != nil {
		return result, err
	}
	result.Status = target
	return result, tx.Commit(ctx)
}
