BEGIN;

CREATE TABLE address (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country VARCHAR(100) NOT NULL,
    city    VARCHAR(100) NOT NULL,
    street  VARCHAR(255) NOT NULL,

    CONSTRAINT unique_address UNIQUE (country, city, street)
);

CREATE TABLE images (
    id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image BYTEA NOT NULL
);

CREATE TABLE supplier (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(255) NOT NULL,
    phone_number VARCHAR(32)  NOT NULL UNIQUE,
    address_id   UUID REFERENCES address (id) ON DELETE SET NULL
);

CREATE TABLE product (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name             VARCHAR(255)  NOT NULL,
    category         VARCHAR(100)  NOT NULL,
    price            NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    available_stock  INTEGER       NOT NULL DEFAULT 0 CHECK (available_stock >= 0),
    last_update_date DATE          NOT NULL DEFAULT CURRENT_DATE,
    supplier_id      UUID          NOT NULL REFERENCES supplier (id) ON DELETE RESTRICT,
    image_id         UUID          REFERENCES images (id) ON DELETE SET NULL
);

CREATE TABLE client (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_name       VARCHAR(100) NOT NULL,
    client_surname    VARCHAR(100) NOT NULL,
    birthday          DATE         NOT NULL CHECK (birthday <= CURRENT_DATE),
    gender            VARCHAR(10)  NOT NULL CHECK (gender IN ('male', 'female')),
    registration_date DATE         NOT NULL DEFAULT CURRENT_DATE,
    address_id        UUID         REFERENCES address (id) ON DELETE SET NULL
);

COMMIT;