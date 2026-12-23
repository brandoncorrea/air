-- +goose Up
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE airspaces (
    id text PRIMARY KEY,
    lateral_boundary geometry(MultiPolygon, 4326) NOT NULL
);

CREATE INDEX airspaces_lateral_boundary ON airspaces USING gist (lateral_boundary);
