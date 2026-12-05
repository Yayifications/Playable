-- +goose Up
CREATE TABLE tag_proposals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    normalized_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'applied', 'rejected')),
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (char_length(name) BETWEEN 2 AND 40),
    CHECK (char_length(normalized_name) BETWEEN 2 AND 40)
);

CREATE UNIQUE INDEX tag_proposals_game_pending_name_idx
    ON tag_proposals (game_id, normalized_name)
    WHERE status = 'pending';

CREATE INDEX tag_proposals_game_status_updated_idx
    ON tag_proposals (game_id, status, updated_at DESC);

CREATE TABLE tag_proposal_supports (
    proposal_id UUID NOT NULL REFERENCES tag_proposals(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (proposal_id, user_id)
);

-- +goose Down
DROP TABLE IF EXISTS tag_proposal_supports;
DROP TABLE IF EXISTS tag_proposals;
