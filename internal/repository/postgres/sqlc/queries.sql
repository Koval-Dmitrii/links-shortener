-- name: CreateLink :one
INSERT INTO links(code, original_url)
VALUES ($1, $2)
ON CONFLICT (original_url) DO UPDATE SET original_url = EXCLUDED.original_url
RETURNING code;

-- name: GetOriginalByCode :one
SELECT original_url
FROM links
WHERE code = $1;

-- name: GetCodeByOriginal :one
SELECT code
FROM links
WHERE original_url = $1;
