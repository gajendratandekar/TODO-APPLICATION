-- user_id is the id from the auth database, so there is no foreign key.
-- Times are UTC text, with six decimals, for example 2026-12-23T11:00:00.000000Z.
CREATE TABLE todos (
    id          TEXT NOT NULL PRIMARY KEY,
    user_id     TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'in_progress', 'completed')),
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

-- For listing one user's todos, newest first.
CREATE INDEX todos_user_id_created_at ON todos (user_id, created_at);
