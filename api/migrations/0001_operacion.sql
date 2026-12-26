-- Operación: clientes, factores con vigencia, viajes con sus envíos y el
-- resultado del cálculo. Las unidades van en el nombre de cada columna.

CREATE TABLE clients (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 120),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Factores de combustible: fuente, versión y vigencia (AGENTS.md, regla 2).
CREATE TABLE fuel_factors (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    fuel            text NOT NULL CHECK (fuel ~ '^[a-z0-9_]{2,40}$'),
    unit            text NOT NULL CHECK (unit IN ('litre', 'kilogram', 'kwh')),
    ttw_kg_per_unit numeric(12, 6) NOT NULL CHECK (ttw_kg_per_unit >= 0),
    wtt_kg_per_unit numeric(12, 6) NOT NULL CHECK (wtt_kg_per_unit >= 0),
    valid_from      date NOT NULL,
    valid_to        date CHECK (valid_to IS NULL OR valid_to >= valid_from),
    source          text NOT NULL CHECK (length(btrim(source)) BETWEEN 2 AND 120),
    version         text NOT NULL CHECK (length(btrim(version)) BETWEEN 1 AND 40),
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX fuel_factors_fuel_idx ON fuel_factors (fuel, valid_from);

CREATE TABLE trips (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_date        date NOT NULL,
    vehicle          text NOT NULL CHECK (length(btrim(vehicle)) BETWEEN 2 AND 80),
    basis            text NOT NULL CHECK (basis IN ('fuel', 'intensity')),
    fuel_factor_id   uuid REFERENCES fuel_factors (id),
    fuel_used        numeric(14, 3) CHECK (fuel_used >= 0),
    intensity_wtw_g_per_tkm numeric(12, 3) CHECK (intensity_wtw_g_per_tkm >= 0),
    -- Resultado, con la fuente exacta que usó (regla 2).
    method           text NOT NULL CHECK (method IN ('primary_fuel', 'default_intensity')),
    source           text NOT NULL,
    version          text NOT NULL,
    sample           boolean NOT NULL,
    wtw_g            bigint NOT NULL CHECK (wtw_g >= 0),
    ttw_g            bigint CHECK (ttw_g >= 0),
    wtt_g            bigint CHECK (wtt_g >= 0),
    activity_tkm     double precision NOT NULL CHECK (activity_tkm >= 0),
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((basis = 'fuel') = (fuel_factor_id IS NOT NULL AND fuel_used IS NOT NULL)),
    CHECK ((basis = 'intensity') = (intensity_wtw_g_per_tkm IS NOT NULL))
);
CREATE INDEX trips_date_idx ON trips (trip_date);

CREATE TABLE shipments (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id      uuid NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    client_id    uuid NOT NULL REFERENCES clients (id),
    reference    text NOT NULL CHECK (length(btrim(reference)) BETWEEN 1 AND 60),
    mass_kg      double precision NOT NULL CHECK (mass_kg >= 0),
    distance_km  double precision NOT NULL CHECK (distance_km >= 0),
    activity_tkm double precision NOT NULL CHECK (activity_tkm >= 0),
    wtw_g        bigint NOT NULL CHECK (wtw_g >= 0),
    UNIQUE (trip_id, reference)
);
CREATE INDEX shipments_client_idx ON shipments (client_id);
