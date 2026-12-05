CREATE TABLE carts (user_id uuid PRIMARY KEY, version bigint NOT NULL DEFAULT 0);
CREATE TABLE cart_items (
 user_id uuid NOT NULL REFERENCES carts(user_id), product_id uuid NOT NULL,
 quantity bigint NOT NULL CHECK(quantity BETWEEN 1 AND 999), PRIMARY KEY(user_id,product_id)
);
CREATE TABLE orders (
 id uuid PRIMARY KEY, user_id uuid NOT NULL, items jsonb NOT NULL CHECK(jsonb_typeof(items)='array' AND jsonb_array_length(items)>0),
 total_minor bigint NOT NULL CHECK(total_minor>0), currency text NOT NULL CHECK(currency='RUB'),
 status text NOT NULL CHECK(status IN ('pending_payment','processing_payment','paid','canceled')),
 phase text NOT NULL CHECK(phase IN ('new','reserve','ensure_payment','poll','confirm','release','done','manual_review')),
 payment_id uuid, confirmation_url text NOT NULL DEFAULT '', payment_message text NOT NULL DEFAULT '',
 lease_token uuid, lease_until timestamptz, retry_after timestamptz NOT NULL DEFAULT now(),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX orders_user_idx ON orders(user_id,created_at DESC);
CREATE INDEX orders_pending_idx ON orders(retry_after) WHERE status='processing_payment' AND phase<>'manual_review';
CREATE TABLE checkout_keys (
 user_id uuid NOT NULL, key text NOT NULL, cart_version bigint NOT NULL,
 order_id uuid NOT NULL REFERENCES orders(id), PRIMARY KEY(user_id,key)
);
CREATE FUNCTION preserve_order_snapshot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.user_id IS DISTINCT FROM OLD.user_id OR NEW.items IS DISTINCT FROM OLD.items OR
    NEW.total_minor IS DISTINCT FROM OLD.total_minor OR NEW.currency IS DISTINCT FROM OLD.currency OR
    NEW.created_at IS DISTINCT FROM OLD.created_at THEN
   RAISE EXCEPTION 'order snapshot is immutable';
 END IF;
 IF OLD.status IN ('paid','canceled') AND NEW.status IS DISTINCT FROM OLD.status THEN
   RAISE EXCEPTION 'terminal order status is immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER preserve_order_snapshot BEFORE UPDATE ON orders FOR EACH ROW EXECUTE FUNCTION preserve_order_snapshot();
