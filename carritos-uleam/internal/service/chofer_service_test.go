package service

import (
	"testing"

	"uleam-transporte/internal/dominio"
	"uleam-transporte/internal/storage"
)

func TestCrearChofer_LicenciaDuplicada(t *testing.T) {
	mock := &storage.MockAlmacen{
		GetChoferByLicenciaFunc: func(licencia string) (dominio.Chofer, error) {
			return dominio.Chofer{
				ID:       1,
				Nombre:   "Carlos Mena",
				Licencia: licencia,
				Celular:  "0991112223",
				Estado:   dominio.EstadoChoferDisponible,
			}, nil
		},
		CreateChoferFunc: func(c dominio.Chofer) (dominio.Chofer, error) {
			t.Error("CreateChofer no debio ser llamado porque la licencia ya existe")
			return c, nil
		},
	}

	svc := NewChoferService(mock)
	nuevo := dominio.Chofer{
		Nombre:   "Pedro Gomez",
		Licencia: "A123456",
		Celular:  "0995556667",
		Estado:   dominio.EstadoChoferDisponible,
	}

	_, err := svc.CrearChofer(nuevo)
	if err == nil {
		t.Fatal("se esperaba un error por licencia duplicada")
	}
	if err.Error() != "ya existe un chofer con la licencia A123456" {
		t.Fatalf("mensaje de error incorrecto: %v", err)
	}
}

func TestCrearChofer_Exitoso(t *testing.T) {
	mock := &storage.MockAlmacen{
		GetChoferByLicenciaFunc: func(licencia string) (dominio.Chofer, error) {
			return dominio.Chofer{}, storage.ErrNotFound
		},
		CreateChoferFunc: func(c dominio.Chofer) (dominio.Chofer, error) {
			c.ID = 1
			return c, nil
		},
	}

	svc := NewChoferService(mock)
	nuevo := dominio.Chofer{
		Nombre:   "Pedro Gomez",
		Licencia: "X999999",
		Celular:  "0995556667",
		Estado:   dominio.EstadoChoferDisponible,
	}

	creado, err := svc.CrearChofer(nuevo)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if creado.ID != 1 {
		t.Fatalf("se esperaba ID 1, se obtuvo %d", creado.ID)
	}
	if creado.Nombre != "Pedro Gomez" {
		t.Fatalf("se esperaba nombre 'Pedro Gomez', se obtuvo %s", creado.Nombre)
	}
}
