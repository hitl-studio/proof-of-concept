CREATE TABLE IF NOT EXISTS messages (
    id TEXT PRIMARY KEY,
    position INTEGER NOT NULL UNIQUE,
    author TEXT NOT NULL,
    content TEXT NOT NULL,
    state TEXT NOT NULL
);
