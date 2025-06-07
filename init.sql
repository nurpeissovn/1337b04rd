CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    post_id TEXT,
    user_name TEXT DEFAULT 'Anonymous',
    content TEXT NOT NULL,
    -- image_link TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS session (
    id SERIAL PRIMARY KEY,
    user_name TEXT,
    user_avatar TEXT,
    cookie_value TEXT,
    expiry_date TIMESTAMP
);