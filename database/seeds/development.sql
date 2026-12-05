INSERT INTO users (id, email, alias, avatar_path)
VALUES (
    '11111111-1111-1111-1111-111111111111',
    'player@playable.local',
    'first_player',
    NULL
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO games (
    id,
    name,
    description,
    release_date,
    developer,
    publisher,
    cover_image_path
)
VALUES (
    '22222222-2222-2222-2222-222222222222',
    'Echoes of Aster',
    'A tactical journey across a fractured world where every expedition reshapes the path home. Build a small party, combine elemental abilities, and decide which memories are worth carrying into the next run.',
    '2026-10-14',
    'Northstar Arcade',
    'Lantern Field Publishing',
    '/images/echoes-of-aster-cover.svg'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO game_images (id, game_id, image_path, position)
VALUES
    ('33333333-3333-3333-3333-333333333331', '22222222-2222-2222-2222-222222222222', '/images/echoes-of-aster-scene-1.svg', 1),
    ('33333333-3333-3333-3333-333333333332', '22222222-2222-2222-2222-222222222222', '/images/echoes-of-aster-scene-2.svg', 2)
ON CONFLICT (game_id, image_path) DO NOTHING;

INSERT INTO platforms (id, name)
VALUES
    ('44444444-4444-4444-4444-444444444441', 'PC'),
    ('44444444-4444-4444-4444-444444444442', 'PlayStation 5'),
    ('44444444-4444-4444-4444-444444444443', 'Xbox Series X|S')
ON CONFLICT (name) DO NOTHING;

INSERT INTO game_platforms (game_id, platform_id)
SELECT '22222222-2222-2222-2222-222222222222', id
FROM platforms
WHERE name IN ('PC', 'PlayStation 5', 'Xbox Series X|S')
ON CONFLICT DO NOTHING;

INSERT INTO tags (id, name)
VALUES
    ('55555555-5555-5555-5555-555555555551', 'Turn-based combat'),
    ('55555555-5555-5555-5555-555555555552', 'Party building'),
    ('55555555-5555-5555-5555-555555555553', 'Roguelite progression'),
    ('55555555-5555-5555-5555-555555555554', 'Choices matter')
ON CONFLICT (name) DO NOTHING;

INSERT INTO game_tags (game_id, tag_id)
SELECT '22222222-2222-2222-2222-222222222222', id
FROM tags
WHERE name IN ('Turn-based combat', 'Party building', 'Roguelite progression', 'Choices matter')
ON CONFLICT DO NOTHING;

-- Seeded mechanics represent an already-confirmed community state.
INSERT INTO participation_identities (id)
VALUES
    ('66666666-6666-6666-6666-666666666661'),
    ('66666666-6666-6666-6666-666666666662'),
    ('66666666-6666-6666-6666-666666666663'),
    ('66666666-6666-6666-6666-666666666664'),
    ('66666666-6666-6666-6666-666666666665'),
    ('66666666-6666-6666-6666-666666666666')
ON CONFLICT (id) DO NOTHING;

INSERT INTO game_tag_votes (game_id, tag_id, identity_id, value)
SELECT gt.game_id, gt.tag_id, identities.id, 1
FROM game_tags gt
CROSS JOIN (
    VALUES
        ('66666666-6666-6666-6666-666666666661'::uuid),
        ('66666666-6666-6666-6666-666666666662'::uuid),
        ('66666666-6666-6666-6666-666666666663'::uuid),
        ('66666666-6666-6666-6666-666666666664'::uuid),
        ('66666666-6666-6666-6666-666666666665'::uuid),
        ('66666666-6666-6666-6666-666666666666'::uuid)
) AS identities(id)
WHERE gt.game_id = '22222222-2222-2222-2222-222222222222'
ON CONFLICT (game_id, tag_id, identity_id) DO NOTHING;
