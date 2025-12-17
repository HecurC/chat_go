CREATE TABLE chats (
    id SERIAL PRIMARY KEY,
    name TEXT,
    is_private BOOLEAN NOT NULL DEFAULT FALSE
);
