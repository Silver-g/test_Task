CREATE TABLE IF NOT EXISTS posts (
    id                UUID PRIMARY KEY,
    title             TEXT NOT NULL,
    content           TEXT NOT NULL,
    author            TEXT NOT NULL,
    comments_enabled  BOOLEAN NOT NULL DEFAULT true,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE TABLE IF NOT EXISTS comments (
    id          UUID PRIMARY KEY,
    author      TEXT NOT NULL,
    content     TEXT NOT NULL,
    post_id     UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_id   UUID REFERENCES comments(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_comments_post_id ON comments(post_id);
CREATE INDEX idx_comments_parent_id ON comments(parent_id);