CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    post_id TEXT,
    user_name TEXT DEFAULT 'Anonymous',
    content TEXT NOT NULL,
    -- image_link TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
