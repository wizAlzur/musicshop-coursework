ALTER TABLE products ADD COLUMN search_text text NOT NULL DEFAULT '';
UPDATE products SET search_text=lower(name||' '||description);
