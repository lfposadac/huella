package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// El contrato y las rutas no se separan: cada ruta está en openapi.yaml y al revés.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	raw, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var documented []string
	path := ""
	for _, line := range strings.Split(string(raw), "\n") {
		if m := regexp.MustCompile(`^  (/\S+):$`).FindStringSubmatch(line); m != nil {
			path = m[1]
		} else if m := regexp.MustCompile(`^    (get|post|put|patch|delete):`).FindStringSubmatch(line); m != nil && path != "" {
			documented = append(documented, strings.ToUpper(m[1])+" "+path)
		} else if strings.HasPrefix(line, "components:") {
			break
		}
	}
	routes := append([]string(nil), routePatterns...)
	sort.Strings(documented)
	sort.Strings(routes)
	if strings.Join(documented, "|") != strings.Join(routes, "|") {
		t.Fatalf("openapi.yaml y el router no coinciden:\n documentadas: %v\n rutas:        %v", documented, routes)
	}
}

const testToken = "token-de-pruebas-con-32-caracteres!!"

type env struct {
	t  *testing.T
	ts *httptest.Server
}

func setup(t *testing.T) *env {
	t.Helper()
	dbURL, engineURL := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_ENGINE_URL")
	if dbURL == "" || engineURL == "" {
		t.Skip("TEST_DATABASE_URL y TEST_ENGINE_URL (servicio de cálculo en Rust) no definidas")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := &server{db: db, calc: newEngine(engineURL, os.Getenv("TEST_ENGINE_TOKEN")), token: testToken, log: slog.New(slog.NewTextHandler(testLog(), nil))}
	ts := httptest.NewServer(s.routes())
	t.Cleanup(ts.Close)
	return &env{t, ts}
}

func (e *env) do(method, path string, body any, token string) (int, map[string]any) {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, r)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

// expect hace la petición con el token de pruebas y exige el estado.
func (e *env) expect(want int, method, path string, body any) map[string]any {
	e.t.Helper()
	status, out := e.do(method, path, body, testToken)
	if status != want {
		e.t.Fatalf("%s %s: HTTP %d (esperaba %d): %v", method, path, status, want, out)
	}
	return out
}

// unique evita choques entre ejecuciones: la base de pruebas persiste.
func unique(prefix string) string {
	return prefix + "_" + strings.ToLower(rand.Text()[:8])
}

func TestTripIsCalculatedByTheRustServiceAndReported(t *testing.T) {
	e := setup(t)
	fuel := unique("diesel")
	client := e.expect(http.StatusCreated, "POST", "/v1/clients", map[string]any{"name": "Café del Huila"})
	cid := client["id"].(string)

	// Factor verificado (no de muestra) vigente en 2026 y otro de muestra.
	e.expect(http.StatusCreated, "POST", "/v1/factors", map[string]any{"fuel": fuel, "unit": "litre", "ttw_kg_per_unit": 2.7, "wtt_kg_per_unit": 0.7,
		"valid_from": "2026-01-01", "source": "GLEC Framework", "version": "3.1"})
	// Solapa con el anterior: no se acepta.
	e.expect(http.StatusConflict, "POST", "/v1/factors", map[string]any{"fuel": fuel, "unit": "litre", "ttw_kg_per_unit": 2.6, "wtt_kg_per_unit": 0.7,
		"valid_from": "2026-06-01", "source": "GLEC Framework", "version": "3.2"})

	trip := e.expect(http.StatusCreated, "POST", "/v1/trips", map[string]any{
		"date": "2026-03-10", "vehicle": "Tractocamión 3S2", "fuel": map[string]any{"fuel": fuel, "used": 30},
		"shipments": []map[string]any{
			{"client_id": cid, "reference": "A-1", "mass_kg": 1000, "distance_km": 100},
			{"client_id": cid, "reference": "A-2", "mass_kg": 1000, "distance_km": 200},
		},
	})
	// Mismos números que la librería, el paquete de Python y el simulador.
	if trip["wtw_g"].(float64) != 102000 || trip["source"] != "GLEC Framework" || trip["sample"] != false {
		t.Fatalf("resultado inesperado: %v", trip)
	}

	// Un viaje con intensidad de muestra no entra al reporte, pero se cuenta.
	e.expect(http.StatusCreated, "POST", "/v1/trips", map[string]any{
		"date": "2026-03-11", "vehicle": "Camión sencillo", "intensity": map[string]any{"wtw_g_per_tkm": 80, "source": "muestra", "version": "prueba"},
		"shipments": []map[string]any{{"client_id": cid, "reference": "B-1", "mass_kg": 500, "distance_km": 100}},
	})

	rep := e.expect(http.StatusOK, "GET", "/v1/reports/clients/"+cid+"?from=2026-03-01&to=2026-03-31", nil)
	if rep["wtw_kg"].(float64) != 102 || rep["shipments"].(float64) != 2 || rep["sample_shipments_excluded"].(float64) != 1 {
		t.Fatalf("reporte inesperado: %v", rep)
	}
}

func TestRejectsBadInputAndMissingToken(t *testing.T) {
	e := setup(t)
	if status, _ := e.do("GET", "/v1/clients", nil, "otro-token"); status != http.StatusUnauthorized {
		t.Fatalf("sin el token correcto: HTTP %d", status)
	}
	e.expect(http.StatusBadRequest, "POST", "/v1/trips", map[string]any{"date": "2026-03-10", "vehicle": "x1", "shipments": []any{}})
	// Sin factor vigente para la fecha.
	cid := e.expect(http.StatusCreated, "POST", "/v1/clients", map[string]any{"name": "Flores de la Sabana"})["id"]
	_, out := e.do("POST", "/v1/trips", map[string]any{"date": "2020-01-01", "vehicle": "Camión", "fuel": map[string]any{"fuel": unique("gnv"), "used": 1},
		"shipments": []map[string]any{{"client_id": cid, "reference": "X", "mass_kg": 1, "distance_km": 1}}}, testToken)
	if !strings.Contains(out["error"].(string), "no hay un factor vigente") {
		t.Fatalf("esperaba el error del factor: %v", out)
	}
	e.expect(http.StatusNotFound, "GET", "/v1/trips/no-es-un-id", nil)
}

func TestCatalogVehiclesAndRoutes(t *testing.T) {
	e := setup(t)
	fuel := unique("diesel")
	cid := e.expect(http.StatusCreated, "POST", "/v1/clients", map[string]any{"name": "Panela de Santander"})["id"]
	e.expect(http.StatusCreated, "POST", "/v1/factors", map[string]any{"fuel": fuel, "unit": "litre", "ttw_kg_per_unit": 2.7, "wtt_kg_per_unit": 0.7,
		"valid_from": "2026-01-01", "source": "GLEC Framework", "version": "3.1"})

	plate := strings.ToUpper(rand.Text()[:6])
	v := e.expect(http.StatusCreated, "POST", "/v1/vehicles", map[string]any{"plate": plate[:3] + "-" + plate[3:], "description": "Tractocamión 3S2",
		"body_type": "tractor_trailer", "fuel": fuel, "payload_kg": 34000})
	if v["plate"] != plate || v["active"] != true {
		t.Fatalf("vehículo inesperado: %v", v)
	}
	e.expect(http.StatusConflict, "POST", "/v1/vehicles", map[string]any{"plate": plate, "description": "Otro", "body_type": "van"})
	e.expect(http.StatusBadRequest, "POST", "/v1/vehicles", map[string]any{"plate": "AB", "description": "Corta", "body_type": "van"})
	e.expect(http.StatusBadRequest, "POST", "/v1/vehicles", map[string]any{"plate": "XYZ987", "description": "Bus", "body_type": "bus"})
	e.expect(http.StatusBadRequest, "POST", "/v1/vehicles", map[string]any{"plate": "XYZ988", "description": "Sin carga", "body_type": "van", "payload_kg": 0})

	rt := e.expect(http.StatusCreated, "POST", "/v1/routes", map[string]any{"name": unique("Bogotá-Bucaramanga"), "origin": "Bogotá",
		"destination": "Bucaramanga", "distance_km": 400})
	e.expect(http.StatusBadRequest, "POST", "/v1/routes", map[string]any{"name": "Sin distancia", "origin": "Cali", "destination": "Buga", "distance_km": 0})

	// Con ruta, el envío sin distancia toma la de la ruta; el vehículo queda en el viaje.
	trip := e.expect(http.StatusCreated, "POST", "/v1/trips", map[string]any{
		"date": "2026-04-02", "vehicle_id": v["id"], "route_id": rt["id"], "fuel": map[string]any{"fuel": fuel, "used": 120},
		"shipments": []map[string]any{
			{"client_id": cid, "reference": "P-1", "mass_kg": 10000},
			{"client_id": cid, "reference": "P-2", "mass_kg": 5000, "distance_km": 200},
		},
	})
	sh := trip["shipments"].([]any)
	if trip["vehicle"] != plate+" · Tractocamión 3S2" || trip["vehicle_id"] != v["id"] || trip["route_id"] != rt["id"] ||
		sh[0].(map[string]any)["distance_km"].(float64) != 400 || sh[1].(map[string]any)["distance_km"].(float64) != 200 {
		t.Fatalf("viaje inesperado: %v", trip)
	}
	// 120 L × (2,7 + 0,7) kg/L = 408 kg; 4000 + 1000 tkm.
	if trip["wtw_g"].(float64) != 408000 || trip["activity_tkm"].(float64) != 5000 {
		t.Fatalf("cálculo inesperado: %v", trip)
	}

	// Otro combustible que el del vehículo, sin distancia ni ruta, o un vehículo inactivo: no.
	e.expect(http.StatusBadRequest, "POST", "/v1/trips", map[string]any{"date": "2026-04-03", "vehicle_id": v["id"], "fuel": map[string]any{"fuel": "gnv", "used": 1},
		"shipments": []map[string]any{{"client_id": cid, "reference": "X", "mass_kg": 1, "distance_km": 1}}})
	e.expect(http.StatusBadRequest, "POST", "/v1/trips", map[string]any{"date": "2026-04-03", "vehicle": "Camión", "fuel": map[string]any{"fuel": fuel, "used": 1},
		"shipments": []map[string]any{{"client_id": cid, "reference": "X", "mass_kg": 1}}})
	e.expect(http.StatusBadRequest, "POST", "/v1/trips", map[string]any{"date": "2026-04-03", "vehicle": "Camión", "vehicle_id": v["id"],
		"fuel": map[string]any{"fuel": fuel, "used": 1}, "shipments": []map[string]any{{"client_id": cid, "reference": "X", "mass_kg": 1, "distance_km": 1}}})

	// Reporte por vehículo: emisiones, toneladas-kilómetro e intensidad del periodo.
	var row map[string]any
	status, _ := e.do("GET", "/v1/reports/vehicles?from=2026-04-01&to=2026-04-30", nil, testToken)
	if status != http.StatusOK {
		t.Fatalf("reporte: HTTP %d", status)
	}
	for _, r := range e.list("/v1/reports/vehicles?from=2026-04-01&to=2026-04-30") {
		if r["vehicle_id"] == v["id"] {
			row = r
		}
	}
	if row == nil || row["trips"].(float64) != 1 || row["wtw_kg"].(float64) != 408 || row["intensity_wtw_g_per_tkm"].(float64) != 81.6 {
		t.Fatalf("reporte por vehículo inesperado: %v", row)
	}

	off := e.expect(http.StatusOK, "PATCH", "/v1/vehicles/"+v["id"].(string), map[string]any{"active": false})
	if off["active"] != false {
		t.Fatalf("no quedó inactivo: %v", off)
	}
	e.expect(http.StatusBadRequest, "POST", "/v1/trips", map[string]any{"date": "2026-04-05", "vehicle_id": v["id"], "fuel": map[string]any{"fuel": fuel, "used": 1},
		"shipments": []map[string]any{{"client_id": cid, "reference": "X", "mass_kg": 1, "distance_km": 1}}})
	e.expect(http.StatusOK, "PATCH", "/v1/routes/"+rt["id"].(string), map[string]any{"active": false})
	e.expect(http.StatusNotFound, "PATCH", "/v1/routes/00000000-0000-4000-8000-000000000000", map[string]any{"active": true})
	// El viaje guardado no cambia aunque el catálogo cambie.
	again := e.expect(http.StatusOK, "GET", "/v1/trips/"+trip["id"].(string), nil)
	if again["vehicle"] != trip["vehicle"] {
		t.Fatalf("el viaje cambió con el catálogo: %v", again)
	}
}

// list hace un GET que devuelve un arreglo.
func (e *env) list(path string) []map[string]any {
	e.t.Helper()
	req, _ := http.NewRequest("GET", e.ts.URL+path, nil)
	req.Header.Set("Authorization", "Bearer "+testToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		e.t.Fatal(err)
	}
	return out
}

// testLog: los errores internos se ven con go test -v.
func testLog() io.Writer {
	if testing.Verbose() {
		return os.Stderr
	}
	return io.Discard
}
