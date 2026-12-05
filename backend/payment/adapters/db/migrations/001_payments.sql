CREATE TABLE payments (
 id uuid PRIMARY KEY, order_id uuid NOT NULL UNIQUE, amount_minor bigint NOT NULL CHECK(amount_minor>0),
 currency text NOT NULL CHECK(currency='RUB'), status text NOT NULL CHECK(status IN ('creating','pending','succeeded','canceled','rejected','manual_review')),
 provider_id text UNIQUE, confirmation_url text NOT NULL DEFAULT '', idempotency_key text NOT NULL UNIQUE,
 return_url text NOT NULL, first_attempt_at timestamptz, lease_token uuid, lease_until timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
