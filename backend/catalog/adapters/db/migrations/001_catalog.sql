CREATE TABLE products (
 id uuid PRIMARY KEY, name text NOT NULL, description text NOT NULL DEFAULT '', image_url text NOT NULL DEFAULT '',
 price_minor bigint NOT NULL CHECK(price_minor>0), currency text NOT NULL CHECK(currency='RUB'),
 stock bigint NOT NULL CHECK(stock>=0), reserved bigint NOT NULL DEFAULT 0 CHECK(reserved>=0 AND reserved<=stock),
 version bigint NOT NULL DEFAULT 1, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reservations (
 order_id uuid PRIMARY KEY, request_hash text NOT NULL, request_items jsonb NOT NULL,
 status text NOT NULL CHECK(status IN ('reserved','rejected','confirmed','released')),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reservation_items (
 order_id uuid NOT NULL REFERENCES reservations(order_id), product_id uuid NOT NULL REFERENCES products(id),
 quantity bigint NOT NULL CHECK(quantity>0), PRIMARY KEY(order_id,product_id)
);
