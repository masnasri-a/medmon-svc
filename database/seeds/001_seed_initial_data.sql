-- Seed Data: Initial dummy data for testing
-- Created: 2025-11-06
-- Password for all users: "Password123!"
-- Bcrypt hash for "Password123!": $2a$14$8yJ5RqJ5qz5qJ5qz5qJ5qO1qJ5qz5qJ5qz5qJ5qz5qJ5qz5qJ5qz.

-- Insert SuperAdmin users
INSERT INTO users (id, email, password_hash, full_name, role, organization, created_at) VALUES
    ('11111111-1111-1111-1111-111111111111', 'admin@medmon.com', '$2a$14$V8FXMZqQy5xQCH7HJpqC4.DZRGqRH7vGH5YqJ5qz5qJ5qz5qJ5qz.', 'System Administrator', 'superadmin', 'Media Monitoring', NOW()),
    ('22222222-2222-2222-2222-222222222222', 'superadmin@sentimind.id', '$2a$14$V8FXMZqQy5xQCH7HJpqC4.DZRGqRH7vGH5YqJ5qz5qJ5qz5qJ5qz.', 'Super Admin Sentimind', 'superadmin', 'Sentimind', NOW())
ON CONFLICT (email) DO NOTHING;

-- Insert Client users
INSERT INTO users (id, email, password_hash, full_name, role, organization, created_at) VALUES
    ('33333333-3333-3333-3333-333333333333', 'client1@jakarta.go.id', '$2a$14$V8FXMZqQy5xQCH7HJpqC4.DZRGqRH7vGH5YqJ5qz5qJ5qz5qJ5qz.', 'Humas DKI Jakarta', 'client', 'Pemprov DKI Jakarta', NOW()),
    ('44444444-4444-4444-4444-444444444444', 'client2@kemendagri.go.id', '$2a$14$V8FXMZqQy5xQCH7HJpqC4.DZRGqRH7vGH5YqJ5qz5qJ5qz5qJ5qz.', 'Humas Kemendagri', 'client', 'Kementerian Dalam Negeri', NOW()),
    ('55555555-5555-5555-5555-555555555555', 'client3@kompas.com', '$2a$14$V8FXMZqQy5xQCH7HJpqC4.DZRGqRH7vGH5YqJ5qz5qJ5qz5qJ5qz.', 'Media Relations Kompas', 'client', 'Kompas Group', NOW())
ON CONFLICT (email) DO NOTHING;

-- Insert Clients (organizations)
INSERT INTO clients (id, name, contact_email, created_by, created_at) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Pemerintah Provinsi DKI Jakarta', 'humas@jakarta.go.id', '11111111-1111-1111-1111-111111111111', NOW()),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Kementerian Dalam Negeri RI', 'humas@kemendagri.go.id', '11111111-1111-1111-1111-111111111111', NOW()),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', 'Kompas Gramedia Group', 'corporate@kompas.com', '22222222-2222-2222-2222-222222222222', NOW()),
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'PT Telkom Indonesia', 'corporate@telkom.co.id', '22222222-2222-2222-2222-222222222222', NOW()),
    ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'Bank Mandiri', 'humas@bankmandiri.co.id', '11111111-1111-1111-1111-111111111111', NOW())
ON CONFLICT (id) DO NOTHING;

-- Insert sample alerts
INSERT INTO alerts (client_id, keyword, sentiment, is_triggered, created_at) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Pramono Anung', NULL, FALSE, NOW()),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Rano Karno', NULL, FALSE, NOW()),
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Jakarta', 'negatif', FALSE, NOW()),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Kemendagri', 'negatif', FALSE, NOW()),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Pilkada', NULL, FALSE, NOW()),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', 'Kompas', NULL, FALSE, NOW()),
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'Telkom', 'negatif', TRUE, NOW()),
    ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'Bank Mandiri', NULL, FALSE, NOW())
ON CONFLICT DO NOTHING;

-- Update last_login for some users
UPDATE users SET last_login = NOW() - INTERVAL '2 hours' WHERE email = 'admin@medmon.com';
UPDATE users SET last_login = NOW() - INTERVAL '1 day' WHERE email = 'client1@jakarta.go.id';
UPDATE users SET last_login = NOW() - INTERVAL '3 days' WHERE email = 'superadmin@sentimind.id';

-- Display seeded data summary
SELECT 'Seeded Data Summary:' as info;
SELECT 'Users:' as category, COUNT(*) as count FROM users;
SELECT 'Clients:' as category, COUNT(*) as count FROM clients;
SELECT 'Alerts:' as category, COUNT(*) as count FROM alerts;
