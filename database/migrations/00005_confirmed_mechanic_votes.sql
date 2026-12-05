-- +goose Up
CREATE TABLE game_tag_votes (
    game_id uuid NOT NULL,
    tag_id uuid NOT NULL,
    identity_id uuid NOT NULL REFERENCES participation_identities(id) ON DELETE CASCADE,
    value smallint NOT NULL CHECK (value IN (-1, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (game_id, tag_id, identity_id),
    FOREIGN KEY (game_id, tag_id) REFERENCES game_tags(game_id, tag_id) ON DELETE CASCADE
);

CREATE INDEX game_tag_votes_identity_idx ON game_tag_votes (identity_id);

-- +goose Down
DROP TABLE game_tag_votes;
