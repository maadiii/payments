-- Runs once, when the Postgres data volume is first created
-- One database per service: each services owns its data
CREATE DATABASE wallet;
CREATE DATABASE auth;
CREATE DATABASE transfer;
