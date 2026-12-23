-- +goose Up
CREATE EXTENSION IF NOT EXISTS postgis;

-- The last load of each source.
CREATE TABLE snapshots (
    source text PRIMARY KEY,
    edition timestamptz, -- null for a source that publishes none
    last_check timestamptz NOT NULL
);

CREATE TABLE airspaces (
    source text,
    id text,
    lateral_boundary geometry(MultiPolygon, 4326) NOT NULL,
    details jsonb NOT NULL,
    PRIMARY KEY (source, id)
);

CREATE INDEX airspaces_lateral_boundary ON airspaces USING gist (lateral_boundary);
