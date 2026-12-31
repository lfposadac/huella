package main

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---------- vehículos ----------

var plateRE = regexp.MustCompile(`^[A-Z0-9]{3,10}$`)

type vehicle struct {
	ID          string   `json:"id"`
	Plate       string   `json:"plate"`
	Description string   `json:"description"`
	BodyType    string   `json:"body_type"`
	Fuel        *string  `json:"fuel"`
	PayloadKg   *float64 `json:"payload_kg"`
	Active      bool     `json:"active"`
}

var bodyTypes = map[string]bool{"van": true, "rigid_truck": true, "tractor_trailer": true}

const vehicleCols = `id, plate, description, body_type, fuel, payload_kg, active`

func (s *server) listVehicles(r *http.Request) (int, any, error) {
	rows, err := s.db.Query(r.Context(), `SELECT `+vehicleCols+` FROM vehicles ORDER BY active DESC, plate LIMIT 1000`)
	if err != nil {
		return 0, nil, err
	}
	out, err := collect[vehicle](rows)
	return http.StatusOK, out, err
}

func (s *server) createVehicle(r *http.Request) (int, any, error) {
	var in vehicle
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	in.Plate = strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(trimmed(in.Plate), " ", ""), "-", ""))
	in.Description = trimmed(in.Description)
	switch {
	case !plateRE.MatchString(in.Plate):
		return 0, nil, bad("plate: letras y números, de 3 a 10")
	case len([]rune(in.Description)) < 2 || len([]rune(in.Description)) > 80:
		return 0, nil, bad("description: de 2 a 80 caracteres")
	case !bodyTypes[in.BodyType]:
		return 0, nil, bad("body_type: van, rigid_truck o tractor_trailer")
	case in.Fuel != nil && !fuelRE.MatchString(*in.Fuel):
		return 0, nil, bad("fuel: minúsculas, números y _ (2 a 40)")
	case in.PayloadKg != nil && (!finite(*in.PayloadKg) || *in.PayloadKg == 0):
		return 0, nil, bad("payload_kg: número finito mayor que cero")
	}
	err := s.db.QueryRow(r.Context(), `INSERT INTO vehicles (plate, description, body_type, fuel, payload_kg) VALUES ($1,$2,$3,$4,$5)
		RETURNING `+vehicleCols, in.Plate, in.Description, in.BodyType, in.Fuel, in.PayloadKg).
		Scan(&in.ID, &in.Plate, &in.Description, &in.BodyType, &in.Fuel, &in.PayloadKg, &in.Active)
	if isUnique(err) {
		return 0, nil, &apiError{http.StatusConflict, "ya hay un vehículo con esa placa"}
	}
	return http.StatusCreated, in, err
}

func (s *server) updateVehicle(r *http.Request) (int, any, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, nil, err
	}
	var in struct {
		Active *bool `json:"active"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	if in.Active == nil {
		return 0, nil, bad("active: true o false")
	}
	var v vehicle
	err = s.db.QueryRow(r.Context(), `UPDATE vehicles SET active=$2 WHERE id=$1 RETURNING `+vehicleCols, id, *in.Active).
		Scan(&v.ID, &v.Plate, &v.Description, &v.BodyType, &v.Fuel, &v.PayloadKg, &v.Active)
	return http.StatusOK, v, err
}

// ---------- rutas ----------

type route struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Origin      string  `json:"origin"`
	Destination string  `json:"destination"`
	DistanceKm  float64 `json:"distance_km"`
	Active      bool    `json:"active"`
}

const routeCols = `id, name, origin, destination, distance_km, active`

func (s *server) listRoutes(r *http.Request) (int, any, error) {
	rows, err := s.db.Query(r.Context(), `SELECT `+routeCols+` FROM routes ORDER BY active DESC, name LIMIT 1000`)
	if err != nil {
		return 0, nil, err
	}
	out, err := collect[route](rows)
	return http.StatusOK, out, err
}

func (s *server) createRoute(r *http.Request) (int, any, error) {
	var in route
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	in.Name, in.Origin, in.Destination = trimmed(in.Name), trimmed(in.Origin), trimmed(in.Destination)
	for _, f := range []struct{ name, v string }{{"name", in.Name}, {"origin", in.Origin}, {"destination", in.Destination}} {
		if n := len([]rune(f.v)); n < 2 || n > 80 {
			return 0, nil, bad(f.name + ": de 2 a 80 caracteres")
		}
	}
	if !finite(in.DistanceKm) || in.DistanceKm == 0 {
		return 0, nil, bad("distance_km: número finito mayor que cero")
	}
	err := s.db.QueryRow(r.Context(), `INSERT INTO routes (name, origin, destination, distance_km) VALUES ($1,$2,$3,$4)
		RETURNING `+routeCols, in.Name, in.Origin, in.Destination, in.DistanceKm).
		Scan(&in.ID, &in.Name, &in.Origin, &in.Destination, &in.DistanceKm, &in.Active)
	if isUnique(err) {
		return 0, nil, &apiError{http.StatusConflict, "ya hay una ruta con ese nombre"}
	}
	return http.StatusCreated, in, err
}

func (s *server) updateRoute(r *http.Request) (int, any, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, nil, err
	}
	var in struct {
		Active *bool `json:"active"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	if in.Active == nil {
		return 0, nil, bad("active: true o false")
	}
	var rt route
	err = s.db.QueryRow(r.Context(), `UPDATE routes SET active=$2 WHERE id=$1 RETURNING `+routeCols, id, *in.Active).
		Scan(&rt.ID, &rt.Name, &rt.Origin, &rt.Destination, &rt.DistanceKm, &rt.Active)
	return http.StatusOK, rt, err
}

// ---------- reporte por vehículo ----------

type vehicleReport struct {
	VehicleID      string   `json:"vehicle_id"`
	Plate          string   `json:"plate"`
	Description    string   `json:"description"`
	Trips          int      `json:"trips"`
	ActivityTkm    float64  `json:"activity_tkm"`
	WTWKg          float64  `json:"wtw_kg"`
	IntensityGTkm  *float64 `json:"intensity_wtw_g_per_tkm"`
	SampleExcluded int      `json:"sample_trips_excluded"`
}

// vehiclesReport suma por vehículo del catálogo los viajes de un periodo. Como
// en el reporte por cliente, lo calculado con factores de muestra no se suma.
// La intensidad es la suma de emisiones sobre la suma de toneladas-kilómetro:
// un cociente de totales que ya calculó el servicio de Rust, no un recálculo.
func (s *server) vehiclesReport(r *http.Request) (int, any, error) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if !validDate(from) || !validDate(to) || to < from {
		return 0, nil, bad("from y to: fechas AAAA-MM-DD, con to no anterior a from")
	}
	rows, err := s.db.Query(r.Context(), `SELECT v.id, v.plate, v.description,
		count(t.id) FILTER (WHERE NOT t.sample),
		COALESCE(sum(t.activity_tkm) FILTER (WHERE NOT t.sample), 0),
		COALESCE(sum(t.wtw_g) FILTER (WHERE NOT t.sample), 0)::bigint,
		count(t.id) FILTER (WHERE t.sample)
		FROM vehicles v LEFT JOIN trips t ON t.vehicle_id = v.id AND t.trip_date BETWEEN $1::date AND $2::date
		GROUP BY v.id ORDER BY v.plate`, from, to)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	out := []vehicleReport{}
	for rows.Next() {
		var v vehicleReport
		var grams int64
		if err := rows.Scan(&v.VehicleID, &v.Plate, &v.Description, &v.Trips, &v.ActivityTkm, &grams, &v.SampleExcluded); err != nil {
			return 0, nil, err
		}
		v.WTWKg = float64(grams) / 1000
		if v.ActivityTkm > 0 {
			i := roundTo(float64(grams)/v.ActivityTkm, 1)
			v.IntensityGTkm = &i
		}
		out = append(out, v)
	}
	return http.StatusOK, out, rows.Err()
}

// resolveCatalog completa el viaje con lo que dicen el vehículo y la ruta del
// catálogo: el texto del vehículo tal como es hoy (queda en el viaje), el
// combustible que debe usar el dato primario y la distancia de los envíos que
// no la traen.
func resolveCatalog(ctx context.Context, tx pgx.Tx, in *tripIn) error {
	if in.VehicleID != nil {
		var plate, desc string
		var fuel *string
		var active bool
		err := tx.QueryRow(ctx, `SELECT plate, description, fuel, active FROM vehicles WHERE id=$1`, *in.VehicleID).Scan(&plate, &desc, &fuel, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			return bad("vehicle_id: no está en el catálogo")
		} else if err != nil {
			return err
		}
		if !active {
			return bad("el vehículo " + plate + " está inactivo")
		}
		if fuel != nil && in.Fuel != nil && in.Fuel.Fuel != *fuel {
			return bad("el vehículo " + plate + " usa " + *fuel + ", no " + in.Fuel.Fuel)
		}
		in.Vehicle = plate + " · " + desc
		if r := []rune(in.Vehicle); len(r) > 80 {
			in.Vehicle = string(r[:80])
		}
	}
	if in.RouteID != nil {
		var km float64
		var active bool
		err := tx.QueryRow(ctx, `SELECT distance_km, active FROM routes WHERE id=$1`, *in.RouteID).Scan(&km, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			return bad("route_id: no está en el catálogo")
		} else if err != nil {
			return err
		}
		if !active {
			return bad("la ruta está inactiva")
		}
		for i := range in.Shipments {
			if in.Shipments[i].DistanceKm == nil {
				in.Shipments[i].DistanceKm = &km
			}
		}
	}
	return nil
}
