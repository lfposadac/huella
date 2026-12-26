package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Calculator calcula las emisiones de un viaje. La implementación real llama
// al servicio de Rust (crates/http): la API nunca recalcula (AGENTS.md, regla 1).
type Calculator interface {
	Calculate(ctx context.Context, in calcInput) (calcOutput, error)
}

type calcShipment struct {
	ID         string  `json:"id"`
	MassKg     float64 `json:"mass_kg"`
	DistanceKm float64 `json:"distance_km"`
}

type calcFuel struct {
	Fuel         string  `json:"fuel"`
	Unit         string  `json:"unit"`
	Used         float64 `json:"used"`
	TTWKgPerUnit float64 `json:"ttw_kg_per_unit"`
	WTTKgPerUnit float64 `json:"wtt_kg_per_unit"`
	Source       string  `json:"source"`
	Version      string  `json:"version"`
}

type calcIntensity struct {
	WTWGPerTkm float64 `json:"wtw_g_per_tkm"`
	Vehicle    string  `json:"vehicle"`
	Source     string  `json:"source"`
	Version    string  `json:"version"`
}

type calcInput struct {
	Shipments []calcShipment `json:"shipments"`
	Fuel      *calcFuel      `json:"fuel,omitempty"`
	Intensity *calcIntensity `json:"intensity,omitempty"`
}

type calcOutput struct {
	Method      string  `json:"method"`
	Source      string  `json:"source"`
	Version     string  `json:"version"`
	Sample      bool    `json:"sample"`
	WTWG        int64   `json:"wtw_g"`
	TTWG        *int64  `json:"ttw_g"`
	WTTG        *int64  `json:"wtt_g"`
	Tkm         float64 `json:"tkm"`
	Allocations []struct {
		Shipment string  `json:"shipment"`
		Tkm      float64 `json:"tkm"`
		WTWG     int64   `json:"wtw_g"`
	} `json:"allocations"`
}

// engineError es un rechazo del cálculo (entrada inválida): va al usuario.
type engineError struct{ Message string }

func (e *engineError) Error() string { return e.Message }

type engineClient struct {
	url, token string
	http       *http.Client
}

func newEngine(url, token string) *engineClient {
	return &engineClient{url: url, token: token, http: &http.Client{Timeout: 10 * time.Second}}
}

func (e *engineClient) Calculate(ctx context.Context, in calcInput) (calcOutput, error) {
	var out calcOutput
	body, err := json.Marshal(in)
	if err != nil {
		return out, err
	}
	// La URL sale de ENGINE_URL (configuración del servidor), nunca de quien llama.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url+"/v1/calculate", bytes.NewReader(body)) // #nosec G704 -- URL de configuración
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.token != "" {
		req.Header.Set("Authorization", "Bearer "+e.token)
	}
	res, err := e.http.Do(req) // #nosec G704 -- URL de configuración
	if err != nil {
		return out, fmt.Errorf("servicio de cálculo: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return out, err
	}
	switch {
	case res.StatusCode == http.StatusBadRequest:
		var p struct{ Error string }
		_ = json.Unmarshal(raw, &p)
		return out, &engineError{p.Error}
	case res.StatusCode != http.StatusOK:
		return out, fmt.Errorf("servicio de cálculo: HTTP %d", res.StatusCode)
	}
	return out, json.Unmarshal(raw, &out)
}
