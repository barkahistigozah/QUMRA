-- name: GetAuthUserByEmail :one
SELECT u.id, u.name, u.email, u.password_hash, u.is_active, r.name AS role
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE lower(u.email) = lower($1)
LIMIT 1;

-- name: CreateAuthSession :exec
INSERT INTO auth_sessions (id, user_id, expires_at)
VALUES ($1, $2, $3);

-- name: RevokeAuthSession :exec
UPDATE auth_sessions
SET revoked_at = now()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: GetActiveAuthSession :one
SELECT s.id, u.id AS user_id, u.name, u.email, u.is_active, r.name AS role, s.expires_at
FROM auth_sessions s
JOIN users u ON u.id = s.user_id
JOIN roles r ON r.id = u.role_id
WHERE s.id = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > now()
LIMIT 1;

-- name: CreateAuditLog :exec
INSERT INTO audit_logs (user_id, order_id, action, entity_type, entity_id, metadata)
VALUES ($1, $2, $3, $4, $5, $6);
