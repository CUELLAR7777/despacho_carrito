package dominio

import (
	"errors"
	"time"
)

type DespachoDiario struct {
	ID                int    `gorm:"primaryKey;autoIncrement;column:id_despacho" json:"id_despacho"`
	Fecha             string `gorm:"column:fecha" json:"fecha"`
	NumeroCarrito     int    `gorm:"column:numero_carrito;constraint:OnDelete:CASCADE;" json:"numero_carrito"`
	IDHorario         int    `gorm:"column:id_horario;constraint:OnDelete:CASCADE;" json:"id_horario"`
	IDChofer          int    `gorm:"column:id_chofer;constraint:OnDelete:CASCADE;" json:"id_chofer"`
	PasajerosActuales int    `gorm:"column:pasajeros_actuales" json:"pasajeros_actuales"`
}

func (d *DespachoDiario) Validate() error {
	if d.ID < 0 {
		return errors.New("id_despacho no puede ser negativo")
	}
	if _, err := time.Parse("2006-01-02", d.Fecha); err != nil {
		return errors.New("fecha debe tener formato YYYY-MM-DD")
	}
	if d.NumeroCarrito <= 0 {
		return errors.New("numero_carrito debe ser un entero positivo")
	}
	if d.IDHorario <= 0 {
		return errors.New("id_horario debe ser un entero positivo")
	}
	if d.IDChofer <= 0 {
		return errors.New("id_chofer debe ser un entero positivo")
	}
	if d.PasajerosActuales < 0 {
		return errors.New("pasajeros_actuales no puede ser negativo")
	}
	return nil
}

type DespachoDiarioRepository interface {
	GetAllDespachos() ([]DespachoDiario, error)
	GetDespachoByID(id int) (DespachoDiario, error)
	CreateDespacho(d DespachoDiario) (DespachoDiario, error)
	UpdateDespacho(d DespachoDiario) error
	DeleteDespacho(id int) error
}
