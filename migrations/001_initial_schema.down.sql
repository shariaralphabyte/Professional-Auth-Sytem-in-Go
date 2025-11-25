-- Rollback migration

DROP TRIGGER IF EXISTS update_oauth_connections_updated_at ON oauth_connections;
DROP TRIGGER IF EXISTS update_mfa_credentials_updated_at ON mfa_credentials;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS magic_link_tokens;
DROP TABLE IF EXISTS oauth_connections;
DROP TABLE IF EXISTS mfa_credentials;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS jwk_keys;
DROP TABLE IF EXISTS auth_events;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS "uuid-ossp";
