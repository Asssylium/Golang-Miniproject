-- Create all databases needed by the microservices.
-- PostgreSQL runs as a single instance; each service gets its own DB
-- to maintain logical service isolation.
CREATE DATABASE auth_db;
CREATE DATABASE team_db;
CREATE DATABASE asset_db;
CREATE DATABASE audit_db;
