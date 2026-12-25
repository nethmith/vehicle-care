CREATE TABLE IF NOT EXISTS vehicles (
    plate   TEXT PRIMARY KEY,
    make    TEXT NOT NULL,
    model   TEXT NOT NULL,
    mileage DOUBLE PRECISION NOT NULL DEFAULT 0
);

INSERT INTO vehicles (plate, make, model, mileage) VALUES
    ('CAB-1234', 'Toyota', 'Aqua', 85000),
    ('KA-5678', 'Suzuki', 'Alto', 42000)
ON CONFLICT (plate) DO NOTHING;