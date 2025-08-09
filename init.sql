CREATE TABLE IF NOT EXISTS posts (
    post_id SERIAL PRIMARY KEY,
    title TEXT NOT NULL UNIQUE,
    user_name TEXT DEFAULT NULL,
    content TEXT NOT NULL,
    user_avatar TEXT,
    image_link TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    Archived BOOLEAN DEFAULT FAlSE
);


CREATE TABLE IF NOT EXISTS session (
    id SERIAL PRIMARY KEY,
    user_name TEXT,
    user_avatar TEXT,
    cookie_value TEXT,
    expiry_date TIMESTAMP WITH TIME ZONE
);

CREATE TABLE IF NOT EXISTS comments (
    comment_id SERIAL PRIMARY KEY,
    user_name TEXT,
    user_avatar TEXT,
    post_id INT REFERENCES posts(post_id) ON DELETE CASCADE,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    parent_id INT REFERENCES comments(comment_id) ON DELETE CASCADE
);
