-- name: GetUrlByOriginalUrl :one

SELECT * FROM urls WHERE original_url = $1 LIMIT 1;

-- name: CreateUrl :one

INSERT INTO urls(id,url,original_url,created_at,updated_at) VALUES($1,$2,$3,$4,$5) RETURNING *;

-- name: GetUrlById :one

SELECT * FROM urls WHERE id=$1 LIMIT 1;

-- name: GetAllUrls :many

SELECT * FROM urls;


-- name: DeleteUrl :exec

DELETE FROM urls WHERE id=$1;

-- name: GetUrlByShortUrl :one

SELECT * FROM urls WHERE url=$1 LIMIT 1;


