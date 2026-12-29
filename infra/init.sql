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

CREATE TABLE IF NOT EXISTS documents (
    id          SERIAL PRIMARY KEY,
    plate       TEXT NOT NULL REFERENCES vehicles(plate) ON DELETE CASCADE,
    doc_type    TEXT NOT NULL CHECK (doc_type IN ('revenue_license', 'insurance', 'emission_test')),
    expiry_date DATE NOT NULL
);

INSERT INTO documents (plate, doc_type, expiry_date) VALUES
    ('CAB-1234', 'revenue_license', '2027-03-31'),
    ('CAB-1234', 'insurance',       '2027-01-15'),
    ('KA-5678',  'emission_test',   '2026-12-31');