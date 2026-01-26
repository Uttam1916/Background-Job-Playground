CREATE TABLE jobs(
    id SERIAL PRIMARY KEY,
    payload TEXT NOT NULL,
    status TEXT  NOT NULL,
    attemps INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);