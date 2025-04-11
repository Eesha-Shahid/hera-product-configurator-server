CREATE TABLE clients (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    contact_email VARCHAR(255) NOT NULL
);

CREATE TABLE contacts (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(255) NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    UNIQUE (email, phone)
);


CREATE TABLE configuration_sessions (
    id SERIAL PRIMARY KEY,
    session_key VARCHAR(255) NOT NULL UNIQUE,
    version INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    config JSONB NOT NULL,
    metadata JSONB NULL,
    contact_id INTEGER NOT NULL,
    UNIQUE (session_key)
);

CREATE INDEX idx_contact_id ON configuration_sessions (contact_id);

CREATE TABLE product_sets (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    logo TEXT NOT NULL,
    client_id INTEGER NOT NULL,
    product_set_key VARCHAR(255) NOT NULL
);

CREATE INDEX idx_client_id ON product_sets (client_id);
