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

// testLog: los errores internos se ven con go test -v.
func testLog() io.Writer {
	if testing.Verbose() {
		return os.Stderr
	}
	return io.Discard
}
