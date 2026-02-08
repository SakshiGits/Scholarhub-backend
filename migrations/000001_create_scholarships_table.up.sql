CREATE TABLE IF NOT EXISTS scholarships (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    award TEXT NOT NULL,
    eligibility TEXT NOT NULL,
    deadline TEXT NOT NULL,
    official_link TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);