package dominio

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type EstadoCarrito string

const (
	EstadoDisponible    EstadoCarrito = "Disponible"
	EstadoEnViaje       EstadoCarrito = "En Viaje"
	EstadoMantenimiento EstadoCarrito = "Mantenimiento"
)

func (e EstadoCarrito) Valid() bool {
	switch e {
	case EstadoDisponible, EstadoEnViaje, EstadoMantenimiento:
		return true
	}
	return false
}

type Carrito struct {
	Numero             int            `gorm:"primaryKey;column:numero_carrito" json:"numero_carrito"`
	Estado             EstadoCarrito  `gorm:"column:estado_carrito;default:Disponible" json:"estado_carrito"`
	CapacidadPasajeros int            `gorm:"column:capacidad_pasajeros" json:"capacidad_pasajeros"`
	Color              string         `gorm:"column:color;default:Sin color" json:"color"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}

type CarritoResponse struct {
	Numero             int           `json:"numero_carrito"`
	Estado             EstadoCarrito `json:"estado_carrito"`
	CapacidadPasajeros int           `json:"capacidad_pasajeros"`
	Color              string        `json:"color"`
	DeletedAt          *time.Time    `json:"deleted_at,omitempty"`
}

func (c *Carrito) ToResponse() CarritoResponse {
	r := CarritoResponse{
		Numero:             c.Numero,
		Estado:             c.Estado,
		CapacidadPasajeros: c.CapacidadPasajeros,
		Color:              c.Color,
	}
	if c.DeletedAt.Valid {
		r.DeletedAt = &c.DeletedAt.Time
	}
	return r
}

func (c *Carrito) Validate() error {
	if c.Numero <= 0 {
		return errors.New("numero_carrito debe ser un entero positivo")
	}
	if !c.Estado.Valid() {
		return errors.New("estado_carrito debe ser 'Disponible', 'En Viaje' o 'Mantenimiento'")
	}
	if c.CapacidadPasajeros <= 0 {
		return errors.New("capacidad_pasajeros debe ser un entero positivo")
	}
	if c.Color == "" {
		return errors.New("color es requerido")
	}
	return nil
}

type CarritoRepository interface {
	GetAllCarritos() ([]Carrito, error)
	GetCarritoByNumero(numero int) (Carrito, error)
	CreateCarrito(c Carrito) error
	UpdateCarrito(c Carrito) error
	DeleteCarrito(numero int) error
	GetHorariosByCarrito(numero int) ([]CarritoHorario, error)
}
