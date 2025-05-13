CREATE TABLE
    clients (
        id SERIAL PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        contact_email VARCHAR(255) NOT NULL,
        support_email VARCHAR(255) NOT NULL,
    );

CREATE TABLE
    users (
        id UUID DEFAULT gen_random_uuid () PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        email VARCHAR(255) UNIQUE NOT NULL,
        password TEXT NOT NULL,
        role VARCHAR(20) NOT NULL,
        approved BOOLEAN,
        created_at BIGINT,
        updated_at BIGINT,
        deleted_at BIGINT
    );

CREATE TABLE
    contacts (
        id SERIAL PRIMARY KEY,
        email VARCHAR(255) NOT NULL,
        name VARCHAR(255) NOT NULL,
        phone VARCHAR(255) NOT NULL,
        customer_buying_phase INTEGER,
        key_collection_date BIGINT,
        interested_products TEXT,
        followed_up_date1 BIGINT,
        followed_up_date2 BIGINT,
        followed_up_date3 BIGINT,
        next_showroom_appointment_date BIGINT,
        visited_showroom BOOLEAN,
        purchased BOOLEAN,
        sales_person_id UUID REFERENCES users (id),
        notes TEXT,
        created_at INTEGER NOT NULL,
        updated_at INTEGER NOT NULL,
        UNIQUE (email, phone)
    );

CREATE INDEX idx_sales_person_id ON contacts (sales_person_id);

CREATE TABLE
    configuration_sessions (
        id SERIAL PRIMARY KEY,
        session_key VARCHAR(255) NOT NULL UNIQUE,
        version INTEGER NOT NULL,
        updated_at INTEGER NOT NULL,
        created_at INTEGER NOT NULL,
        config JSONB NOT NULL,
        metadata JSONB NULL,
        contact_id INTEGER NOT NULL REFERENCES contacts (id),
        UNIQUE (session_key)
    );

CREATE INDEX idx_contact_id ON configuration_sessions (contact_id);

CREATE TABLE
    product_sets (
        id SERIAL PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        created_at INTEGER NOT NULL,
        updated_at INTEGER NOT NULL,
        logo TEXT NOT NULL,
        client_id INTEGER NOT NULL,
        product_set_key VARCHAR(255) NOT NULL
    );

CREATE INDEX idx_client_id ON product_sets (client_id);