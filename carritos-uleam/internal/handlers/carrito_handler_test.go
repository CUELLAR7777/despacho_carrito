package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"uleam-transporte/internal/middleware"
	"uleam-transporte/internal/storage"
)

func TestCarritoCreate_Unauthorized(t *testing.T) {
	fake := storage.NewMemoriaAlmacen()
	handler := NewCarritoHandler(fake)

	r := chi.NewRouter()
	r.With(middleware.AuthMiddleware).Post("/api/v1/carritos", handler.Create)

	req := httptest.NewRequest("POST", "/api/v1/carritos", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 Unauthorized, se obtuvo %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("error al decodificar respuesta JSON: %v", err)
	}
	if body["error"] != "no autorizado" {
		t.Fatalf("mensaje de error incorrecto: %v", body["error"])
	}
}

func TestCarritoCreate_Success(t *testing.T) {
	fake := storage.NewMemoriaAlmacen()
	handler := NewCarritoHandler(fake)

	r := chi.NewRouter()
	r.With(middleware.AuthMiddleware).Post("/api/v1/carritos", handler.Create)

	bodyJSON := `{"numero_carrito": 999, "estado_carrito": "Disponible", "capacidad_pasajeros": 20, "color": "Rojo"}`
	req := httptest.NewRequest("POST", "/api/v1/carritos", strings.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+middleware.FixedToken)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 Created, se obtuvo %d. Body: %s", rec.Code, rec.Body.String())
	}

	var carrito map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&carrito); err != nil {
		t.Fatalf("error al decodificar respuesta JSON: %v", err)
	}

	numero, ok := carrito["numero_carrito"].(float64)
	if !ok || int(numero) != 999 {
		t.Fatalf("se esperaba numero_carrito 999, se obtuvo %v", carrito["numero_carrito"])
	}
}
