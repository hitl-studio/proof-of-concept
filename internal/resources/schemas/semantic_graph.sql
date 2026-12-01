CREATE TABLE IF NOT EXISTS nodes (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS attributes (
    id TEXT PRIMARY KEY,
    node_id TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (node_id) REFERENCES nodes (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS relations (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    origin_id TEXT NOT NULL,
    destination_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    FOREIGN KEY (origin_id) REFERENCES nodes (id) ON DELETE CASCADE,
    FOREIGN KEY (destination_id) REFERENCES nodes (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS nodes_kind
    ON nodes (kind);

CREATE INDEX IF NOT EXISTS attributes_node_id_key_position
    ON attributes (node_id, key, position);

CREATE INDEX IF NOT EXISTS relations_origin_id_kind_position
    ON relations (origin_id, kind, position);

CREATE INDEX IF NOT EXISTS relations_destination_id
    ON relations (destination_id);
