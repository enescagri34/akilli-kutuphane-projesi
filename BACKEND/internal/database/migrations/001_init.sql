-- Masalar: 3 bölge x 10 masa. Masa 1 (A-1) gerçek ESP32 masası, diğerleri sanal.
CREATE TABLE desks (
    id             INTEGER PRIMARY KEY,
    zone           TEXT        NOT NULL,
    desk_number    TEXT        NOT NULL UNIQUE,
    is_simulated   BOOLEAN     NOT NULL,

    -- Son sensör ölçümü
    presence       BOOLEAN     NOT NULL DEFAULT FALSE,
    temperature    DOUBLE PRECISION,
    humidity       DOUBLE PRECISION,
    light_raw      INTEGER,
    last_seen      TIMESTAMPTZ,

    -- Durum makinesi
    status         TEXT        NOT NULL DEFAULT 'empty' CHECK (status IN ('empty', 'occupied', 'grace')),
    presence_since TIMESTAMPTZ, -- mevcut kesintisiz varlığın başladığı an (presence=false ise NULL)
    grace_since    TIMESTAMPTZ  -- kişinin ayrıldığı an (status=grace ise dolu)
);

INSERT INTO desks (id, zone, desk_number, is_simulated)
SELECT (z.idx - 1) * 10 + n,
       z.zone,
       z.zone || '-' || n,
       NOT (z.zone = 'A' AND n = 1)
FROM (VALUES (1, 'A'), (2, 'B'), (3, 'C')) AS z(idx, zone),
     generate_series(1, 10) AS n;

-- Her sensör ölçümü. Gerçek ve sanal veri is_simulated ile ayrılır.
CREATE TABLE telemetry (
    id           BIGSERIAL PRIMARY KEY,
    desk_id      INTEGER     NOT NULL REFERENCES desks (id),
    presence     BOOLEAN     NOT NULL,
    temperature  DOUBLE PRECISION, -- sensör okunamadıysa NULL
    humidity     DOUBLE PRECISION,
    light_raw    INTEGER,
    is_simulated BOOLEAN     NOT NULL,
    recorded_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX telemetry_desk_time_idx ON telemetry (desk_id, recorded_at DESC);

-- Sensörden otomatik çıkarılan çalışma oturumları.
CREATE TABLE sessions (
    id           BIGSERIAL PRIMARY KEY,
    desk_id      INTEGER     NOT NULL REFERENCES desks (id),
    started_at   TIMESTAMPTZ NOT NULL,
    ended_at     TIMESTAMPTZ,
    is_simulated BOOLEAN     NOT NULL,
    CHECK (ended_at IS NULL OR ended_at >= started_at)
);
CREATE UNIQUE INDEX sessions_one_open_per_desk ON sessions (desk_id) WHERE ended_at IS NULL;
CREATE INDEX sessions_desk_start_idx ON sessions (desk_id, started_at DESC);
CREATE INDEX sessions_time_idx ON sessions (started_at, ended_at);
