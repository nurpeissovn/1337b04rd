CREATE TABLE IF NOT EXISTS posts (
    post_id SERIAL PRIMARY KEY,
    title TEXT NOT NULL UNIQUE,
    user_name TEXT DEFAULT NULL,
    content TEXT NOT NULL,
    user_avatar TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE IF NOT EXISTS session (
    id SERIAL PRIMARY KEY,
    user_name TEXT,
    user_avatar TEXT,
    cookie_value TEXT,
    expiry_date TIMESTAMP
);