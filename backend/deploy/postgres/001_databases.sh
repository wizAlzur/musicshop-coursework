#!/bin/sh
set -eu
psql --username "$POSTGRES_USER" --dbname postgres -v ON_ERROR_STOP=1 \
  --set=identity_password="$IDENTITY_DB_PASSWORD" --set=catalog_password="$CATALOG_DB_PASSWORD" \
  --set=ordering_password="$ORDERING_DB_PASSWORD" --set=payment_password="$PAYMENT_DB_PASSWORD" <<'SQL'
CREATE ROLE shop_identity LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'identity_password';
CREATE ROLE shop_catalog LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'catalog_password';
CREATE ROLE shop_ordering LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'ordering_password';
CREATE ROLE shop_payment LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'payment_password';
CREATE DATABASE identity OWNER shop_identity;
CREATE DATABASE catalog OWNER shop_catalog;
CREATE DATABASE ordering OWNER shop_ordering;
CREATE DATABASE payment OWNER shop_payment;
REVOKE ALL ON DATABASE identity,catalog,ordering,payment FROM PUBLIC;
GRANT CONNECT ON DATABASE identity TO shop_identity;
GRANT CONNECT ON DATABASE catalog TO shop_catalog;
GRANT CONNECT ON DATABASE ordering TO shop_ordering;
GRANT CONNECT ON DATABASE payment TO shop_payment;
SQL
for database in identity catalog ordering payment; do
  psql --username "$POSTGRES_USER" --dbname "$database" -v ON_ERROR_STOP=1 \
    -c "REVOKE ALL ON SCHEMA public FROM PUBLIC; GRANT ALL ON SCHEMA public TO shop_$database;"
done
