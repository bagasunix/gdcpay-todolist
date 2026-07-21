-- Demo credentials for every seeded user: password "password123"
INSERT INTO teams (id, name) VALUES
    ('11111111-1111-1111-1111-111111111111', 'Engineering'),
    ('22222222-2222-2222-2222-222222222222', 'Marketing')
ON CONFLICT (id) DO NOTHING;

INSERT INTO users (id, team_id, name, email, password_hash) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '11111111-1111-1111-1111-111111111111', 'Alice Tan',    'alice@example.com', '$2a$10$drvbdinqmQxuy7e7e/z4qevSSG.QChn3a/jA66v.j4Yzdg9GEo2Tu'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '11111111-1111-1111-1111-111111111111', 'Budi Santoso', 'budi@example.com',  '$2a$10$CHx0eZ.b21ZACTGRpi.SMOyjLN03he6Hw59G.keRTkFfai3mp/YuC'),
    ('cccccccc-cccc-cccc-cccc-cccccccccccc', '22222222-2222-2222-2222-222222222222', 'Citra Dewi',   'citra@example.com', '$2a$10$kF6qQjfigx7hr5xjEXqeyu2x2aYV4hlywjCjf41QjkdxaCDW5ekTy'),
    ('dddddddd-dddd-dddd-dddd-dddddddddddd', '22222222-2222-2222-2222-222222222222', 'Dedi Wijaya',  'dedi@example.com',  '$2a$10$NlIIMrppiW/pisu9oN3kSe8qT6uRwMPQ1PnTLrVOOp/V2XA2huqsm')
ON CONFLICT (id) DO NOTHING;
