BEGIN;

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users(
	id UUID PRIMARY KEY DEFAULT uuidv7(),
	email citext NOT NULL UNIQUE CHECK (length(email) <=255 AND length(email) > 0),
	password_hash TEXT NOT NULL CHECK (length(password_hash) >0 AND length(password_hash) <= 1024),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMIT;
