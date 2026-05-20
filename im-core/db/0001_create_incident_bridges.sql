CREATE TABLE incident_bridges (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    provider     TEXT NOT NULL,
    external_id  TEXT NOT NULL,
    url          TEXT,
    metadata     JSONB DEFAULT '{}',
    created_at   TIMESTAMPTZ DEFAULT now()
);
