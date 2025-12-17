CREATE TABLE rooms (
    id UUID PRIMARY KEY,
    room_name TEXT NOT NULL,
    quantity_users INTEGER,
    status TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    admin TEXT,
    description TEXT,
    max_participants INTEGER,
    chat_id INTEGER REFERENCES chats(id)
);
