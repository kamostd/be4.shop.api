CREATE TABLE IF NOT EXISTS users (
    id            UUID        PRIMARY KEY,
    login         TEXT        NOT NULL,
    name          TEXT        NOT NULL,
    surname       TEXT        NOT NULL,
    email         TEXT        NOT NULL,
    phone         TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL DEFAULT 'customer',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT users_login_key UNIQUE (login),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_phone_key UNIQUE (phone),

    CONSTRAINT users_login_len    CHECK (octet_length(login)   BETWEEN 5 AND 21),
    CONSTRAINT users_name_len     CHECK (octet_length(name)    BETWEEN 5 AND 21),
    CONSTRAINT users_surname_len  CHECK (octet_length(surname) BETWEEN 5 AND 21),
    CONSTRAINT users_email_len    CHECK (octet_length(email)   BETWEEN 1 AND 255),
    CONSTRAINT users_email_lower  CHECK (email = lower(email)),
    CONSTRAINT users_phone_e164   CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    CONSTRAINT users_hash_notempty CHECK (password_hash <> ''),
    CONSTRAINT users_role_check   CHECK (role IN ('customer','consultant','seller','manager','admin'))
);