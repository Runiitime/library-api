CREATE TABLE IF NOT EXISTS library (
    id serial PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    review VARCHAR(1000),
    author VARCHAR(255) NOT NULL,
    pages INTEGER NOT NULL,
    published VARCHAR(4) NOT NULL,
    completed BOOLEAN NOT NULL,
    created_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP
);