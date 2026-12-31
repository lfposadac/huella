package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	db    *pgxpool.Pool
	calc  Calculator
	token string
	log   *slog.Logger
}

type factor struct {
	ID           string  `json:"id"`
	Fuel         string  `json:"fuel"`
	Unit         string  `json:"unit"`
	TTWKgPerUnit float64 `json:"ttw_kg_per_unit"`
	WTTKgPerUnit float64 `json:"wtt_kg_per_unit"`
	ValidFrom    string  `json:"valid_from"`
	ValidTo      string  `json:"valid_to,omitempty"`
	Source       string  `json:"source"`
	Version      string  `json:"version"`
}

// apiError es un error para quien llama, con su estado HTTP.
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return e.message }

func bad(msg string) error { return &apiError{http.StatusBadRequest, msg} }

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	for pattern, h := range map[string]func(*http.Request) (int, any, error){
		"GET /v1/clients":              s.listClients,
		"POST /v1/clients":             s.createClient,
		"GET /v1/factors":              s.listFactors,
		"POST /v1/factors":             s.createFactor,
		"POST /v1/trips":               s.createTrip,
		"GET /v1/trips/{id}":           s.getTrip,
		"GET /v1/reports/clients/{id}": s.clientReport,
		"GET /v1/vehicles":             s.listVehicles,
		"POST /v1/vehicles":            s.createVehicle,
		"PATCH /v1/vehicles/{id}":      s.updateVehicle,
		"GET /v1/routes":               s.listRoutes,
		"POST /v1/routes":              s.createRoute,
		"PATCH /v1/routes/{id}":        s.updateRoute,
		"GET /v1/reports/vehicles":     s.vehiclesReport,
	} {
		mux.Handle(pattern, s.auth(s.json(h)))
	}
	return securityHeaders(mux)
}

// Las rutas de la API, para compararlas con openapi.yaml.
var routePatterns = []string{
	"GET /healthz", "GET /v1/clients", "POST /v1/clients", "GET /v1/factors", "POST /v1/factors",
	"POST /v1/trips", "GET /v1/trips/{id}", "GET /v1/reports/clients/{id}",
	"GET /v1/vehicles", "POST /v1/vehicles", "PATCH /v1/vehicles/{id}",
	"GET /v1/routes", "POST /v1/routes", "PATCH /v1/routes/{id}", "GET /v1/reports/vehicles",
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
		next.ServeHTTP(w, r)
	})
}

func (s *server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(given), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "token inválido"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) json(h func(*http.Request) (int, any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, body, err := h(r)
		if err != nil {
			var ae *apiError
			var ee *engineError
			var pe *pgconn.PgError
			switch {
			case errors.As(err, &ae):
				writeJSON(w, ae.status, map[string]string{"error": ae.message})
			case errors.As(err, &ee):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": ee.Message})
			case isNotFound(err):
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "no encontrado"})
			case errors.As(err, &pe) && pe.Code == "23503":
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "referencia a un registro que no existe"})
			default:
				// El detalle queda en el log del servidor; al cliente, un mensaje genérico.
				s.log.Error("petición fallida", "ruta", r.Pattern, "error", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error interno"})
			}
			return
		}
		writeJSON(w, status, body)
	})
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return bad("JSON inválido: " + err.Error())
	}
	return nil
}

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func pathID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !uuidRE.MatchString(id) {
		return "", errNotFound
	}
	return id, nil
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 }

// ---------- clientes ----------

type client struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *server) listClients(r *http.Request) (int, any, error) {
	rows, err := s.db.Query(r.Context(), `SELECT id, name FROM clients ORDER BY name LIMIT 500`)
	if err != nil {
		return 0, nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[client])
	return http.StatusOK, out, err
}

func (s *server) createClient(r *http.Request) (int, any, error) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	in.Name = trimmed(in.Name)
	if n := len([]rune(in.Name)); n < 2 || n > 120 {
		return 0, nil, bad("el nombre tiene de 2 a 120 caracteres")
	}
	var c client
	err := s.db.QueryRow(r.Context(), `INSERT INTO clients (name) VALUES ($1) RETURNING id, name`, in.Name).Scan(&c.ID, &c.Name)
	return http.StatusCreated, c, err
}

// ---------- factores ----------

var fuelRE = regexp.MustCompile(`^[a-z0-9_]{2,40}$`)

func (s *server) listFactors(r *http.Request) (int, any, error) {
	rows, err := s.db.Query(r.Context(), `SELECT id, fuel, unit, ttw_kg_per_unit::float8, wtt_kg_per_unit::float8, valid_from::text,
		COALESCE(valid_to::text, ''), source, version FROM fuel_factors ORDER BY fuel, valid_from`)
	if err != nil {
		return 0, nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[factor])
	return http.StatusOK, out, err
}

func (s *server) createFactor(r *http.Request) (int, any, error) {
	var f factor
	if err := decode(r, &f); err != nil {
		return 0, nil, err
	}
	f.Source, f.Version = trimmed(f.Source), trimmed(f.Version)
	switch {
	case !fuelRE.MatchString(f.Fuel):
		return 0, nil, bad("fuel: minúsculas, números y _ (2 a 40)")
	case f.Unit != "litre" && f.Unit != "kilogram" && f.Unit != "kwh":
		return 0, nil, bad("unit: litre, kilogram o kwh")
	case !finite(f.TTWKgPerUnit) || !finite(f.WTTKgPerUnit):
		return 0, nil, bad("los factores son números finitos no negativos")
	case !validDate(f.ValidFrom) || (f.ValidTo != "" && (!validDate(f.ValidTo) || f.ValidTo < f.ValidFrom)):
		return 0, nil, bad("vigencia inválida: fechas AAAA-MM-DD y valid_to no anterior a valid_from")
	case len(f.Source) < 2 || f.Version == "":
		return 0, nil, bad("cada factor lleva su fuente y su versión")
	}
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		// Para una fecha hay un solo factor por combustible: sin solapes.
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext($1))`, f.Fuel); err != nil {
			return err
		}
		var overlap bool
		var validTo any
		if f.ValidTo != "" {
			validTo = f.ValidTo
		}
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM fuel_factors WHERE fuel=$1
			AND daterange(valid_from, valid_to, '[]') && daterange($2::date, $3::date, '[]'))`, f.Fuel, f.ValidFrom, validTo).Scan(&overlap); err != nil {
			return err
		}
		if overlap {
			return &apiError{http.StatusConflict, "la vigencia se solapa con otro factor del mismo combustible"}
		}
		return tx.QueryRow(r.Context(), `INSERT INTO fuel_factors (fuel, unit, ttw_kg_per_unit, wtt_kg_per_unit, valid_from, valid_to, source, version)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`, f.Fuel, f.Unit, f.TTWKgPerUnit, f.WTTKgPerUnit, f.ValidFrom, validTo, f.Source, f.Version).Scan(&f.ID)
	})
	return http.StatusCreated, f, err
}

// ---------- viajes ----------

type shipmentIn struct {
	ClientID  string  `json:"client_id"`
	Reference string  `json:"reference"`
	MassKg    float64 `json:"mass_kg"`
	// DistanceKm puede faltar si el viaje lleva ruta: entonces es la de la ruta.
	DistanceKm *float64 `json:"distance_km"`
}

type tripIn struct {
	Date      string  `json:"date"`
	Vehicle   string  `json:"vehicle"`
	VehicleID *string `json:"vehicle_id"`
	RouteID   *string `json:"route_id"`
	Fuel      *struct {
		Fuel string  `json:"fuel"`
		Used float64 `json:"used"`
	} `json:"fuel"`
	Intensity *struct {
		WTWGPerTkm float64 `json:"wtw_g_per_tkm"`
		Source     string  `json:"source"`
		Version    string  `json:"version"`
	} `json:"intensity"`
	Shipments []shipmentIn `json:"shipments"`
}

type shipmentOut struct {
	ID          string  `json:"id"`
	ClientID    string  `json:"client_id"`
	Reference   string  `json:"reference"`
	MassKg      float64 `json:"mass_kg"`
	DistanceKm  float64 `json:"distance_km"`
	ActivityTkm float64 `json:"activity_tkm"`
	WTWG        int64   `json:"wtw_g"`
}

type tripOut struct {
	ID           string        `json:"id"`
	Date         string        `json:"date"`
	Vehicle      string        `json:"vehicle"`
	VehicleID    *string       `json:"vehicle_id"`
	RouteID      *string       `json:"route_id"`
	Basis        string        `json:"basis"`
	FuelFactorID *string       `json:"fuel_factor_id"`
	Method       string        `json:"method"`
	Source       string        `json:"source"`
	Version      string        `json:"version"`
	Sample       bool          `json:"sample"`
	WTWG         int64         `json:"wtw_g"`
	TTWG         *int64        `json:"ttw_g"`
	WTTG         *int64        `json:"wtt_g"`
	ActivityTkm  float64       `json:"activity_tkm"`
	Shipments    []shipmentOut `json:"shipments"`
}

func (in *tripIn) validate() error {
	in.Vehicle = trimmed(in.Vehicle)
	switch {
	case !validDate(in.Date):
		return bad("date: fecha AAAA-MM-DD")
	case (in.Vehicle == "") == (in.VehicleID == nil):
		return bad("pasa el vehículo del catálogo (vehicle_id) o su descripción (vehicle), no los dos")
	case in.VehicleID == nil && (len([]rune(in.Vehicle)) < 2 || len([]rune(in.Vehicle)) > 80):
		return bad("vehicle: de 2 a 80 caracteres")
	case in.VehicleID != nil && !uuidRE.MatchString(*in.VehicleID):
		return bad("vehicle_id: no es un id")
	case in.RouteID != nil && !uuidRE.MatchString(*in.RouteID):
		return bad("route_id: no es un id")
	case (in.Fuel == nil) == (in.Intensity == nil):
		return bad("pasa exactamente una base: fuel o intensity")
	case len(in.Shipments) == 0 || len(in.Shipments) > 1000:
		return bad("el viaje lleva de 1 a 1000 envíos")
	}
	seen := map[string]bool{}
	for i := range in.Shipments {
		sh := &in.Shipments[i]
		sh.Reference = trimmed(sh.Reference)
		if !uuidRE.MatchString(sh.ClientID) || sh.Reference == "" || len(sh.Reference) > 60 || seen[sh.Reference] {
			return bad("cada envío lleva client_id, y una referencia única de hasta 60 caracteres")
		}
		if sh.DistanceKm == nil && in.RouteID == nil {
			return bad("cada envío lleva distance_km, salvo que el viaje lleve ruta")
		}
		if !finite(sh.MassKg) || (sh.DistanceKm != nil && !finite(*sh.DistanceKm)) {
			return bad("mass_kg y distance_km son números finitos no negativos")
		}
		seen[sh.Reference] = true
	}
	return nil
}

func (s *server) createTrip(r *http.Request) (int, any, error) {
	var in tripIn
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	if err := in.validate(); err != nil {
		return 0, nil, err
	}
	var id string
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if err := resolveCatalog(r.Context(), tx, &in); err != nil {
			return err
		}
		calc := calcInput{}
		for _, sh := range in.Shipments {
			calc.Shipments = append(calc.Shipments, calcShipment{ID: sh.Reference, MassKg: sh.MassKg, DistanceKm: *sh.DistanceKm})
		}
		var factorID *string
		var fuelUsed, intensity *float64
		basis := "intensity"
		if in.Fuel != nil {
			basis = "fuel"
			f, err := fuelFactor(r.Context(), tx, in.Fuel.Fuel, in.Date)
			if errors.Is(err, pgx.ErrNoRows) {
				return bad("no hay un factor vigente de " + in.Fuel.Fuel + " para " + in.Date)
			} else if err != nil {
				return err
			}
			factorID, fuelUsed = &f.ID, &in.Fuel.Used
			calc.Fuel = &calcFuel{Fuel: f.Fuel, Unit: f.Unit, Used: in.Fuel.Used, TTWKgPerUnit: f.TTWKgPerUnit,
				WTTKgPerUnit: f.WTTKgPerUnit, Source: f.Source, Version: f.Version}
		} else {
			intensity = &in.Intensity.WTWGPerTkm
			calc.Intensity = &calcIntensity{WTWGPerTkm: in.Intensity.WTWGPerTkm, Vehicle: in.Vehicle,
				Source: trimmed(in.Intensity.Source), Version: trimmed(in.Intensity.Version)}
		}
		res, err := s.calc.Calculate(r.Context(), calc)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `INSERT INTO trips (trip_date, vehicle, vehicle_id, route_id, basis, fuel_factor_id, fuel_used,
			intensity_wtw_g_per_tkm, method, source, version, sample, wtw_g, ttw_g, wtt_g, activity_tkm)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id`,
			in.Date, in.Vehicle, in.VehicleID, in.RouteID, basis, factorID, fuelUsed, intensity, res.Method, res.Source, res.Version, res.Sample,
			res.WTWG, res.TTWG, res.WTTG, res.Tkm).Scan(&id); err != nil {
			return err
		}
		alloc := map[string]int{}
		for i, a := range res.Allocations {
			alloc[a.Shipment] = i
		}
		for _, sh := range in.Shipments {
			i, ok := alloc[sh.Reference]
			if !ok {
				return errors.New("el cálculo no devolvió la asignación de " + sh.Reference)
			}
			a := res.Allocations[i]
			if _, err := tx.Exec(r.Context(), `INSERT INTO shipments (trip_id, client_id, reference, mass_kg, distance_km, activity_tkm, wtw_g)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, sh.ClientID, sh.Reference, sh.MassKg, *sh.DistanceKm, a.Tkm, a.WTWG); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	t, err := s.loadTrip(r.Context(), id)
	return http.StatusCreated, t, err
}

func (s *server) loadTrip(ctx context.Context, id string) (tripOut, error) {
	var t tripOut
	err := s.db.QueryRow(ctx, `SELECT id, trip_date::text, vehicle, vehicle_id::text, route_id::text, basis, fuel_factor_id::text, method,
		source, version, sample, wtw_g, ttw_g, wtt_g, activity_tkm FROM trips WHERE id=$1`, id).
		Scan(&t.ID, &t.Date, &t.Vehicle, &t.VehicleID, &t.RouteID, &t.Basis, &t.FuelFactorID, &t.Method, &t.Source, &t.Version, &t.Sample,
			&t.WTWG, &t.TTWG, &t.WTTG, &t.ActivityTkm)
	if err != nil {
		return t, err
	}
	rows, err := s.db.Query(ctx, `SELECT id, client_id, reference, mass_kg, distance_km, activity_tkm, wtw_g FROM shipments WHERE trip_id=$1 ORDER BY reference`, id)
	if err != nil {
		return t, err
	}
	t.Shipments, err = pgx.CollectRows(rows, pgx.RowToStructByPos[shipmentOut])
	return t, err
}

func (s *server) getTrip(r *http.Request) (int, any, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, nil, err
	}
	t, err := s.loadTrip(r.Context(), id)
	return http.StatusOK, t, err
}

// ---------- reportes ----------

type clientReport struct {
	ClientID       string  `json:"client_id"`
	ClientName     string  `json:"client_name"`
	From           string  `json:"from"`
	To             string  `json:"to"`
	Shipments      int     `json:"shipments"`
	ActivityTkm    float64 `json:"activity_tkm"`
	WTWKg          float64 `json:"wtw_kg"`
	SampleExcluded int     `json:"sample_shipments_excluded"`
}

// clientReport suma las emisiones asignadas a un cliente en un periodo. Los
// envíos calculados con factores de muestra no entran (AGENTS.md, regla 3):
// se cuentan aparte para que se vea que faltan.
func (s *server) clientReport(r *http.Request) (int, any, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, nil, err
	}
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if !validDate(from) || !validDate(to) || to < from {
		return 0, nil, bad("from y to: fechas AAAA-MM-DD, con to no anterior a from")
	}
	rep := clientReport{ClientID: id, From: from, To: to}
	if err := s.db.QueryRow(r.Context(), `SELECT name FROM clients WHERE id=$1`, id).Scan(&rep.ClientName); err != nil {
		return 0, nil, err
	}
	var grams int64
	err = s.db.QueryRow(r.Context(), `SELECT
		count(*) FILTER (WHERE NOT t.sample),
		COALESCE(sum(s.activity_tkm) FILTER (WHERE NOT t.sample), 0),
		COALESCE(sum(s.wtw_g) FILTER (WHERE NOT t.sample), 0)::bigint,
		count(*) FILTER (WHERE t.sample)
		FROM shipments s JOIN trips t ON t.id = s.trip_id
		WHERE s.client_id=$1 AND t.trip_date BETWEEN $2::date AND $3::date`, id, from, to).
		Scan(&rep.Shipments, &rep.ActivityTkm, &grams, &rep.SampleExcluded)
	rep.WTWKg = float64(grams) / 1000
	return http.StatusOK, rep, err
}
