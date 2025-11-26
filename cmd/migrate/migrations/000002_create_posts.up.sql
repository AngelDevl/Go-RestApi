CREATE TABLE IF NOT EXISTS posts (
    id bigserial PRIMARY KEY,
    content TEXT NOT NULL,
    title TEXT NOT NULL,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tags TEXT[],
    created_at timestamp(0) with no time zone NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
