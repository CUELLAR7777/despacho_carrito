package storage

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"uleam-transporte/internal/dominio"
)

func setupSQLiteMemory(t *testing.T) *SQLiteAlmacen {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("error al abrir base de datos en memoria: %v", err)
	}
	db.Exec("PRAGMA foreign_keys = ON")
	s := NewSQLiteAlmacen(db)
	if err := s.Migrate(); err != nil {
		t.Fatalf("error en AutoMigrate: %v", err)
	}
	return s
}

func TestSQLiteAlmacen_CrearYListarCarrito(t *testing.T) {
	almacen := setupSQLiteMemory(t)

	original := dominio.Carrito{
		Numero:             777,
		Estado:             dominio.EstadoDisponible,
		CapacidadPasajeros: 25,
		Color:              "Negro",
	}

	if err := almacen.CreateCarrito(original); err != nil {
		t.Fatalf("error al crear carrito: %v", err)
	}

	carritos, err := almacen.GetAllCarritos()
	if err != nil {
		t.Fatalf("error al listar carritos: %v", err)
	}

	if len(carritos) != 1 {
		t.Fatalf("se esperaba 1 carrito, se encontraron %d", len(carritos))
	}

	obtenido := carritos[0]
	if obtenido.Numero != original.Numero {
		t.Fatalf("numero_carrito: esperado %d, obtenido %d", original.Numero, obtenido.Numero)
	}
	if obtenido.Estado != original.Estado {
		t.Fatalf("estado_carrito: esperado %s, obtenido %s", original.Estado, obtenido.Estado)
	}
	if obtenido.CapacidadPasajeros != original.CapacidadPasajeros {
		t.Fatalf("capacidad_pasajeros: esperado %d, obtenido %d", original.CapacidadPasajeros, obtenido.CapacidadPasajeros)
	}
	if obtenido.Color != original.Color {
		t.Fatalf("color: esperado %s, obtenido %s", original.Color, obtenido.Color)
	}
}

func TestSQLiteAlmacen_GetCarritoByNumero(t *testing.T) {
	almacen := setupSQLiteMemory(t)

	original := dominio.Carrito{
		Numero:             333,
		Estado:             dominio.EstadoEnViaje,
		CapacidadPasajeros: 18,
		Color:              "Azul",
	}

	if err := almacen.CreateCarrito(original); err != nil {
		t.Fatalf("error al crear carrito: %v", err)
	}

	obtenido, err := almacen.GetCarritoByNumero(333)
	if err != nil {
		t.Fatalf("error al obtener carrito: %v", err)
	}

	if obtenido.Numero != original.Numero {
		t.Fatalf("numero_carrito: esperado %d, obtenido %d", original.Numero, obtenido.Numero)
	}
	if obtenido.Color != original.Color {
		t.Fatalf("color: esperado %s, obtenido %s", original.Color, obtenido.Color)
	}
}
