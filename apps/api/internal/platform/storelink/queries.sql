-- name: ListLinks :many
SELECT product_id, short_url FROM dlsite_store_link;

-- name: AddLink :exec
-- DO NOTHING, not DO UPDATE: infra pins one alias per (client, product) forever
-- and refuses to re-mint, so a row that already exists is the alias the
-- shortener is counting. Overwriting it would move attribution to a link nobody
-- clicked.
INSERT INTO dlsite_store_link (product_id, short_url, created_at) VALUES (@product_id, @short_url, now()) ON CONFLICT (product_id) DO NOTHING;
