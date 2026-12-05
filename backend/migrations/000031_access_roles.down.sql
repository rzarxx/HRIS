DROP TRIGGER IF EXISTS trg_users_access_roles ON users;
DROP FUNCTION IF EXISTS users_sync_access_roles();
DROP TABLE IF EXISTS user_access_roles;
DROP TABLE IF EXISTS access_role_permissions;
DROP TABLE IF EXISTS access_roles;
