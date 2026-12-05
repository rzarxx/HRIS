-- Role akses buatan super admin (D81).

-- name: ListAccessRoles :many
SELECT r.id, r.name, r.description, r.is_full, r.sort_order,
       COALESCE((SELECT array_agg(p.permission_key ORDER BY p.permission_key) FROM access_role_permissions p
                 WHERE p.role_id = r.id), '{}')::text[] AS permissions,
       (SELECT count(*) FROM user_access_roles ur JOIN users u ON u.id = ur.user_id
        WHERE ur.role_id = r.id AND u.role = 'sdm')::bigint AS account_count
FROM access_roles r
ORDER BY r.sort_order, r.name;

-- name: LockAccessRole :one
SELECT * FROM access_roles WHERE id = $1 FOR UPDATE;

-- name: AccessRolePermissions :many
SELECT permission_key FROM access_role_permissions WHERE role_id = $1 ORDER BY permission_key;

-- name: InsertAccessRole :one
INSERT INTO access_roles (name, description, sort_order)
VALUES (@name, @description, (SELECT COALESCE(max(sort_order), 0) + 1 FROM access_roles))
RETURNING id;

-- name: UpdateAccessRole :exec
UPDATE access_roles SET name = @name, description = @description, updated_at = now() WHERE id = @id;

-- name: DeleteAccessRole :exec
DELETE FROM access_roles WHERE id = $1;

-- name: AccessRoleNameTaken :one
SELECT EXISTS (SELECT 1 FROM access_roles WHERE lower(btrim(name)) = lower(btrim(@name)) AND id <> @id)::boolean;

-- name: AccessRoleInUse :one
SELECT EXISTS (SELECT 1 FROM user_access_roles WHERE role_id = $1)::boolean;

-- name: DeleteAccessRolePermissions :exec
DELETE FROM access_role_permissions WHERE role_id = $1;

-- name: InsertAccessRolePermissions :exec
INSERT INTO access_role_permissions (role_id, permission_key)
SELECT @role_id, unnest(@permission_keys::text[]);

-- name: CountAccessRoles :one
SELECT count(*) FROM access_roles WHERE id = ANY(@ids::uuid[]);

-- Role akses akun, terurut seperti daftar role.
-- name: UserAccessRoles :many
SELECT r.id, r.name, r.is_full FROM user_access_roles ur
JOIN access_roles r ON r.id = ur.role_id
WHERE ur.user_id = $1
ORDER BY r.sort_order, r.name;

-- name: UsersAccessRoles :many
SELECT ur.user_id, r.id, r.name FROM user_access_roles ur
JOIN access_roles r ON r.id = ur.role_id
WHERE ur.user_id = ANY(@user_ids::uuid[])
ORDER BY r.sort_order, r.name;

-- name: DeleteUserAccessRoles :exec
DELETE FROM user_access_roles WHERE user_id = $1;

-- name: InsertUserAccessRoles :exec
INSERT INTO user_access_roles (user_id, role_id)
SELECT @user_id, unnest(@role_ids::uuid[]);
