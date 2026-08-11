-- testdata/seed.sql
-- Used by integration tests to bootstrap a clean database state.
-- Run after migrations, before test execution.

-- Test admin user (password: admin123)
INSERT INTO users (email, name, password, role_id, created_at, updated_at)
VALUES ('admin@test.com', 'Test Admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 1, NOW(), NOW())
ON CONFLICT (email) DO NOTHING;

-- Test viewer user (password: viewer123)
INSERT INTO users (email, name, password, role_id, created_at, updated_at)
VALUES ('viewer@test.com', 'Test Viewer', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 2, NOW(), NOW())
ON CONFLICT (email) DO NOTHING;
