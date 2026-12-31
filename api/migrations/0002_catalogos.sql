-- Vehículos y rutas como catálogos. El viaje los referencia y además guarda
-- el texto del vehículo tal como era ese día, para que un cambio en el
-- catálogo no reescriba viajes pasados.

CREATE TABLE vehicles (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plate       text NOT NULL UNIQUE CHECK (plate ~ '^[A-Z0-9]{3,10}$'),
    description text NOT NULL CHECK (length(btrim(description)) BETWEEN 2 AND 80),
    body_type   text NOT NULL CHECK (body_type IN ('van', 'rigid_truck', 'tractor_trailer')),
    -- Combustible del vehículo: un viaje con dato primario debe usar este.
    fuel        text CHECK (fuel IS NULL OR fuel ~ '^[a-z0-9_]{2,40}$'),
    payload_kg  double precision CHECK (payload_kg IS NULL OR payload_kg > 0),
    active      boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE routes (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL UNIQUE CHECK (length(btrim(name)) BETWEEN 2 AND 80),
    origin      text NOT NULL CHECK (length(btrim(origin)) BETWEEN 2 AND 80),
    destination text NOT NULL CHECK (length(btrim(destination)) BETWEEN 2 AND 80),
    distance_km double precision NOT NULL CHECK (distance_km > 0),
    active      boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE trips
    ADD COLUMN vehicle_id uuid REFERENCES vehicles (id),
    ADD COLUMN route_id   uuid REFERENCES routes (id);
CREATE INDEX trips_vehicle_idx ON trips (vehicle_id, trip_date);
